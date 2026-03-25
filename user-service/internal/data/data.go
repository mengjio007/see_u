package data

import (
	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/see_u/user-service/internal/biz"
)

// Data 数据层依赖
type Data struct {
	db  *gorm.DB
	rdb *redis.Client
}

// NewData 创建Data实例
func NewData(db *gorm.DB, rdb *redis.Client, logger log.Logger) (*Data, func(), error) {
	d := &Data{db: db, rdb: rdb}
	cleanup := func() {
		sqlDB, _ := db.DB()
		if sqlDB != nil {
			sqlDB.Close()
		}
		if err := rdb.Close(); err != nil {
			logger.Log(log.LevelError, "msg", "failed to close redis", "error", err)
		}
	}
	return d, cleanup, nil
}

// NewDB 创建GORM DB实例
func NewDB(cfg *DatabaseConfig) (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(cfg.Source), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxIdleConns(cfg.MaxIdle)
	sqlDB.SetMaxOpenConns(cfg.MaxOpen)
	return db, nil
}

// NewRedis 创建Redis客户端
func NewRedis(cfg *RedisConfig) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})
	return rdb, nil
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Source  string
	MaxIdle int
	MaxOpen int
}

// RedisConfig Redis配置
type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

// NewUserRepo 创建用户仓储
func NewUserRepo(data *Data) biz.UserRepo {
	return &userRepo{data: data}
}

// NewRelationRepo 创建关系仓储
func NewRelationRepo(data *Data) biz.RelationRepo {
	return &relationRepo{data: data}
}
