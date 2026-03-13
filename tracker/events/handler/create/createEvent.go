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
	wd := c.repo.WorkingDir
	absPath := c.event.Name

	info, err := os.Stat(absPath)
	if err != nil {
		return err
	}

	// convert to repo-relative path
	relPath, err := filepath.Rel(wd, absPath)
	if err != nil {
		return err
	}

	// normalize path separator (important for cross-platform)
	relPath = filepath.ToSlash(relPath)

	name := filepath.Base(relPath)

	if info.IsDir() {
		logger.Info(fmt.Sprintf("folder created: %s", relPath))

		// watcher still needs absolute path
		if err := c.watcher.AddToWatcher(absPath, info); err != nil {
			return err
		}
	} else {
		logger.Info(fmt.Sprintf("file created: %s", relPath))
	}

	data := types.Create{
		Path:      relPath,
		Name:      name,
		Action:    "create",
		IsDir:     info.IsDir(),
		Size:      info.Size(),
		Timestamp: time.Now(),
	}

	// add file to .codeflow/root-timeline
	return roottimeline.Save(data, c.repo)
}