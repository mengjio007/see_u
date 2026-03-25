//go:build wireinject
// +build wireinject

package main

import (
	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"

	"github.com/see_u/wallet-service/internal/biz"
	"github.com/see_u/wallet-service/internal/conf"
	"github.com/see_u/wallet-service/internal/data"
	"github.com/see_u/wallet-service/internal/server"
	"github.com/see_u/wallet-service/internal/service"
)

func wireApp(*conf.Server, *conf.Data, log.Logger) (*kratos.App, func(), error) {
	wire.Build(
		data.NewDB,
		data.NewData,
		data.NewWalletRepo,
		biz.NewWalletUseCase,
		service.NewWalletService,
		server.NewGRPCServer,
		newApp,
	)
	return nil, nil, nil
}
