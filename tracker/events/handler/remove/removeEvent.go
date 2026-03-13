package remove

import (
	"context"
	"fmt"
	"path/filepath"
	"time"
	"github.com/Dishank-Sen/codeflow-daemon/tracker/interfaces"
	roottimeline "github.com/Dishank-Sen/codeflow-daemon/tracker/rootTimeline"
	"github.com/Dishank-Sen/codeflow-daemon/types"
	"github.com/Dishank-Sen/codeflow-daemon/utils/logger"
	"github.com/fsnotify/fsnotify"
)

type Remove struct {
	event   fsnotify.Event
	watcher interfaces.IWatcher
	ctx     context.Context
	cancel  context.CancelFunc
	repo    types.LocalRepository
}

func NewRemove(ctx context.Context, event fsnotify.Event, watcher interfaces.IWatcher, repo types.LocalRepository) *Remove {
	ctx, cancel := context.WithCancel(ctx)

	return &Remove{
		event:   event,
		watcher: watcher,
		ctx:     ctx,
		cancel:  cancel,
		repo:    repo,
	}
}

func (r *Remove) Trigger() error {
	wd := r.repo.WorkingDir
	absPath := r.event.Name

	relPath, err := filepath.Rel(wd, absPath)
	if err != nil{
		return err
	}

	relPath = filepath.ToSlash(relPath)

	name := filepath.Base(relPath)
	logger.Info(fmt.Sprintf("file removed: %s", relPath))

	var data = types.Remove{
		Path:       relPath,
		Name:       name,
		Action:     "remove",
		Timestamp: time.Now(),
	}

	// add file to .codeflow/root-timeline
	return roottimeline.Save(data, r.repo)
}