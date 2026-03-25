package server

import (
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/http"

	"github.com/see_u/live-service/internal/service"
)

func NewHTTPServer(addr string, liveSvc *service.LiveService, logger log.Logger) *http.Server {
	var opts = []http.ServerOption{
		http.Middleware(recovery.Recovery()),
	}
	if addr != "" {
		opts = append(opts, http.Address(addr))
	}

	srv := http.NewServer(opts...)
	return srv
}
