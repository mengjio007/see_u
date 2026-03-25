package server

import (
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/grpc"

	pb "github.com/see_u/live-service/api/live/v1"
	"github.com/see_u/live-service/internal/service"
)

func NewGRPCServer(addr string, liveSvc *service.LiveService, logger log.Logger) *grpc.Server {
	var opts = []grpc.ServerOption{
		grpc.Middleware(recovery.Recovery()),
	}
	if addr != "" {
		opts = append(opts, grpc.Address(addr))
	}

	srv := grpc.NewServer(opts...)
	pb.RegisterLiveServer(srv.Server, liveSvc)
	return srv
}
