//go:build wireinject
// +build wireinject

package main

import (
	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"

	"github.com/see_u/room-service/internal/biz"
	"github.com/see_u/room-service/internal/conf"
	"github.com/see_u/room-service/internal/data"
	"github.com/see_u/room-service/internal/server"
	"github.com/see_u/room-service/internal/service"
)

func wireApp(*conf.Server, *conf.Data, log.Logger) (*kratos.App, func(), error) {
	wire.Build(
		data.NewDB,
		data.NewRedis,
		data.NewData,
		data.NewRoomRepo,
		provideLiveConfig,
		biz.NewRoomUseCase,
		service.NewRoomService,
		server.NewGRPCServer,
		server.NewHTTPServer,
		newApp,
	)
	return nil, nil, nil
}

func provideLiveConfig(c *conf.Data) *biz.LiveConfig {
	return &biz.LiveConfig{
		RTMPBaseURL: c.Live.RTMPBaseURL,
		PlayBaseURL: c.Live.PlayBaseURL,
		Secret:      c.Live.Secret,
	}
}
