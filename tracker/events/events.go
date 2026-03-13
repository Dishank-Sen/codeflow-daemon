package events

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	"github.com/Dishank-Sen/codeflow-daemon/tracker/debounce"
	"github.com/Dishank-Sen/codeflow-daemon/tracker/events/handler/create"
	"github.com/Dishank-Sen/codeflow-daemon/tracker/events/handler/move"
	"github.com/Dishank-Sen/codeflow-daemon/tracker/events/handler/remove"
	"github.com/Dishank-Sen/codeflow-daemon/tracker/events/handler/rename"
	"github.com/Dishank-Sen/codeflow-daemon/tracker/events/handler/write"
	"github.com/Dishank-Sen/codeflow-daemon/tracker/interfaces"
	"github.com/Dishank-Sen/codeflow-daemon/types"
	"github.com/Dishank-Sen/codeflow-daemon/utils/logger"
	"github.com/fsnotify/fsnotify"
)

type Events struct {
	watcher    interfaces.IWatcher
	debouncer  *debounce.Debouncer
	State      map[string]types.Write
	Unsaved    map[string]bool
	RenameFile map[string]time.Time
	Ctx        context.Context
}

func NewEvents(w interfaces.IWatcher, ctx context.Context) *Events {
	return &Events{
		watcher:    w,
		debouncer:  debounce.NewDebouncer(),
		State:      make(map[string]types.Write),
		Unsaved:    make(map[string]bool),
		RenameFile: make(map[string]time.Time),
		Ctx:        ctx,
	}
}

func relPath(repo types.LocalRepository, absPath string) (string, error) {
	rel, err := filepath.Rel(repo.WorkingDir, absPath)
	if err != nil {
		return "", err
	}
	return filepath.ToSlash(rel), nil
}

func (e *Events) Create(event fsnotify.Event, repo types.LocalRepository) error {

	absNew := filepath.Clean(event.Name)

	relNew, err := relPath(repo, absNew)
	if err != nil {
		return err
	}

	newBase := filepath.Base(relNew)

	var bestOld string
	var bestT time.Time

	for oldRel, t := range e.RenameFile {

		if time.Since(t) >= 1*time.Second {
			continue
		}

		if filepath.Base(oldRel) == newBase {

			if bestOld == "" || t.After(bestT) {
				bestOld = oldRel
				bestT = t
			}
		}
	}

	if bestOld != "" {

		delete(e.RenameFile, bestOld)

		oldParent := filepath.Dir(bestOld)
		newParent := filepath.Dir(relNew)

		logger.Info(fmt.Sprintf("Detected rename/move: %s → %s", bestOld, relNew))

		oldAbs := filepath.Join(repo.WorkingDir, bestOld)

		if oldParent != newParent {
			mv := move.NewMove(e.Ctx, oldAbs, absNew, e.watcher, repo)
			return mv.Trigger()
		}

		rn := rename.NewRename(e.Ctx, oldAbs, absNew, e.watcher, repo)
		return rn.Trigger()
	}

	createHandler := create.NewCreate(e.Ctx, event, e.watcher, repo)
	return createHandler.Trigger()
}

func (e *Events) Remove(event fsnotify.Event, repo types.LocalRepository) error {
	removeHandler := remove.NewRemove(e.Ctx, event, e.watcher, repo)
	return removeHandler.Trigger()
}

func (e *Events) Rename(event fsnotify.Event, repo types.LocalRepository) error {

	abs := filepath.Clean(event.Name)

	rel, err := relPath(repo, abs)
	if err != nil {
		return err
	}

	e.RenameFile[rel] = time.Now()

	return nil
}

func (e *Events) Write(event fsnotify.Event, repo types.LocalRepository) error {

	abs := event.Name

	rel, err := relPath(repo, abs)
	if err != nil {
		return err
	}

	debounceTime, err := debounce.GetDebounceTime(repo)
	if err != nil {
		return err
	}

	if debounceTime == 0 {
		logger.Info("no debounce time set")
		debounce.SetDebounceTime(3, repo)
		debounceTime, err = debounce.GetDebounceTime(repo)
		if err != nil {
			return err
		}
	}

	e.debouncer.Debounce(rel, time.Duration(debounceTime)*time.Second, func() {

		writeHandler := write.NewWrite(e.Ctx, event, e.watcher, e.State, e.Unsaved, repo)

		if err := writeHandler.Trigger(); err != nil {
			logger.Error(err.Error())
		}
	})

	return nil
}

func (e *Events) Flush(repo types.LocalRepository) error {

	event := fsnotify.Event{}

	writeHandler := write.NewWrite(e.Ctx, event, e.watcher, e.State, e.Unsaved, repo)

	return writeHandler.Flush()
}