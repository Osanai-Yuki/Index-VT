package subtitle

import (
	"encoding/json"
	"fmt"

	"indexvt/internal/projectstore"
)

// The project payload includes data hidden from the Wails view, such as raw ASS styles.
type projectState struct {
	Cues          []Cue          `json:"cues"`
	CueParents    map[int][]int  `json:"cueParents,omitempty"`
	NextCueID     int            `json:"nextCueId"`
	Styles        []StyleDef     `json:"styles,omitempty"`
	RawStyles     []string       `json:"rawStyles,omitempty"`
	HeaderLines   []string       `json:"headerLines,omitempty"`
	EventsLines   []string       `json:"eventsLines,omitempty"`
	StylesSection string         `json:"stylesSection,omitempty"`
	StylesFormat  string         `json:"stylesFormat,omitempty"`
	Format        Format         `json:"format"`
	Encoding      string         `json:"encoding"`
	TargetLang    string         `json:"targetLang,omitempty"`
	GlossaryID    int64          `json:"glossaryId,omitempty"`
	Terms         []GlossaryTerm `json:"terms,omitempty"`
	ResourceKey   string         `json:"resourceKey,omitempty"`
	Draft         *EditDraft     `json:"draft,omitempty"`
}

func (doc *SubtitleDoc) projectState() projectState {
	state := projectState{
		Cues: doc.Cues, NextCueID: doc.nextCueID,
		Styles: doc.Styles, HeaderLines: doc.HeaderLines, EventsLines: doc.EventsLines,
		StylesSection: doc.StylesSection, StylesFormat: doc.StylesFormat,
		Format: doc.Format, Encoding: doc.Encoding, TargetLang: doc.TargetLang,
		GlossaryID: doc.GlossaryID, Terms: doc.terms, ResourceKey: doc.resourceKey, Draft: doc.Draft,
	}
	for _, style := range doc.Styles {
		state.RawStyles = append(state.RawStyles, style.Raw)
	}
	for _, cue := range doc.Cues {
		if len(cue.Parents) > 0 {
			if state.CueParents == nil {
				state.CueParents = make(map[int][]int)
			}
			state.CueParents[cue.ID] = cue.Parents
		}
	}
	return state
}

func (e *Engine) UseProjects(root string) { e.projectRoot = root }

func (e *Engine) createProjectLocked(doc *SubtitleDoc, source projectstore.Source) error {
	workspace, err := projectstore.CreateWorkspace(e.projectRoot, "subtitle", source, doc.projectState())
	if err != nil {
		return err
	}
	doc.ID = workspace.ID()
	e.projects[doc.ID] = workspace
	return nil
}

func (e *Engine) ReopenProject(id string) (*SubtitleDoc, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if doc := e.docs[id]; doc != nil {
		e.touchLocked(id)
		return e.snapshotWithQueueLocked(doc), nil
	}
	workspace, saved, err := projectstore.OpenWorkspace(e.projectRoot, id, "subtitle")
	if err != nil {
		return nil, err
	}
	doc, err := restoreProject(workspace, saved)
	if err != nil {
		_ = workspace.Close()
		return nil, err
	}
	e.docs[id], e.projects[id] = doc, workspace
	e.touchLocked(id)
	return e.snapshotLocked(doc), nil
}

