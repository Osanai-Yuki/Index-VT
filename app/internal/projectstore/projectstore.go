// Package projectstore stores one recoverable project per SQLite database.
// The caller owns the domain snapshot and must include all format-specific data.
package projectstore

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const schemaVersion = 2

// ErrConflict means the project has changed since the caller read its revision.
var ErrConflict = errors.New("项目已被其他操作修改，请重新读取")

var projectIDPattern = regexp.MustCompile(`^[a-f0-9]{32}$`)

type Source struct {
	Name     string `json:"name"`
	Path     string `json:"path,omitempty"`
	Format   string `json:"format"`
	Encoding string `json:"encoding"`
	Bytes    []byte `json:"-"`
	SHA256   string `json:"sha256"`
}

type Metadata struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"`
	CreatedAt int64  `json:"createdAt"`
	Source    Source `json:"source"`
}

type Snapshot struct {
	Revision int64           `json:"revision"`
	SavedAt  int64           `json:"savedAt"`
	Data     json.RawMessage `json:"data"`
	Running  bool            `json:"-"`
	Entries  []Entry         `json:"-"`
	Draft    json.RawMessage `json:"-"`
}

// Entry replaces one item in the base workspace snapshot by its stable key.
type Entry struct {
	Key  int
	Data json.RawMessage
}

const draftEntryKey = -1

type Project struct {
	db       *sql.DB
	metadata Metadata
}

