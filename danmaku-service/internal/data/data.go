package data

import (
	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
)

type Data struct {
	rdb *redis.Client
}

func NewData(rdb *redis.Client, logger log.Logger) (*Data, func(), error) {
	d := &Data{rdb: rdb}
	cleanup := func() {
		rdb.Close()
	}
	return d, cleanup, nil
}

func NewRedis(addr, password string, db int) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
}

func NewDanmakuRepo(data *Data) *danmakuRepo {
	return &danmakuRepo{data: data}
}
