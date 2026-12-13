package projectstore

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

type SaveStatus struct {
	Revision int64  `json:"revision"`
	SavedAt  int64  `json:"savedAt"`
	Error    string `json:"error,omitempty"`
}

// Workspace keeps the last commit receipt. The owning workbench serializes its writes.
type Workspace struct {
	project *Project
	status  SaveStatus
}

func CreateWorkspace(root, kind string, source Source, state any) (*Workspace, error) {
	data, err := json.Marshal(state)
	if err != nil {
		return nil, err
	}
	p, err := Create(context.Background(), root, kind, source, data)
	if err != nil {
		return nil, fmt.Errorf("无法保存在项目目录 %s：%w", root, err)
	}
	return &Workspace{project: p, status: SaveStatus{Revision: 1, SavedAt: p.metadata.CreatedAt}}, nil
}

func OpenWorkspace(root, id, kind string) (*Workspace, Snapshot, error) {
	ctx := context.Background()
	p, err := Open(ctx, root, id)
	if err != nil {
		return nil, Snapshot{}, err
	}
	if p.metadata.Kind != kind {
		_ = p.Close()
		return nil, Snapshot{}, fmt.Errorf("项目类型与工作台不匹配")
	}
	snapshot, err := p.Load(ctx)
	if err != nil {
		_ = p.Close()
		return nil, Snapshot{}, err
	}
	return &Workspace{project: p, status: SaveStatus{Revision: snapshot.Revision, SavedAt: snapshot.SavedAt}}, snapshot, nil
}

func (w *Workspace) ID() string   { return w.project.metadata.ID }
func (w *Workspace) Path() string { return w.project.metadata.Source.Path }
func (w *Workspace) Source() Source {
	return w.project.Metadata().Source
}

func (w *Workspace) Status() *SaveStatus {
	if w == nil {
		return nil
	}
	status := w.status
	return &status
}

func (w *Workspace) Checkpoint(state any, running bool) error {
	return w.save(state, running, 0)
}

func (w *Workspace) CommitEntry(key int, entry any) error {
	if key <= 0 {
		return fmt.Errorf("项目条目标识无效")
	}
	return w.save(entry, true, key)
}

func (w *Workspace) CommitDraft(draft any) error {
	return w.save(draft, false, draftEntryKey)
}

func (w *Workspace) save(value any, running bool, key int) error {
	data, err := json.Marshal(value)
	if err == nil {
		var saved Snapshot
		saved, err = w.project.save(context.Background(), w.status.Revision, data, running, key)
		if err == nil {
			w.status = SaveStatus{Revision: saved.Revision, SavedAt: saved.SavedAt}
			return nil
		}
	}
	w.status.Error = err.Error()
	return err
}

func (w *Workspace) Close() error { return w.project.Close() }

type Recent struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	SavedAt int64  `json:"savedAt"`
}

// ListRecent reads the index fields without loading source files or domain state.
func ListRecent(ctx context.Context, root, kind string) ([]Recent, error) {
	dirs, err := os.ReadDir(root)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("读取项目目录: %w", err)
	}
	var recent []Recent
	for _, dir := range dirs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !dir.IsDir() || !projectIDPattern.MatchString(dir.Name()) {
			continue
		}
		path, err := projectPath(root, dir.Name())
		if err != nil {
			continue
		}
		db, err := openDB(path, "ro")
		if err != nil {
			continue
		}
		var item Recent
		err = db.QueryRowContext(ctx, `SELECT project.id, project.source_name, snapshot.saved_at
			FROM project CROSS JOIN snapshot WHERE project.kind = ? AND snapshot.id = 1`, kind).Scan(&item.ID, &item.Name, &item.SavedAt)
		_ = db.Close()
		if err == nil && item.ID == dir.Name() {
			recent = append(recent, item)
		}
	}
	sort.Slice(recent, func(i, j int) bool {
		if recent[i].SavedAt == recent[j].SavedAt {
			return recent[i].ID < recent[j].ID
		}
		return recent[i].SavedAt > recent[j].SavedAt
	})
	return recent, nil
}
