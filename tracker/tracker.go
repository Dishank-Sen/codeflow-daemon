package tracker

import (
	"context"

	"github.com/Dishank-Sen/codeflow-daemon/store"
	"github.com/Dishank-Sen/codeflow-daemon/tracker/events"
	"github.com/Dishank-Sen/codeflow-daemon/tracker/watcher"
	"github.com/Dishank-Sen/codeflow-daemon/types"
)

type Tracker struct{
	watcher *watcher.Watch
	store *store.Store
	ctx context.Context
	cancel context.CancelFunc
}

func NewTracker(ctx context.Context) (*Tracker, error){
	ctx, cancel := context.WithCancel(ctx)
	w, err := watcher.NewWatcher(ctx)
	if err != nil{
		cancel()
		return nil, err
	}
	e := events.NewEvents(w, ctx)
	w.SetEvents(e)

	s := store.NewStore()
	return &Tracker{
		watcher: w,
		store: s,
		ctx: ctx,
		cancel: cancel,
	}, nil
}

func (t *Tracker) StartTracking(repo types.LocalRepository) error{
	return t.watcher.Start(repo)
}