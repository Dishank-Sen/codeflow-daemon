package server

import (
	"context"
	"fmt"
	"net"
	"os"
	"runtime"

	"github.com/Dishank-Sen/codeflow-daemon/router"
	"github.com/Dishank-Sen/codeflow-daemon/utils/logger"
	"github.com/lesismal/arpc"
)

type Server struct{
	server *arpc.Server
	router *router.Router
	ctx context.Context
	cancel context.CancelFunc
}

func NewServer(ctx context.Context) (*Server, error){
	ctx, cancel := context.WithCancel(ctx)

	s := arpc.NewServer()
	r, err := router.NewRouter(ctx, s.Handler)
	if err != nil{
		cancel()
		return nil, err
	}

	return &Server{
		server: s,
		router: r,
		ctx: ctx,
		cancel: cancel,
	}, nil
}

func (s *Server) Listen() error{
	defer s.cancel()
	go func(ctx context.Context) {
		<-ctx.Done()
		s.shutdown()
	}(s.ctx)

	if s.server == nil{
		s.cancel()
		return fmt.Errorf("server not initialized")
	}
	ln, err := s.newListener()
	if err != nil{
		s.cancel()
		return err
	}
	go s.router.HandleRoutes()
	return s.server.Serve(ln)
}

func (s *Server) newListener() (net.Listener, error) {
    switch runtime.GOOS {

    case "windows":
        // simplest + recommended
        return net.Listen("tcp", "127.0.0.1:43899")

    case "linux", "darwin":
        sock := "/tmp/codeflow.sock"
        os.Remove(sock) // important: remove stale socket
        return net.Listen("unix", sock)

    default:
        return net.Listen("tcp", "127.0.0.1:43899")
    }
}

func (s *Server) shutdown(){
	logger.Info("server shuttting down..")
	s.server.Shutdown(context.Background())
}