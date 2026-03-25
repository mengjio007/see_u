package data

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/see_u/danmaku-service/internal/biz"
)

type danmakuRepo struct {
	data *Data
}

func (r *danmakuRepo) Save(ctx context.Context, danmaku *biz.Danmaku) error {
	key := fmt.Sprintf("danmaku:history:%d", danmaku.RoomID)
	data, _ := json.Marshal(danmaku)

	// 使用Sorted Set存储，按时间戳排序
	score := float64(danmaku.CreatedAt.UnixMilli())
	pipe := r.data.rdb.Pipeline()
	pipe.ZAdd(ctx, key, redis.Z{Score: score, Member: string(data)})
	// 只保留最近1000条
	pipe.ZRemRangeByRank(ctx, key, 0, -1001)
	_, err := pipe.Exec(ctx)
	return err
}

func (r *danmakuRepo) GetHistory(ctx context.Context, roomID, cursor int64, limit int) ([]*biz.Danmaku, int64, bool, error) {
	key := fmt.Sprintf("danmaku:history:%d", roomID)

	var maxScore string
	if cursor > 0 {
		maxScore = fmt.Sprintf("(%d", cursor)
	} else {
		maxScore = "+inf"
	}

	results, err := r.data.rdb.ZRevRangeByScore(ctx, key, &redis.ZRangeBy{
		Min:   "-inf",
		Max:   maxScore,
		Count: int64(limit),
	}).Result()
	if err != nil {
		return nil, 0, false, err
	}

	danmakus := make([]*biz.Danmaku, 0, len(results))
	var lastTimestamp int64

	for _, data := range results {
		var d biz.Danmaku
		if err := json.Unmarshal([]byte(data), &d); err != nil {
			continue
		}
		danmakus = append(danmakus, &d)
		lastTimestamp = d.CreatedAt.UnixMilli()
	}

	hasMore := len(results) == limit
	return danmakus, lastTimestamp, hasMore, nil
}

func (r *danmakuRepo) Broadcast(ctx context.Context, roomID int64, danmaku *biz.Danmaku) error {
	key := fmt.Sprintf("danmaku:channel:%d", roomID)
	data, _ := json.Marshal(danmaku)
	return r.data.rdb.Publish(ctx, key, data).Err()
}

func (r *danmakuRepo) Subscribe(ctx context.Context, roomID int64) (<-chan *biz.Danmaku, error) {
	key := fmt.Sprintf("danmaku:channel:%d", roomID)
	pubsub := r.data.rdb.Subscribe(ctx, key)

	ch := make(chan *biz.Danmaku, 100)
	go func() {
		defer close(ch)
		defer pubsub.Close()

		for msg := range pubsub.Channel() {
			var d biz.Danmaku
			if err := json.Unmarshal([]byte(msg.Payload), &d); err != nil {
				continue
			}
			ch <- &d
		}
	}()

	return ch, nil
}

func (r *danmakuRepo) CheckRateLimit(ctx context.Context, userID int64) (bool, error) {
	key := fmt.Sprintf("danmaku:ratelimit:%d", userID)

	// 每秒最多3条
	pipe := r.data.rdb.Pipeline()
	incr := pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, time.Second)
	_, err := pipe.Exec(ctx)

	if err != nil {
		return false, err
	}

	return incr.Val() <= 3, nil
}

func (r *danmakuRepo) IsBanned(ctx context.Context, roomID, userID int64) (bool, error) {
	key := fmt.Sprintf("danmaku:ban:%d:%d", roomID, userID)
	exists, err := r.data.rdb.Exists(ctx, key).Result()
	return exists > 0, err
}

func (r *danmakuRepo) BanUser(ctx context.Context, roomID, userID int64, duration time.Duration) error {
	key := fmt.Sprintf("danmaku:ban:%d:%d", roomID, userID)
	return r.data.rdb.Set(ctx, key, "1", duration).Err()
}

func (r *danmakuRepo) GetStats(ctx context.Context, roomID int64) (totalCount, todayCount, activeUsers int64, err error) {
	// 总弹幕数
	totalKey := fmt.Sprintf("danmaku:stats:total:%d", roomID)
	totalCount, _ = r.data.rdb.Get(ctx, totalKey).Int64()

	// 今日弹幕数
	todayKey := fmt.Sprintf("danmaku:stats:today:%d", roomID)
	todayCount, _ = r.data.rdb.Get(ctx, todayKey).Int64()

	// 活跃用户数
	activeKey := fmt.Sprintf("danmaku:stats:active:%d", roomID)
	activeUsers, _ = r.data.rdb.SCard(ctx, activeKey).Result()

	return totalCount, todayCount, activeUsers, nil
}

func (r *danmakuRepo) ClearRoom(ctx context.Context, roomID int64) error {
	key := fmt.Sprintf("danmaku:history:%d", roomID)
	return r.data.rdb.Del(ctx, key).Err()
}
