package router

import (
	"context"

	"github.com/Dishank-Sen/codeflow-daemon/store"
	"github.com/Dishank-Sen/codeflow-daemon/tracker"
	"github.com/Dishank-Sen/codeflow-daemon/utils/logger"
	"github.com/lesismal/arpc"
)

type errorRes struct{
	Status int16
	Message string
}

type Router struct{
	handler arpc.Handler
	store *store.Store
	tracker *tracker.Tracker
	ctx context.Context
	cancel context.CancelFunc
}

func NewRouter(ctx context.Context, h arpc.Handler) (*Router, error){
	ctx, cancel := context.WithCancel(ctx)
	s := store.NewStore()
	t, err := tracker.NewTracker(ctx)
	if err != nil{
		cancel()
		return nil, err
	}
	return &Router{
		handler: h,
		store: s,
		tracker: t,
		ctx: ctx,
		cancel: cancel,
	}, nil
}

func (r *Router) HandleRoutes(){
	r.handler.Handle("/ping", func(ctx *arpc.Context) {
		logger.Debug("ping route")
		data := ctx.Message.Data()
		logger.Info(string(data))
		ctx.Write("pong")
	})

	r.handler.Handle("/start", r.Start)
	r.handler.Handle("/init", r.Init)
	r.handler.Handle("/login", r.Login)
}

func (r *Router) errorRes(ctx *arpc.Context){
	res := errorRes{
		Status: 500,
		Message: "Dameon error",
	}
	ctx.Write(res)
}