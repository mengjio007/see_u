//go:build wireinject
// +build wireinject

package main

import (
	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"

	"github.com/see_u/danmaku-service/internal/biz"
	"github.com/see_u/danmaku-service/internal/conf"
	"github.com/see_u/danmaku-service/internal/data"
	"github.com/see_u/danmaku-service/internal/server"
	"github.com/see_u/danmaku-service/internal/service"
)

func wireApp(*conf.Server, *conf.Data, log.Logger) (*kratos.App, func(), error) {
	wire.Build(
		data.NewRedis,
		data.NewData,
		data.NewDanmakuRepo,
		biz.NewDanmakuUseCase,
		service.NewDanmakuService,
		server.NewGRPCServer,
		newApp,
	)
	return nil, nil, nil
}
