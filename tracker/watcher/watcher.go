package watcher

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Dishank-Sen/codeflow-daemon/tracker/interfaces"
	"github.com/Dishank-Sen/codeflow-daemon/types"
	"github.com/Dishank-Sen/codeflow-daemon/utils/logger"
	"github.com/fsnotify/fsnotify"
)

var _ interfaces.IWatcher = (*Watch)(nil)

type Watch struct {
	watcher *fsnotify.Watcher
	events  interfaces.IEvents
	ctx     context.Context
	cancel  context.CancelFunc
}

func NewWatcher(ctx context.Context) (*Watch, error) {
	ctx, cancel := context.WithCancel(ctx)
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		cancel()
		return nil, err
	}

	return &Watch{
		watcher: watcher,
		events:  nil,
		ctx:     ctx,
		cancel: cancel,
	}, nil
}

func (w *Watch) SetEvents(e interfaces.IEvents) {
	w.events = e
}

func (w *Watch) Start(repo types.LocalRepository) error {
	for _, f := range repo.IgnoreFiles{
		logger.Debug(f)
	}
	if err := w.filterFiles(repo.WorkingDir, repo.IgnoreFiles); err != nil{
		return err
	}

	// here code will be blocked
	if err := w.eventLoop(repo); err != nil{
		return err
	}
	return nil
}

// this removes all files mentioned in .flowignore
func (w *Watch) filterFiles(root string, ignoreFiles []string) error {
	return filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Check if path matches ignore rules
		if w.matchesIgnore(path, ignoreFiles) {
			if info.IsDir() {
				// Skip entire directory subtree
				return filepath.SkipDir
			}
			// Skip only this file
			return nil
		}

		// Add non-ignored paths to watcher
		return w.AddToWatcher(path, info)
	})
}

func (w *Watch) matchesIgnore(path string, patterns []string) bool {
	for _, pattern := range patterns {
		matched, _ := filepath.Match(pattern, filepath.Base(path))
		if matched {
			return true
		}
		// Handle directory patterns like "vendor/"
		if strings.HasSuffix(pattern, "/") && strings.Contains(path, strings.TrimSuffix(pattern, "/")) {
			return true
		}
	}
	return false
}

// Add directories to watcher
func (w *Watch) AddToWatcher(path string, info os.FileInfo) error {
	if info.IsDir() {
		logger.Info(fmt.Sprintf("watching: %s", path))
		return w.watcher.Add(path)
	}
	return nil
}


// this loop never terminates until user explicitly turns it off
func (w *Watch) eventLoop(repo types.LocalRepository) error {
	if w == nil || w.watcher == nil {
		return fmt.Errorf("watcher is nil")
	}

	for {
		select {
		case <-w.ctx.Done():
			return w.ctx.Err()
		case event, ok := <-w.watcher.Events:
			if !ok {
				// events channel closed by fsnotify; treat as clean shutdown
				return nil
			}

			// route to handlers; use != 0 to test bitflags
			if event.Op&fsnotify.Create != 0 {
				if err := w.safeCallCreate(event, repo); err != nil {
					return err
				}
			}
			if event.Op&fsnotify.Write != 0 {
				if err := w.safeCallWrite(event, repo); err != nil {
					return err
				}
			}
			if event.Op&fsnotify.Remove != 0 {
				if err := w.safeCallRemove(event, repo); err != nil {
					return err
				}
			}
			if event.Op&fsnotify.Rename != 0 {
				if err := w.safeCallRename(event, repo); err != nil {
					return err
				}
			}

		case err, ok := <-w.watcher.Errors:
			if !ok {
				// errors channel closed: treat as clean shutdown
				return nil
			}
			// propagate watcher error to caller
			return fmt.Errorf("fsnotify error: %w", err)
		}
	}
}

// helper wrappers that avoid nil deref and let you convert handler panics to errors if desired
func (w *Watch) safeCallCreate(ev fsnotify.Event, repo types.LocalRepository) error {
	if w.events == nil {
		// decide policy: return error so caller can log/exit, or ignore
		return fmt.Errorf("events handler is nil")
	}
	w.events.Create(ev, repo)
	return nil
}
func (w *Watch) safeCallWrite(ev fsnotify.Event, repo types.LocalRepository) error {
	if w.events == nil {
		return fmt.Errorf("events handler is nil")
	}
	w.events.Write(ev, repo)
	return nil
}
func (w *Watch) safeCallRemove(ev fsnotify.Event, repo types.LocalRepository) error {
	if w.events == nil {
		return fmt.Errorf("events handler is nil")
	}
	w.events.Remove(ev, repo)
	return nil
}
func (w *Watch) safeCallRename(ev fsnotify.Event, repo types.LocalRepository) error {
	if w.events == nil {
		return fmt.Errorf("events handler is nil")
	}
	w.events.Rename(ev, repo)
	return nil
}