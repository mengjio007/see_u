package data

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Data struct {
	db *gorm.DB
}

func NewData(db *gorm.DB, logger log.Logger) (*Data, func(), error) {
	d := &Data{db: db}
	cleanup := func() {
		sqlDB, _ := db.DB()
		if sqlDB != nil {
			sqlDB.Close()
		}
	}
	return d, cleanup, nil
}

func NewDB(source string, maxIdle, maxOpen int) (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(source), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, err
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxIdleConns(maxIdle)
	sqlDB.SetMaxOpenConns(maxOpen)
	return db, nil
}

func NewGiftRepo(data *Data) *giftRepo {
	return &giftRepo{data: data}
}

// walletClient 钱包服务客户端
type walletClient struct {
	conn *grpc.ClientConn
}

func NewWalletClient(addr string) *walletClient {
	conn, err := grpc.DialContext(context.Background(), addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		// 返回一个空的客户端，实际调用时会失败
		return &walletClient{conn: nil}
	}
	return &walletClient{conn: conn}
}

func (c *walletClient) Deduct(ctx context.Context, requestID string, userID, amount int64, bizType, bizID, description string) (bool, int64, string, error) {
	// TODO: 实现gRPC调用
	// 模拟成功扣款
	return true, 10000 - amount, "success", nil
}

func (c *walletClient) Recharge(ctx context.Context, requestID string, userID, amount int64, bizType, bizID, description string) (bool, int64, error) {
	// TODO: 实现gRPC调用
	// 模拟成功充值
	return true, 10000 + amount, nil
}

// mqClient 消息队列客户端
type mqClient struct{}

func NewMQClient() *mqClient {
	return &mqClient{}
}

func (c *mqClient) Publish(ctx context.Context, topic string, data interface{}) error {
	// TODO: 实现MQ发布
	return nil
}