// Create stores the original bytes and first domain snapshot in a single transaction.
func Create(ctx context.Context, root, kind string, source Source, data json.RawMessage) (*Project, error) {
	if kind != "text" && kind != "subtitle" && kind != "document" {
		return nil, fmt.Errorf("不支持的项目类型 %q", kind)
	}
	if !json.Valid(data) {
		return nil, errors.New("项目状态不是有效 JSON")
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, fmt.Errorf("创建项目目录: %w", err)
	}
	var id, dir string
	createdDir := false
	for i := 0; i < 8; i++ {
		var random [16]byte
		if _, err := rand.Read(random[:]); err != nil {
			return nil, err
		}
		id = hex.EncodeToString(random[:])
		dir = filepath.Join(root, id)
		if err := os.Mkdir(dir, 0700); err != nil {
			if os.IsExist(err) {
				continue
			}
			return nil, fmt.Errorf("创建项目: %w", err)
		}
		createdDir = true
		break
	}
	if !createdDir {
		return nil, errors.New("无法分配项目目录")
	}
	db, err := openDB(filepath.Join(dir, "project.sqlite"), "rwc")
	if err != nil {
		return nil, err
	}
	failed := true
	defer func() {
		if failed {
			_ = db.Close()
		}
	}()
	if _, err := db.ExecContext(ctx, `PRAGMA journal_mode = WAL`); err != nil {
		return nil, fmt.Errorf("初始化项目日志: %w", err)
	}
	sum := sha256.Sum256(source.Bytes)
	source.SHA256 = hex.EncodeToString(sum[:])
	source.Bytes = append([]byte(nil), source.Bytes...)
	created := time.Now().UTC().UnixMilli()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	for _, statement := range []string{
		`CREATE TABLE project (id TEXT PRIMARY KEY, kind TEXT NOT NULL, created_at INTEGER NOT NULL, source_name TEXT NOT NULL, source_path TEXT NOT NULL, source_format TEXT NOT NULL, source_encoding TEXT NOT NULL, source_bytes BLOB NOT NULL, source_sha256 TEXT NOT NULL)`,
		`CREATE TABLE snapshot (id INTEGER PRIMARY KEY CHECK (id = 1), revision INTEGER NOT NULL, saved_at INTEGER NOT NULL, data BLOB NOT NULL, running INTEGER NOT NULL DEFAULT 0)`,
		`CREATE TABLE entry (key INTEGER PRIMARY KEY, data BLOB NOT NULL)`,
		fmt.Sprintf(`PRAGMA user_version = %d`, schemaVersion),
	} {
		if _, err = tx.ExecContext(ctx, statement); err != nil {
			return nil, fmt.Errorf("初始化项目: %w", err)
		}
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO project VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, id, kind, created, source.Name, source.Path, source.Format, source.Encoding, nonNilBytes(source.Bytes), source.SHA256); err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO snapshot (id, revision, saved_at, data) VALUES (1, 1, ?, ?)`, created, []byte(data)); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	failed = false
	return &Project{db: db, metadata: Metadata{ID: id, Kind: kind, CreatedAt: created, Source: source}}, nil
}

// Open never creates a missing project, and checks the schema and original source.
func Open(ctx context.Context, root, id string) (*Project, error) {
	dbPath, err := projectPath(root, id)
	if err != nil {
		return nil, err
	}
	db, err := openDB(dbPath, "rw")
	if err != nil {
		return nil, err
	}
	failed := true
	defer func() {
		if failed {
			_ = db.Close()
		}
	}()
	var version int
	if err = db.QueryRowContext(ctx, `PRAGMA user_version`).Scan(&version); err != nil {
		return nil, err
	}
	if version != schemaVersion {
		return nil, fmt.Errorf("项目格式版本 %d 不受支持", version)
	}
	var meta Metadata
	var source Source
	if err = db.QueryRowContext(ctx, `SELECT id, kind, created_at, source_name, source_path, source_format, source_encoding, source_bytes, source_sha256 FROM project`).Scan(&meta.ID, &meta.Kind, &meta.CreatedAt, &source.Name, &source.Path, &source.Format, &source.Encoding, &source.Bytes, &source.SHA256); err != nil {
		return nil, fmt.Errorf("读取项目: %w", err)
	}
	if meta.ID != id || (meta.Kind != "text" && meta.Kind != "subtitle" && meta.Kind != "document") {
		return nil, errors.New("项目身份不一致")
	}
	sum := sha256.Sum256(source.Bytes)
	if source.SHA256 != hex.EncodeToString(sum[:]) {
		return nil, errors.New("项目原始材料校验失败")
	}
	meta.Source = source
	failed = false
	return &Project{db: db, metadata: meta}, nil
}

func projectPath(root, id string) (string, error) {
	if !projectIDPattern.MatchString(id) {
		return "", errors.New("项目标识无效")
	}
	dir := filepath.Join(root, id)
	info, err := os.Lstat(dir)
	if err != nil {
		return "", err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("项目目录无效")
	}
	dbPath := filepath.Join(dir, "project.sqlite")
	info, err = os.Lstat(dbPath)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("项目文件不是普通文件")
	}
	return dbPath, nil
}

func nonNilBytes(b []byte) []byte {
	if b == nil {
		return []byte{}
	}
	return b
}

func openDB(path, mode string) (*sql.DB, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	uriPath := filepath.ToSlash(abs)
	if !strings.HasPrefix(uriPath, "/") {
		uriPath = "/" + uriPath
	}
	u := &url.URL{Scheme: "file", Path: uriPath}
	q := u.Query()
	q.Set("mode", mode)
	q.Add("_pragma", "synchronous(FULL)")
	q.Add("_pragma", "busy_timeout(5000)")
	u.RawQuery = q.Encode()
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

func (p *Project) Metadata() Metadata {
	out := p.metadata
	out.Source.Bytes = append([]byte(nil), p.metadata.Source.Bytes...)
	return out
}

func (p *Project) Load(ctx context.Context) (Snapshot, error) {
	tx, err := p.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return Snapshot{}, err
	}
	defer tx.Rollback()
	var result Snapshot
	var data []byte
	err = tx.QueryRowContext(ctx, `SELECT revision, saved_at, data, running FROM snapshot WHERE id = 1`).Scan(&result.Revision, &result.SavedAt, &data, &result.Running)
	if err != nil {
		return result, err
	}
	if result.Revision < 1 || !json.Valid(data) {
		return Snapshot{}, errors.New("项目状态无效")
	}
	result.Data = data
	rows, err := tx.QueryContext(ctx, `SELECT key, data FROM entry ORDER BY key`)
	if err != nil {
		return Snapshot{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var entry Entry
		var data []byte
		if err := rows.Scan(&entry.Key, &data); err != nil {
			return Snapshot{}, err
		}
		if !json.Valid(data) {
			return Snapshot{}, errors.New("项目条目状态无效")
		}
		if entry.Key == draftEntryKey {
			result.Draft = data
			continue
		}
		if entry.Key <= 0 {
			return Snapshot{}, errors.New("项目条目标识无效")
		}
		entry.Data = data
		result.Entries = append(result.Entries, entry)
	}
	return result, rows.Err()
}

// Save commits only if expectedRevision still matches the saved state.
func (p *Project) Save(ctx context.Context, expectedRevision int64, data json.RawMessage) (Snapshot, error) {
	return p.save(ctx, expectedRevision, data, false, 0)
}

func (p *Project) save(ctx context.Context, expectedRevision int64, data json.RawMessage, running bool, entryKey int) (Snapshot, error) {
	if expectedRevision < 1 || !json.Valid(data) || entryKey < draftEntryKey {
		return Snapshot{}, errors.New("项目状态或版本无效")
	}
	now := time.Now().UTC().UnixMilli()
	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return Snapshot{}, fmt.Errorf("保存项目: %w", err)
	}
	defer tx.Rollback()
	var version int
	if err = tx.QueryRowContext(ctx, `PRAGMA user_version`).Scan(&version); err != nil {
		return Snapshot{}, err
	}
	if version != schemaVersion {
		return Snapshot{}, fmt.Errorf("项目格式版本 %d 不受支持", version)
	}
	var res sql.Result
	if entryKey == 0 {
		res, err = tx.ExecContext(ctx, `UPDATE snapshot SET revision = revision + 1, saved_at = ?, data = ?, running = ? WHERE id = 1 AND revision = ?`, now, []byte(data), running, expectedRevision)
	} else if entryKey == draftEntryKey {
		res, err = tx.ExecContext(ctx, `UPDATE snapshot SET revision = revision + 1, saved_at = ? WHERE id = 1 AND revision = ?`, now, expectedRevision)
	} else {
		res, err = tx.ExecContext(ctx, `UPDATE snapshot SET revision = revision + 1, saved_at = ? WHERE id = 1 AND revision = ? AND running = 1`, now, expectedRevision)
	}
	if err != nil {
		return Snapshot{}, fmt.Errorf("保存项目: %w", err)
	}
	count, err := res.RowsAffected()
	if err != nil {
		return Snapshot{}, err
	}
	if count != 1 {
		return Snapshot{}, ErrConflict
	}
	if entryKey == 0 {
		_, err = tx.ExecContext(ctx, `DELETE FROM entry`)
	} else {
		_, err = tx.ExecContext(ctx, `INSERT INTO entry VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET data = excluded.data`, entryKey, []byte(data))
	}
	if err != nil {
		return Snapshot{}, fmt.Errorf("保存项目条目: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return Snapshot{}, fmt.Errorf("保存项目: %w", err)
	}
	return Snapshot{Revision: expectedRevision + 1, SavedAt: now, Data: append(json.RawMessage(nil), data...)}, nil
}

func (p *Project) Close() error { return p.db.Close() }
