package subtitle

import (
	"fmt"
	"indexvt/internal/atomicfile"
	"path/filepath"
	"strings"
)

// ExportFiles uses one snapshot for paired exports and prepares both before replacing either.
func (e *Engine) ExportFiles(id string, opt ExportOptions) error {
	e.mu.Lock()
	doc := e.docs[id]
	if doc == nil {
		e.mu.Unlock()
		return fmt.Errorf("文档不存在")
	}
	snap := e.snapshotLocked(doc)
	active := e.queueCancel[id] != nil
	e.mu.Unlock()
	if len(snap.Cues) == 0 {
		return fmt.Errorf("没有可导出的字幕")
	}
	if snap.Save != nil {
		if active || snap.Save.Error != "" || snap.Draft != nil {
			return fmt.Errorf("请先停止翻译、应用或放弃编辑草稿并保存项目")
		}
		if opt.ExpectedSavedRevision != 0 && snap.Save.Revision != opt.ExpectedSavedRevision {
			return fmt.Errorf("项目已在选择文件期间更新，请重新打开导出确认")
		}
		for i := range snap.Cues {
			cue := &snap.Cues[i]
			if cue.State == CueDone || cue.State == CueSkipped {
				continue
			}
			if !opt.Partial {
				return fmt.Errorf("字幕仍有未完成条目，请选择导出部分稿")
			}
			cue.Translated = "" // Use source text for unfinished segments.
		}
	}
	data, err := e.serialize(snap, opt)
	if err != nil {
		return err
	}
	if opt.Encoding == "gbk" {
		data, err = encodeGBK(data)
		if err != nil {
			return err
		}
	}
	files := []atomicfile.File{{Path: opt.OutPath, Data: data}}
	if opt.Bilingual == BilingualKeepOriginal {
		original, err := e.serializeWithText(snap, opt.Format, true)
		if err != nil {
			return err
		}
		if opt.Encoding == "gbk" {
			original, err = encodeGBK(original)
			if err != nil {
				return err
			}
		}
		path := strings.TrimSuffix(opt.OutPath, filepath.Ext(opt.OutPath)) + ".orig." + string(opt.Format)
		files = append(files, atomicfile.File{Path: path, Data: original})
	}
	for _, file := range files {
		if err := atomicfile.ProtectSource(snap.Path, file.Path); err != nil {
			return err
		}
	}
	return atomicfile.WriteFiles(files)
}
