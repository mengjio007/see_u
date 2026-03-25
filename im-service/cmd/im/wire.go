//go:build wireinject
// +build wireinject

package main

import (
	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"

	"github.com/see_u/im-service/internal/biz"
	"github.com/see_u/im-service/internal/conf"
	"github.com/see_u/im-service/internal/data"
	"github.com/see_u/im-service/internal/server"
	"github.com/see_u/im-service/internal/service"
)

func wireApp(*conf.Server, *conf.Data, log.Logger) (*kratos.App, func(), error) {
	wire.Build(
		data.NewDB,
		data.NewData,
		data.NewIMRepo,
		biz.NewIMUseCase,
		service.NewIMService,
		server.NewGRPCServer,
		newApp,
	)
	return nil, nil, nil
}
