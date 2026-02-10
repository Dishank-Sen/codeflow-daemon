package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/Dishank-Sen/codeflow-daemon/server"
	"github.com/Dishank-Sen/codeflow-daemon/utils/logger"
)

// WorkingDirectory=/opt/codeflow-daemon

func main(){
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	svr := server.NewServer(ctx)

	if err := svr.Listen(); err != nil{
		logger.Error(fmt.Sprintf("error in listening: %v", err))
	}
}