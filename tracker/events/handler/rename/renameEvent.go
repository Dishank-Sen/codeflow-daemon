package rename

import (
	"context"
	"os"
	"path/filepath"
	"time"
	"github.com/Dishank-Sen/codeflow-daemon/tracker/interfaces"
	roottimeline "github.com/Dishank-Sen/codeflow-daemon/tracker/rootTimeline"
	"github.com/Dishank-Sen/codeflow-daemon/types"
)

type Rename struct {
	oldPath string
	newPath string
	watcher interfaces.IWatcher
	ctx     context.Context
	cancel  context.CancelFunc
	repo    types.LocalRepository
}

func NewRename(ctx context.Context, oldPath string, newpath string, watcher interfaces.IWatcher, repo types.LocalRepository) *Rename {
	ctx, cancel := context.WithCancel(ctx)

	return &Rename{
		oldPath: oldPath,
		newPath: newpath,
		watcher: watcher,
		ctx:     ctx,
		cancel:  cancel,
		repo:    repo,
	}
}

func (r *Rename) Trigger() error {
	wd := r.repo.WorkingDir

	newName := filepath.Base(r.newPath)
	oldName := filepath.Base(r.oldPath)

	// stat new path
	info, err := os.Stat(r.newPath)
	if err != nil {
		return err
	}

	// convert to repo-relative paths
	relNewPath, err := filepath.Rel(wd, r.newPath)
	if err != nil {
		return err
	}

	relOldPath, err := filepath.Rel(wd, r.oldPath)
	if err != nil {
		return err
	}

	// normalize for cross-platform consistency
	relNewPath = filepath.ToSlash(relNewPath)
	relOldPath = filepath.ToSlash(relOldPath)

	// safety check: ensure paths stay inside repo
	if filepath.IsAbs(relNewPath) || filepath.IsAbs(relOldPath) {
		return nil
	}

	dataRec := types.Rename{
		Path:      relNewPath,
		Name:      newName,
		Action:    "rename",
		OldPath:   relOldPath,
		OldName:   oldName,
		IsDir:     info.IsDir(),
		Size:      info.Size(),
		Timestamp: time.Now(),
	}

	return roottimeline.Save(dataRec, r.repo)
}