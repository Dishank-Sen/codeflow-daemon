package router

import (
	"github.com/Dishank-Sen/codeflow-daemon/store"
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
}

func NewRouter(h arpc.Handler) *Router{
	s := store.NewStore()
	return &Router{
		handler: h,
		store: s,
	}
}

func (r *Router) HandleRoutes(){
	r.handler.Handle("/ping", func(ctx *arpc.Context) {
		logger.Debug("ping route")
		data := ctx.Message.Data()
		logger.Info(string(data))
		ctx.Write("pong")
	})

	r.handler.Handle("/start", r.Start)
}

func (r *Router) errorRes(ctx *arpc.Context){
	res := errorRes{
		Status: 500,
		Message: "Dameon error",
	}
	ctx.Write(res)
}