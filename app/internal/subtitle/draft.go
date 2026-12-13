package subtitle

import "fmt"

type EditDraft struct {
	CueID int    `json:"cueId"`
	Field string `json:"field"`
	Base  string `json:"base"`
	Value string `json:"value"`
}

func (doc *SubtitleDoc) draftMatches(draft *EditDraft) bool {
	if draft == nil {
		return true
	}
	for _, cue := range doc.Cues {
		if cue.ID != draft.CueID {
			continue
		}
		return (draft.Field == "original" && cue.Original == draft.Base) || (draft.Field == "translated" && cue.Translated == draft.Base)
	}
	return false
}

func (e *Engine) SaveDraft(id string, draft *EditDraft) (int64, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	doc, workspace := e.docs[id], e.projects[id]
	if doc == nil || workspace == nil {
		return 0, fmt.Errorf("字幕项目未打开")
	}
	if e.queueCancel[id] != nil || !doc.draftMatches(draft) {
		return 0, fmt.Errorf("条目已发生变化，请重新打开当前编辑")
	}
	if draft != nil && len(draft.Value) > MaxSubtitleBytes {
		return 0, fmt.Errorf("字幕草稿超过文件大小上限")
	}
	doc.Draft = draft
	var err error
	if workspace.Status().Error != "" {
		err = e.checkpointLocked(doc, doc.Interrupted)
	} else {
		err = workspace.CommitDraft(draft)
	}
	if err != nil {
		return 0, err
	}
	return workspace.Status().SavedAt, nil
}
