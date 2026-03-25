package main

import (
	"context"
	"flag"
	"os"
	"time"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/file"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/logging"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/http"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/see_u/gateway/internal/conf"
	"github.com/see_u/gateway/internal/proxy"
)

var flagconf string

func init() {
	flag.StringVar(&flagconf, "conf", "../../configs/config.yaml", "config path")
}

func newHTTPServer(addr string, logger log.Logger, p *proxy.Proxy) *http.Server {
	var opts = []http.ServerOption{
		http.Address(addr),
		http.Middleware(
			recovery.Recovery(),
			logging.Server(logger),
		),
	}
	srv := http.NewServer(opts...)
	p.RegisterRoutes(srv)
	return srv
}

func main() {
	flag.Parse()
	logger := log.With(log.NewStdLogger(os.Stdout),
		"ts", log.DefaultTimestamp,
		"caller", log.DefaultCaller,
	)

	// 加载配置
	c := config.New(
		config.WithSource(
			file.NewSource(flagconf),
		),
	)
	if err := c.Load(); err != nil {
		panic(err)
	}

	var bc conf.Bootstrap
	if err := c.Scan(&bc); err != nil {
		panic(err)
	}

	// 创建gRPC连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	connOpts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	userConn, _ := grpc.DialContext(ctx, bc.Endpoints.UserService, connOpts...)
	roomConn, _ := grpc.DialContext(ctx, bc.Endpoints.RoomService, connOpts...)
	liveConn, _ := grpc.DialContext(ctx, bc.Endpoints.LiveService, connOpts...)
	danmakuConn, _ := grpc.DialContext(ctx, bc.Endpoints.DanmakuService, connOpts...)
	giftConn, _ := grpc.DialContext(ctx, bc.Endpoints.GiftService, connOpts...)
	walletConn, _ := grpc.DialContext(ctx, bc.Endpoints.WalletService, connOpts...)
	imConn, _ := grpc.DialContext(ctx, bc.Endpoints.IMService, connOpts...)

	// 创建代理
	p := proxy.NewProxy(
		userConn,
		roomConn,
		liveConn,
		danmakuConn,
		giftConn,
		walletConn,
		imConn,
	)

	httpServer := newHTTPServer(bc.Server.Http.Addr, logger, p)

	app := kratos.New(
		kratos.Name("gateway"),
		kratos.Logger(logger),
		kratos.Server(httpServer),
	)

	if err := app.Run(); err != nil {
		panic(err)
	}
}