func restoreProject(workspace *projectstore.Workspace, saved projectstore.Snapshot) (*SubtitleDoc, error) {
	var state projectState
	if err := json.Unmarshal(saved.Data, &state); err != nil {
		return nil, fmt.Errorf("读取字幕项目: %w", err)
	}
	switch state.Format {
	case FormatSRT, FormatASS, FormatVTT, FormatLRC:
	default:
		return nil, fmt.Errorf("字幕项目格式无效")
	}
	if len(state.Styles) != len(state.RawStyles) || state.NextCueID < len(state.Cues) {
		return nil, fmt.Errorf("字幕项目结构不完整")
	}
	for i := range state.Styles {
		state.Styles[i].Raw = state.RawStyles[i]
	}
	byID := make(map[int]int, len(state.Cues))
	for i := range state.Cues {
		cue := &state.Cues[i]
		_, duplicate := byID[cue.ID]
		if cue.Index != i+1 || cue.ID < 1 || cue.ID > state.NextCueID || duplicate {
			return nil, fmt.Errorf("字幕条目标识无效")
		}
		byID[cue.ID] = i
	}
	for _, entry := range saved.Entries {
		var cue Cue
		i, ok := byID[entry.Key]
		if !ok || json.Unmarshal(entry.Data, &cue) != nil || cue.ID != entry.Key || cue.Index != i+1 {
			return nil, fmt.Errorf("字幕条目检查点无效")
		}
		state.Cues[i] = cue
	}
	for i := range state.Cues {
		cue := &state.Cues[i]
		cue.Parents = state.CueParents[cue.ID]
		switch cue.State {
		case CueTranslating:
			cue.State = CuePending
		case CuePending, CueDone, CueFailed, CueSkipped:
		default:
			return nil, fmt.Errorf("字幕条目状态无效")
		}
	}
	if len(saved.Draft) != 0 {
		if err := json.Unmarshal(saved.Draft, &state.Draft); err != nil {
			return nil, fmt.Errorf("读取字幕编辑草稿: %w", err)
		}
	}
	return &SubtitleDoc{
		ID: workspace.ID(), Path: workspace.Path(), Format: state.Format, Encoding: state.Encoding,
		Cues: state.Cues, nextCueID: state.NextCueID, Interrupted: saved.Running,
		Styles: state.Styles, HeaderLines: state.HeaderLines, EventsLines: state.EventsLines,
		StylesSection: state.StylesSection, StylesFormat: state.StylesFormat,
		TargetLang: state.TargetLang, GlossaryID: state.GlossaryID, terms: state.Terms, resourceKey: state.ResourceKey, Draft: state.Draft,
	}, nil
}

func (e *Engine) checkpointLocked(doc *SubtitleDoc, running bool) error {
	if workspace := e.projects[doc.ID]; workspace != nil {
		return workspace.Checkpoint(doc.projectState(), running)
	}
	return nil
}

func (e *Engine) SaveProject(id string) (*SubtitleDoc, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	doc := e.docs[id]
	if doc == nil || e.projects[id] == nil {
		return nil, fmt.Errorf("字幕项目未打开")
	}
	if e.queueCancel[id] != nil {
		return nil, fmt.Errorf("正在翻译，已完成条目会自动保存")
	}
	doc.Revision++
	_ = e.checkpointLocked(doc, doc.Interrupted) // the snapshot carries the last commit and the save error
	return e.snapshotLocked(doc), nil
}

// CopyProject saves an independent project. A retranslation begins with empty results.
func (e *Engine) CopyProject(id string, retranslate bool) (*SubtitleDoc, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	doc, workspace := e.docs[id], e.projects[id]
	if doc == nil || workspace == nil {
		return nil, fmt.Errorf("字幕项目未打开")
	}
	if e.queueCancel[id] != nil {
		return nil, fmt.Errorf("请先停止翻译再另存项目")
	}
	copy := e.snapshotLocked(doc)
	copy.Revision, copy.Interrupted = 0, false
	if retranslate {
		copy.Draft = nil
		copy.TargetLang, copy.GlossaryID, copy.terms, copy.resourceKey = "", 0, nil, ""
		for i := range copy.Cues {
			cue := &copy.Cues[i]
			cue.State, cue.Translated, cue.Partial, cue.Error = CuePending, "", "", ""
			cue.Manual, cue.OffTarget, cue.NeedsCheck = false, false, false
		}
	}
	if err := e.createProjectLocked(copy, workspace.Source()); err != nil {
		return nil, err
	}
	e.docs[copy.ID] = copy
	if !retranslate && workspace.Status().Error != "" {
		// The copy now contains the unsaved work. Reopening the original loads its disk state.
		_ = workspace.Close()
		delete(e.docs, id)
		delete(e.projects, id)
		delete(e.undo, id)
		delete(e.redo, id)
		delete(e.editBefore, id)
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

func (doc *SubtitleDoc) allocateCueID() int {
	doc.nextCueID = max(doc.nextCueID, len(doc.Cues)) + 1
	return doc.nextCueID
}
