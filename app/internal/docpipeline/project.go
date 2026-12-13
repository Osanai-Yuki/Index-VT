package docpipeline

import (
	"encoding/json"
	"fmt"
	"unicode/utf8"

	"indexvt/internal/projectstore"
	"indexvt/internal/translator"
)

type projectState struct {
	Direction   translator.NailongDirection `json:"direction"`
	Glossary    []translator.GlossaryItem   `json:"glossary,omitempty"`
	CtxTokens   int                         `json:"ctxTokens"`
	ResourceKey string                      `json:"resourceKey"`
	Chunks      []ChunkState                `json:"chunks"`
}

func (doc *Doc) projectState() projectState {
	return projectState{
		Direction: doc.Direction, Glossary: doc.Glossary, CtxTokens: doc.CtxTokens,
		ResourceKey: doc.ResourceKey, Chunks: doc.Chunks,
	}
}

func (e *Engine) UseProjects(root string) { e.projectRoot = root }

func (e *Engine) createProjectLocked(doc *Doc, source projectstore.Source) error {
	workspace, err := projectstore.CreateWorkspace(e.projectRoot, "document", source, doc.projectState())
	if err != nil {
		return err
	}
	doc.ID = workspace.ID()
	e.projects[doc.ID] = workspace
	return nil
}

func (e *Engine) ReopenProject(id string) (*Doc, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if doc := e.docs[id]; doc != nil {
		e.touchLocked(id)
		return e.snapshotLocked(doc), nil
	}
	workspace, saved, err := projectstore.OpenWorkspace(e.projectRoot, id, "document")
	if err != nil {
		return nil, err
	}
	doc, err := restoreProject(workspace, saved)
	if err != nil {
		_ = workspace.Close()
		return nil, err
	}
	doc.Coverage = e.coverageLocked(doc)
	e.docs[id], e.projects[id] = doc, workspace
	e.touchLocked(id)
	return e.snapshotLocked(doc), nil
}

func restoreProject(workspace *projectstore.Workspace, saved projectstore.Snapshot) (*Doc, error) {
	var state projectState
	if err := json.Unmarshal(saved.Data, &state); err != nil {
		return nil, fmt.Errorf("读取文档项目: %w", err)
	}
	if !state.Direction.Valid() || state.CtxTokens <= 0 || len(state.Chunks) == 0 {
		return nil, fmt.Errorf("文档项目结构无效")
	}
	for _, entry := range saved.Entries {
		var chunk ChunkState
		i := entry.Key - 1
		if i < 0 || i >= len(state.Chunks) || json.Unmarshal(entry.Data, &chunk) != nil ||
			chunk.Index != i+1 || chunk.ID != entry.Key || chunk.Text != state.Chunks[i].Text {
			return nil, fmt.Errorf("文档块检查点无效")
		}
		state.Chunks[i] = chunk
	}
	total := 0
	for i := range state.Chunks {
		chunk := &state.Chunks[i]
		if chunk.Index != i+1 || chunk.ID != i+1 {
			return nil, fmt.Errorf("文档块标识无效")
		}
		switch chunk.State {
		case "translating":
			chunk.State = "pending"
		case "pending", "done", "failed":
		default:
			return nil, fmt.Errorf("文档块状态无效")
		}
		total += utf8.RuneCountInString(chunk.Text)
	}
	return &Doc{
		ID: workspace.ID(), Path: workspace.Path(), Direction: state.Direction, Glossary: state.Glossary,
		CtxTokens: state.CtxTokens, ResourceKey: state.ResourceKey, Chunks: state.Chunks, CharsTotal: total,
		Interrupted: saved.Running,
	}, nil
}

func (e *Engine) SaveProject(id string) (*Doc, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	doc, workspace := e.docs[id], e.projects[id]
	if doc == nil || workspace == nil {
		return nil, fmt.Errorf("文档项目未打开")
	}
	if e.cancel[id] != nil {
		return nil, fmt.Errorf("正在翻译，已完成段落会自动保存")
	}
	_ = workspace.Checkpoint(doc.projectState(), doc.Interrupted)
	return e.snapshotLocked(doc), nil
}

func (e *Engine) ProjectSource(id string) (projectstore.Source, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	workspace := e.projects[id]
	if workspace == nil {
		return projectstore.Source{}, fmt.Errorf("文档项目未打开")
	}
	return workspace.Source(), nil
}

func (e *Engine) CopyProject(id string) (*Doc, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	doc, workspace := e.docs[id], e.projects[id]
	if doc == nil || workspace == nil {
		return nil, fmt.Errorf("文档项目未打开")
	}
	if e.cancel[id] != nil {
		return nil, fmt.Errorf("请先停止翻译再另存项目")
	}
	copy := e.snapshotLocked(doc)
	copy.Interrupted = false
	if err := e.createProjectLocked(copy, workspace.Source()); err != nil {
		return nil, err
	}
	e.docs[copy.ID] = copy
	if workspace.Status().Error != "" {
		_ = workspace.Close()
		delete(e.docs, id)
		delete(e.projects, id)
	}
	e.touchLocked(copy.ID)
	return e.snapshotLocked(copy), nil
}

func (e *Engine) HasUnsavedProjects() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, workspace := range e.projects {
		if workspace.Status().Error != "" {
			return true
		}
	}
	return false
}

func (e *Engine) CloseProjects() {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, workspace := range e.projects {
		_ = workspace.Close()
	}
}

func (e *Engine) touchLocked(id string) {
	for i, recent := range e.order {
		if recent == id {
			e.order = append(e.order[:i], e.order[i+1:]...)
			break
		}
	}
	e.order = append(e.order, id)
	for i := 0; len(e.order) > 8 && i < len(e.order)-1; {
		oldest := e.order[i]
		workspace := e.projects[oldest]
		if e.cancel[oldest] != nil || (workspace != nil && workspace.Status().Error != "") {
			i++
			continue
		}
		e.order = append(e.order[:i], e.order[i+1:]...)
		if workspace != nil {
			_ = workspace.Close()
			delete(e.projects, oldest)
		}
		delete(e.docs, oldest)
	}
}
