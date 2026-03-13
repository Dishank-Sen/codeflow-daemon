package move

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Dishank-Sen/codeflow-daemon/tracker/interfaces"
	roottimeline "github.com/Dishank-Sen/codeflow-daemon/tracker/rootTimeline"
	"github.com/Dishank-Sen/codeflow-daemon/types"
)

type Move struct {
	oldPath string
	newPath string
	watcher interfaces.IWatcher
	ctx     context.Context
	cancel  context.CancelFunc
	repo    types.LocalRepository
}

func NewMove(ctx context.Context, oldPath, newPath string, watcher interfaces.IWatcher, repo types.LocalRepository) *Move {
	ctx, cancel := context.WithCancel(ctx)

	return &Move{
		oldPath: filepath.Clean(oldPath),
		newPath: filepath.Clean(newPath),
		watcher: watcher,
		ctx:     ctx,
		cancel:  cancel,
		repo:    repo,
	}
}

func (m *Move) Trigger() error {
	wd := m.repo.WorkingDir
	// remove the node by old path
	absOld := filepath.Clean(m.oldPath)
	absNew := filepath.Clean(m.newPath)

	// best-effort stat new path for metadata
	info, err := os.Stat(absNew)
	if err != nil{
		return err
	}
	
	relOld, err := filepath.Rel(wd, absOld)
	if err != nil{
		return err
	}

	relOld = filepath.ToSlash(relOld)

	relNew, err := filepath.Rel(wd, absNew)
	if err != nil{
		return err
	}

	relNew = filepath.ToSlash(relNew)

	// save timeline record (reuse types.Rename or create a types.Move)
	data := types.Move{
		Path:       relNew,
		Name:       filepath.Base(relNew),
		Action:     "move",
		OldPath:    relOld,
		OldName:    filepath.Base(relOld),
		IsDir:      info != nil && info.IsDir(),
		Size:       0,
		Timestamp: time.Now(),
	}
	if info != nil {
		data.Size = info.Size()
	}

	if err := roottimeline.Save(data, m.repo); err != nil {
		return fmt.Errorf("save timeline: %w", err)
	}
	return nil
}