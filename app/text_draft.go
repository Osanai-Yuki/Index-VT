package main

import (
	"fmt"
	"time"
)

const textDraftKey = "text-workbench-draft-v1"

type TextDraft struct {
	Request TranslateRequestUI `json:"request"`
	Output  string             `json:"output"`
	Partial bool               `json:"partial"`
	ModeID  string             `json:"modeId"`
	SavedAt int64              `json:"savedAt"`
}

func (a *App) GetTextDraft() (*TextDraft, error) {
	if err := a.ensureReady(); err != nil {
		return nil, err
	}
	var draft TextDraft
	found, err := a.store.GetConfig(textDraftKey, &draft)
	if err != nil || !found {
		return nil, err
	}
	return &draft, nil
}

func (a *App) SaveTextDraft(draft *TextDraft) (int64, error) {
	if err := a.ensureReady(); err != nil {
		return 0, err
	}
	now := time.Now().UnixMilli()
	if draft == nil {
		return now, a.store.DeleteConfig(textDraftKey)
	}
	if len(draft.Request.Text)+len(draft.Output) > 4<<20 {
		return 0, fmt.Errorf("文本和译文超过草稿保存上限，请先复制需要保留的内容")
	}
	draft.SavedAt = now
	return now, a.store.SetConfig(textDraftKey, draft)
}
