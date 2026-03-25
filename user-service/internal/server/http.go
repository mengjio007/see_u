package server

import (
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/http"

	pb "github.com/see_u/user-service/api/user/v1"
	"github.com/see_u/user-service/internal/service"
)

func NewHTTPServer(addr string, userSvc *service.UserService, logger log.Logger) *http.Server {
	var opts = []http.ServerOption{
		http.Middleware(recovery.Recovery()),
	}
	if addr != "" {
		opts = append(opts, http.Address(addr))
	}

	srv := http.NewServer(opts...)
	pb.RegisterUserHTTPServer(srv, userSvc)
	return srv
}
