package biz

import (
	"context"
	"errors"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

var (
	ErrUserBanned     = errors.New("user is banned")
	ErrContentTooLong = errors.New("content too long")
	ErrSendTooFast    = errors.New("send too fast")
)

// Danmaku 弹幕领域模型
type Danmaku struct {
	ID        int64
	RoomID    int64
	UserID    int64
	Nickname  string
	Avatar    string
	Content   string
	Type      int32
	Color     string
	Position  int32
	CreatedAt time.Time
}

// DanmakuRepo 弹幕仓储接口
type DanmakuRepo interface {
	// 弹幕存储
	Save(ctx context.Context, danmaku *Danmaku) error
	GetHistory(ctx context.Context, roomID, cursor int64, limit int) ([]*Danmaku, int64, bool, error)

	// 房间广播
	Broadcast(ctx context.Context, roomID int64, danmaku *Danmaku) error
	Subscribe(ctx context.Context, roomID int64) (<-chan *Danmaku, error)

	// 限流
	CheckRateLimit(ctx context.Context, userID int64) (bool, error)

	// 禁言
	IsBanned(ctx context.Context, roomID, userID int64) (bool, error)
	BanUser(ctx context.Context, roomID, userID int64, duration time.Duration) error

	// 统计
	GetStats(ctx context.Context, roomID int64) (totalCount, todayCount, activeUsers int64, err error)
	ClearRoom(ctx context.Context, roomID int64) error
}

// DanmakuUseCase 弹幕业务逻辑
type DanmakuUseCase struct {
	repo   DanmakuRepo
	logger *log.Helper
}

func NewDanmakuUseCase(repo DanmakuRepo, logger log.Logger) *DanmakuUseCase {
	return &DanmakuUseCase{
		repo:   repo,
		logger: log.NewHelper(logger),
	}
}

// SendDanmaku 发送弹幕
func (uc *DanmakuUseCase) SendDanmaku(ctx context.Context, roomID, userID int64, nickname, avatar, content string, danmakuType, position int32, color string) (*Danmaku, error) {
	// 内容长度检查
	if len(content) > 200 {
		return nil, ErrContentTooLong
	}

	// 检查是否被禁言
	banned, err := uc.repo.IsBanned(ctx, roomID, userID)
	if err != nil {
		return nil, err
	}
	if banned {
		return nil, ErrUserBanned
	}

	// 限流检查
	allowed, err := uc.repo.CheckRateLimit(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, ErrSendTooFast
	}

	danmaku := &Danmaku{
		RoomID:    roomID,
		UserID:    userID,
		Nickname:  nickname,
		Avatar:    avatar,
		Content:   content,
		Type:      danmakuType,
		Color:     color,
		Position:  position,
		CreatedAt: time.Now(),
	}

	// 保存弹幕
	if err := uc.repo.Save(ctx, danmaku); err != nil {
		return nil, err
	}

	// 广播到房间
	if err := uc.repo.Broadcast(ctx, roomID, danmaku); err != nil {
		uc.logger.WithContext(ctx).Errorf("broadcast error: %v", err)
	}

	return danmaku, nil
}

// GetHistory 获取历史弹幕
func (uc *DanmakuUseCase) GetHistory(ctx context.Context, roomID, cursor int64, limit int) ([]*Danmaku, int64, bool, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	return uc.repo.GetHistory(ctx, roomID, cursor, limit)
}

// GetStats 获取统计信息
func (uc *DanmakuUseCase) GetStats(ctx context.Context, roomID int64) (totalCount, todayCount, activeUsers int64, err error) {
	return uc.repo.GetStats(ctx, roomID)
}

// BanUser 禁言用户
func (uc *DanmakuUseCase) BanUser(ctx context.Context, roomID, userID, duration int64) error {
	return uc.repo.BanUser(ctx, roomID, userID, time.Duration(duration)*time.Second)
}

// ClearRoom 清空房间弹幕
func (uc *DanmakuUseCase) ClearRoom(ctx context.Context, roomID int64) error {
	return uc.repo.ClearRoom(ctx, roomID)
}

// Subscribe 订阅房间弹幕
func (uc *DanmakuUseCase) Subscribe(ctx context.Context, roomID int64) (<-chan *Danmaku, error) {
	return uc.repo.Subscribe(ctx, roomID)
}
