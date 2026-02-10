package router

import (
	"encoding/json"

	"github.com/Dishank-Sen/codeflow-daemon/utils/logger"
	"github.com/lesismal/arpc"
)

type request struct{
	WorkingDir string
	IgnoreFiles []string
}

type response struct{
	Status int16
	Message string
}

func (r *Router) Start(ctx *arpc.Context){
	var req request
	if err := json.Unmarshal(ctx.Message.Data(), &req); err != nil{
		res := response{
			Status: 500,
			Message: err.Error(),
		}
		ctx.Write(res)
	}
	logger.Info(req.WorkingDir)
	
	res := response{
		Status: 200,
		Message: "started tracking",
	}
	ctx.Write(res)
}