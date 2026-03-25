package server

import (
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/grpc"

	pb "github.com/see_u/room-service/api/room/v1"
	"github.com/see_u/room-service/internal/service"
)

func NewGRPCServer(addr string, roomSvc *service.RoomService, logger log.Logger) *grpc.Server {
	var opts = []grpc.ServerOption{
		grpc.Middleware(recovery.Recovery()),
	}
	if addr != "" {
		opts = append(opts, grpc.Address(addr))
	}

	srv := grpc.NewServer(opts...)
	pb.RegisterRoomServer(srv.Server, roomSvc)
	return srv
}
