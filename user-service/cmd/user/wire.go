//go:build wireinject
// +build wireinject

package main

import (
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"

	"github.com/see_u/user-service/internal/biz"
	"github.com/see_u/user-service/internal/conf"
	"github.com/see_u/user-service/internal/data"
	"github.com/see_u/user-service/internal/server"
	"github.com/see_u/user-service/internal/service"
)

// wireApp 注入依赖
func wireApp(*conf.Server, *conf.Data, log.Logger) (*kratos.App, func(), error) {
	wire.Build(
		// Data层
		data.NewDB,
		data.NewRedis,
		data.NewData,
		data.NewUserRepo,
		data.NewRelationRepo,
		// Biz层
		biz.NewUserUseCase,
		biz.NewRelationUseCase,
		provideJWTConfig,
		// Service层
		service.NewUserService,
		// Server层
		server.NewGRPCServer,
		server.NewHTTPServer,
		// App
		newApp,
	)
	return nil, nil, nil
}

func provideJWTConfig(c *conf.Data) *biz.JWTConfig {
	return &biz.JWTConfig{
		Secret:        c.Jwt.Secret,
		AccessExpire:  c.Jwt.AccessExpire.Duration,
		RefreshExpire: c.Jwt.RefreshExpire.Duration,
	}
}
