package router

import (
	"encoding/json"

	"github.com/Dishank-Sen/codeflow-daemon/types"
	"github.com/Dishank-Sen/codeflow-daemon/utils/logger"
	"github.com/lesismal/arpc"
)

type initRequest struct{
	WorkingDir string
	IgnoreFiles []string
}

type initResponse struct{
	Status int16
	Message string
}

func (r *Router) Init(ctx *arpc.Context){
	var req initRequest
	if err := json.Unmarshal(ctx.Message.Data(), &req); err != nil{
		logger.Error(err.Error())
		r.errorRes(ctx)
		return
	}
	logger.Info(req.WorkingDir)
	newRepo := types.LocalRepository{
		WorkingDir: req.WorkingDir,
		IgnoreFiles: req.IgnoreFiles,
		Active: false,
	}
	if err := r.store.Upsert(newRepo); err != nil{
		logger.Error(err.Error())
		r.errorRes(ctx)
		return
	}
	res := initResponse{
		Status: 200,
		Message: "Initiated Repository",
	}
	ctx.Write(res)
}