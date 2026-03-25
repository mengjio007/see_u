//go:build wireinject
// +build wireinject

package main

import (
	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"

	"github.com/see_u/gift-service/internal/biz"
	"github.com/see_u/gift-service/internal/conf"
	"github.com/see_u/gift-service/internal/data"
	"github.com/see_u/gift-service/internal/server"
	"github.com/see_u/gift-service/internal/service"
)

func wireApp(*conf.Server, *conf.Data, log.Logger) (*kratos.App, func(), error) {
	wire.Build(
		data.NewDB,
		data.NewData,
		data.NewGiftRepo,
		provideWalletClient,
		provideMQClient,
		biz.NewGiftUseCase,
		service.NewGiftService,
		server.NewGRPCServer,
		newApp,
	)
	return nil, nil, nil
}

func provideWalletClient(c *conf.Data) biz.WalletClient {
	return data.NewWalletClient(c.WalletAddr)
}

func provideMQClient() biz.MessageQueue {
	return data.NewMQClient()
}
