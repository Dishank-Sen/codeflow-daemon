package router

import (
	"encoding/json"
	"fmt"

	"github.com/Dishank-Sen/codeflow-daemon/types"
	"github.com/Dishank-Sen/codeflow-daemon/utils/logger"
	"github.com/lesismal/arpc"
)

type startRequest struct{
	WorkingDir string
	IgnoreFiles []string
}

type startResponse struct{
	Status int16
	Message string
}

func (r *Router) Start(ctx *arpc.Context){
	var req startRequest
	if err := json.Unmarshal(ctx.Message.Data(), &req); err != nil{
		logger.Error(err.Error())
		r.errorRes(ctx)
		return
	}
	repo := types.LocalRepository{
		WorkingDir: req.WorkingDir,
		IgnoreFiles: req.IgnoreFiles,
		Active: true,
	}
	if err := r.store.Upsert(repo); err != nil{
		logger.Error(err.Error())
		r.errorRes(ctx)
		return
	}
	
	go func(repo types.LocalRepository) {
		if err := r.tracker.StartTracking(repo); err != nil{
			logger.Error(fmt.Sprintf("error while tracking: %v", err))
			return
		}
	}(repo)

	res := startResponse{
		Status: 200,
		Message: "started tracking",
	}
	ctx.Write(res)
}