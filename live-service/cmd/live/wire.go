//go:build wireinject
// +build wireinject

package main

import (
	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"

	"github.com/see_u/live-service/internal/biz"
	"github.com/see_u/live-service/internal/conf"
	"github.com/see_u/live-service/internal/data"
	"github.com/see_u/live-service/internal/server"
	"github.com/see_u/live-service/internal/service"
)

func wireApp(*conf.Server, *conf.Data, log.Logger) (*kratos.App, func(), error) {
	wire.Build(
		data.NewDB,
		data.NewRedis,
		data.NewData,
		data.NewLiveRepo,
		provideCDNConfig,
		biz.NewLiveUseCase,
		service.NewLiveService,
		server.NewGRPCServer,
		server.NewHTTPServer,
		newApp,
	)
	return nil, nil, nil
}

func provideCDNConfig(c *conf.Data) *biz.CDNConfig {
	return &biz.CDNConfig{
		RTMPServer:  c.CDN.RTMPServer,
		HTTPSServer: c.CDN.HTTPSServer,
		PlayDomain:  c.CDN.PlayDomain,
		Secret:      c.CDN.Secret,
	}
}
