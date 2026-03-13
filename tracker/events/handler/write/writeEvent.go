package write

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/Dishank-Sen/codeflow-daemon/tracker/history"
	"github.com/Dishank-Sen/codeflow-daemon/tracker/interfaces"
	"github.com/Dishank-Sen/codeflow-daemon/types"
	"github.com/Dishank-Sen/codeflow-daemon/utils"
	"github.com/Dishank-Sen/codeflow-daemon/utils/logger"
	"github.com/fsnotify/fsnotify"
	"github.com/sergi/go-diff/diffmatchpatch"
)

type Write struct {
	event   fsnotify.Event
	watcher interfaces.IWatcher
	state   map[string]types.Write
	unsaved map[string]bool
	ctx     context.Context
	cancel  context.CancelFunc
	repo    types.LocalRepository
}

func NewWrite(ctx context.Context, event fsnotify.Event, watcher interfaces.IWatcher, state map[string]types.Write, unsaved map[string]bool, repo types.LocalRepository) *Write {
	ctx, cancel := context.WithCancel(ctx)

	return &Write{
		event:   event,
		watcher: watcher,
		state:   state,
		unsaved: unsaved,
		ctx:     ctx,
		cancel:  cancel,
		repo:    repo,
	}
}

func (w *Write) Trigger() error {

	absPath := w.event.Name
	wd := w.repo.WorkingDir

	info, err := os.Stat(absPath)
	if err != nil {
		return err
	}

	// convert to repo-relative path
	relPath, err := filepath.Rel(wd, absPath)
	if err != nil {
		return err
	}

	relPath = filepath.ToSlash(relPath)

	size := info.Size()

	contentBytes, err := os.ReadFile(absPath)
	if err != nil {
		return err
	}
	newContent := string(contentBytes)

	record, exists := w.state[relPath]

	// ===== first time seeing file =====
	if !exists {

		logger.Info("New file detected, creating snapshot record")

		data := types.Write{
			Path:                relPath,
			Type:                "snapshot",
			PrevSize:            size,
			CurrentSize:         size,
			PreviousFileContent: newContent,
			Timestamp:           time.Now(),
		}

		w.state[relPath] = data

		historyData := types.Write{
			Path:       relPath,
			Type:       "snapshot",
			Content:    newContent,
			Timestamp:  time.Now(),
			CurrentSize: size,
		}

		if err := history.Save(historyData, w.repo); err != nil {
			return err
		}

		w.unsaved[relPath] = false
		return nil
	}

	record.CurrentSize = size

	cfg, err := utils.GetConfig(w.repo)
	if err != nil {
		return err
	}

	threshold := cfg.Recorder.CodeThreshold

	if math.Abs(float64(record.CurrentSize)-float64(record.PrevSize)) > float64(threshold) {

		logger.Info("Significant change detected!")

		previousContent := record.PreviousFileContent

		dmp := diffmatchpatch.New()

		patch := dmp.PatchMake(previousContent, newContent)
		patchText := dmp.PatchToText(patch)

		historyData := types.Write{
			Path:       relPath,
			Type:       "delta",
			Content:    patchText,
			Timestamp:  time.Now(),
			CurrentSize: size,
		}

		if err := history.Save(historyData, w.repo); err != nil {
			return err
		}

		logger.Info("history created for write delta")

		record.CurrentSize = size
		record.PrevSize = size
		record.PreviousFileContent = newContent

		w.state[relPath] = record
		w.unsaved[relPath] = false

		return nil
	}

	w.unsaved[relPath] = true
	return nil
}

func (w *Write) Flush() error {

	var unsavedFiles []string

	for path, value := range w.unsaved {
		if value {
			unsavedFiles = append(unsavedFiles, path)
		}
	}

	for _, relPath := range unsavedFiles {

		absPath := filepath.Join(w.repo.WorkingDir, relPath)

		content, err := os.ReadFile(absPath)
		if err != nil {
			return err
		}

		info, err := os.Stat(absPath)
		if err != nil {
			return err
		}

		size := info.Size()

		historyData := types.Write{
			Path:       relPath,
			Type:       "snapshot",
			Content:    string(content),
			Timestamp:  time.Now(),
			CurrentSize: size,
		}

		if err := history.Save(historyData, w.repo); err != nil {
			return err
		}
	}

	return nil
}