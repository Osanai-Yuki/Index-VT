package main

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"indexvt/internal/atomicfile"
	"indexvt/internal/config"
	"indexvt/internal/docpipeline"
	"indexvt/internal/modelmanager"
	"indexvt/internal/paths"
	"indexvt/internal/projectstore"
	"indexvt/internal/subtitle"
)

type projectResource struct {
	Model      string           `json:"model"`
	Quant      string           `json:"quant"`
	ModelHash  string           `json:"modelHash"`
	EngineHash string           `json:"engineHash"`
	AppVersion string           `json:"appVersion"`
	Inference  config.Inference `json:"inference"`
	PromptRev  int              `json:"promptRev"`
	Path       string           `json:"-"`
}

type projectResourceContext struct{}

func (a *App) projectResource(ctx context.Context, model modelmanager.ModelID) (projectResource, string, error) {
	path, quant, err := a.models.ResolveModelPath(model)
	if err != nil {
		return projectResource{}, "", err
	}
	engineHash, err := modelmanager.LocalFileSHA256(ctx, paths.LlamaServerPath())
	if err != nil {
		return projectResource{}, "", fmt.Errorf("无法读取本地运行引擎，请检查安装: %w", err)
	}
	modelHash, err := modelmanager.LocalFileSHA256(ctx, path)
	if err != nil {
		return projectResource{}, "", fmt.Errorf("无法核对模型文件: %w", err)
	}
	resource := projectResource{
		Model: string(model), Quant: string(quant), ModelHash: modelHash, EngineHash: engineHash,
		AppVersion: a.version, Inference: a.cfgSnapshot().Inference, PromptRev: 1, Path: path,
	}
	data, err := json.Marshal(resource)
	return resource, string(data), err
}

// The batch permit covers the intervals between inference requests and paused queues.
func (a *App) reserveBatch(name string) (context.Context, func(), error) {
	a.inferenceMu.Lock()
	defer a.inferenceMu.Unlock()
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closing {
		return nil, nil, fmt.Errorf("应用正在关闭")
	}
	if a.batchName != "" {
		return nil, nil, fmt.Errorf("%s任务仍在进行，请先停止或等待结束", a.batchName)
	}
	if len(a.taskCancels) > 0 {
		return nil, nil, fmt.Errorf("文本翻译仍在进行，请先停止或等待结束")
	}
	a.batchName = name
	done := make(chan struct{})
	a.batchDone = done
	ctx, cancel := context.WithCancel(a.ctx)
	a.batchCancel = cancel
	releaseIdle := func() {}
	if a.orch != nil {
		releaseIdle = a.orch.HoldIdle()
	}
	return ctx, func() {
		cancel()
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.batchDone == done {
			a.batchName, a.batchDone, a.batchCancel = "", nil, nil
			releaseIdle()
			close(done)
		}
	}, nil
}

func (a *App) ListRecentProjects(kind string) ([]projectstore.Recent, error) {
	if err := a.ensureReady(); err != nil {
		return nil, err
	}
	if kind != "subtitle" && kind != "document" {
		return nil, fmt.Errorf("工作台类型无效")
	}
	return projectstore.ListRecent(a.ctx, a.projectRoot, kind)
}

func (a *App) SubReopenProject(id string) (*subtitle.SubtitleDoc, error) {
	if err := a.ensureReady(); err != nil {
		return nil, err
	}
	return a.sub.ReopenProject(id)
}

func (a *App) SubSaveProject(id string) (*subtitle.SubtitleDoc, error) {
	if err := a.ensureReady(); err != nil {
		return nil, err
	}
	return a.sub.SaveProject(id)
}

func (a *App) SubSaveEditDraft(id string, draft *subtitle.EditDraft) (int64, error) {
	if err := a.ensureReady(); err != nil {
		return 0, err
	}
	return a.sub.SaveDraft(id, draft)
}

func (a *App) SubCopyProject(id string) (*subtitle.SubtitleDoc, error) {
	if err := a.ensureReady(); err != nil {
		return nil, err
	}
	return a.sub.CopyProject(id, false)
}

func (a *App) DocReopenProject(id string) (*docpipeline.Doc, error) {
	if err := a.ensureReady(); err != nil {
		return nil, err
	}
	return a.docpipe.ReopenProject(id)
}

func (a *App) DocSaveProject(id string) (*docpipeline.Doc, error) {
	if err := a.ensureReady(); err != nil {
		return nil, err
	}
	return a.docpipe.SaveProject(id)
}

func (a *App) DocCopyProject(id string) (*docpipeline.Doc, error) {
	if err := a.ensureReady(); err != nil {
		return nil, err
	}
	return a.docpipe.CopyProject(id)
}

func (a *App) runSubtitle(id string, opt subtitle.QueueOptions, start func(string, subtitle.QueueOptions, func(subtitle.CueProgress)) error) (string, error) {
	if err := a.ensureReady(); err != nil {
		return "", err
	}
	ctx, release, err := a.reserveBatch("字幕")
	if err != nil {
		return "", err
	}
	started := false
	defer func() {
		if !started {
			release()
		}
	}()
	doc, err := a.sub.GetDoc(id)
	if err != nil {
		return "", err
	}
	if opt.TargetLang == "" {
		return "", fmt.Errorf("请选择目标语言")
	}
	if opt.Full || doc.TargetLang == "" {
		opt, err = a.subtitleOptions(opt)
		if err != nil {
			return "", err
		}
	}
	resource, key, err := a.projectResource(ctx, modelmanager.ModelID(a.cfgSnapshot().ActiveModel))
	if err != nil {
		return "", err
	}
	if opt.Full {
		copy, err := a.sub.CopyProject(id, true)
		if err != nil {
			return "", err
		}
		id, opt.Full = copy.ID, false
	}
	opt.Context = context.WithValue(ctx, projectResourceContext{}, resource)
	opt.ResourceKey = key
	opt.OnFinished = release
	if err := start(id, opt, func(p subtitle.CueProgress) {
		runtime.EventsEmit(a.ctx, "subtitle:cue", p)
	}); err != nil {
		return "", err
	}
	started = true
	return id, nil
}

func projectsDir() string { return filepath.Join(paths.DataDir(), "projects") }

func (a *App) protectProjectExport(path string) error {
	if _, err := paths.Contains(a.projectRoot, path); err == nil {
		return fmt.Errorf("请选择项目存储目录以外的导出位置")
	}
	if err := atomicfile.ProtectSource(paths.DBPath(), path); err != nil {
		return fmt.Errorf("导出位置不能覆盖应用数据库，请选择其他位置")
	}
	return nil
}
