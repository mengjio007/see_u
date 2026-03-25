package biz

import (
	"context"
	"time"
)

// Room 直播间领域模型
type Room struct {
	ID           int64
	OwnerID      int64
	Title        string
	Cover        string
	Category     string
	Tags         []string
	Status       int32 // 0关闭 1直播中 2未开播
	OnlineCount  int64
	TotalViewers int64
	StartedAt    *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// RoomRepo 直播间仓储接口
type RoomRepo interface {
	Create(ctx context.Context, room *Room) (*Room, error)
	GetByID(ctx context.Context, id int64) (*Room, error)
	GetByOwnerID(ctx context.Context, ownerID int64) (*Room, error)
	Update(ctx context.Context, room *Room) (*Room, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, category string, status int32, offset, limit int) ([]*Room, int64, error)

	// 直播状态
	StartLive(ctx context.Context, roomID int64) error
	StopLive(ctx context.Context, roomID int64) error

	// 在线观众
	AddViewer(ctx context.Context, roomID, userID int64) error
	RemoveViewer(ctx context.Context, roomID, userID int64) error
	GetOnlineCount(ctx context.Context, roomID int64) (int64, error)
	GetViewers(ctx context.Context, roomID int64) ([]int64, error)
}
