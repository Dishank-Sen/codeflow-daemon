package create

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Dishank-Sen/codeflow-daemon/tracker/interfaces"
	roottimeline "github.com/Dishank-Sen/codeflow-daemon/tracker/rootTimeline"
	"github.com/Dishank-Sen/codeflow-daemon/types"
	"github.com/Dishank-Sen/codeflow-daemon/utils/logger"
	"github.com/fsnotify/fsnotify"
)

type Create struct {
	event   fsnotify.Event
	watcher interfaces.IWatcher
	ctx     context.Context
	cancel  context.CancelFunc
	repo    types.LocalRepository
}

func NewCreate(ctx context.Context, event fsnotify.Event, watcher interfaces.IWatcher, repo types.LocalRepository) *Create {
	ctx, cancel := context.WithCancel(ctx)

	return &Create{
		event:   event,
		watcher: watcher,
		ctx:     ctx,
		cancel:  cancel,
		repo:    repo,
	}
}

func (c *Create) Trigger() error {
	path := c.event.Name
	name := filepath.Base(path)
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.IsDir() {
		logger.Info(fmt.Sprintf("folder created: %s", path))
		// add folder to watcher
		if err := c.watcher.AddToWatcher(path, info); err != nil {
			return err
		}
	} else {
		msg := fmt.Sprintf("file created: %s", path)
		logger.Info(msg)
	}

	var data = types.Create{
		Path:       path,
		Name:       name,
		Action:     "create",
		IsDir:      info.IsDir(),
		Size:       info.Size(),
		CreateTime: time.Now(),
	}

	// add file to .codeflow/root-timeline
	return roottimeline.Save(data, c.repo)
}
