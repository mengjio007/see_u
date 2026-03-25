package biz

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

var (
	ErrRoomNotFound    = errors.New("room not found")
	ErrRoomNotOwner    = errors.New("not room owner")
	ErrRoomAlreadyLive = errors.New("room already in live")
	ErrRoomNotLive     = errors.New("room not in live")
)

// LiveConfig 直播配置
type LiveConfig struct {
	RTMPBaseURL string
	PlayBaseURL string
	Secret      string
}

// RoomUseCase 直播间业务逻辑
type RoomUseCase struct {
	repo   RoomRepo
	live   *LiveConfig
	logger *log.Helper
}

// NewRoomUseCase 创建直播间业务实例
func NewRoomUseCase(repo RoomRepo, live *LiveConfig, logger log.Logger) *RoomUseCase {
	return &RoomUseCase{
		repo:   repo,
		live:   live,
		logger: log.NewHelper(logger),
	}
}

// CreateRoom 创建房间
func (uc *RoomUseCase) CreateRoom(ctx context.Context, ownerID int64, title, cover, category string, tags []string) (*Room, error) {
	room := &Room{
		OwnerID:  ownerID,
		Title:    title,
		Cover:    cover,
		Category: category,
		Tags:     tags,
		Status:   2, // 未开播
	}
	return uc.repo.Create(ctx, room)
}

// GetRoom 获取房间
func (uc *RoomUseCase) GetRoom(ctx context.Context, roomID int64) (*Room, error) {
	return uc.repo.GetByID(ctx, roomID)
}

// UpdateRoom 更新房间
func (uc *RoomUseCase) UpdateRoom(ctx context.Context, roomID, ownerID int64, title, cover, category string, tags []string) (*Room, error) {
	room, err := uc.repo.GetByID(ctx, roomID)
	if err != nil {
		return nil, ErrRoomNotFound
	}
	if room.OwnerID != ownerID {
		return nil, ErrRoomNotOwner
	}

	if title != "" {
		room.Title = title
	}
	if cover != "" {
		room.Cover = cover
	}
	if category != "" {
		room.Category = category
	}
	if len(tags) > 0 {
		room.Tags = tags
	}

	return uc.repo.Update(ctx, room)
}

// DeleteRoom 删除房间
func (uc *RoomUseCase) DeleteRoom(ctx context.Context, roomID, ownerID int64) error {
	room, err := uc.repo.GetByID(ctx, roomID)
	if err != nil {
		return ErrRoomNotFound
	}
	if room.OwnerID != ownerID {
		return ErrRoomNotOwner
	}
	return uc.repo.Delete(ctx, roomID)
}

// ListRooms 房间列表
func (uc *RoomUseCase) ListRooms(ctx context.Context, category string, status int32, page, pageSize int) ([]*Room, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	offset := (page - 1) * pageSize
	return uc.repo.List(ctx, category, status, offset, pageSize)
}

// StartLive 开播
func (uc *RoomUseCase) StartLive(ctx context.Context, roomID, ownerID int64) (pushURL, streamKey string, err error) {
	room, err := uc.repo.GetByID(ctx, roomID)
	if err != nil {
		return "", "", ErrRoomNotFound
	}
	if room.OwnerID != ownerID {
		return "", "", ErrRoomNotOwner
	}
	if room.Status == 1 {
		return "", "", ErrRoomAlreadyLive
	}

	// 生成推流地址
	streamKey = uc.generateStreamKey(roomID, ownerID)
	pushURL = fmt.Sprintf("%s/%d?%s", uc.live.RTMPBaseURL, roomID, streamKey)

	// 更新状态
	if err := uc.repo.StartLive(ctx, roomID); err != nil {
		return "", "", err
	}

	return pushURL, streamKey, nil
}

// StopLive 关播
func (uc *RoomUseCase) StopLive(ctx context.Context, roomID, ownerID int64) error {
	room, err := uc.repo.GetByID(ctx, roomID)
	if err != nil {
		return ErrRoomNotFound
	}
	if room.OwnerID != ownerID {
		return ErrRoomNotOwner
	}
	if room.Status != 1 {
		return ErrRoomNotLive
	}

	return uc.repo.StopLive(ctx, roomID)
}

// GetLiveStatus 获取直播状态
func (uc *RoomUseCase) GetLiveStatus(ctx context.Context, roomID int64) (status int32, onlineCount, duration int64, err error) {
	room, err := uc.repo.GetByID(ctx, roomID)
	if err != nil {
		return 0, 0, 0, ErrRoomNotFound
	}

	status = room.Status
	onlineCount = room.OnlineCount

	if room.Status == 1 && room.StartedAt != nil {
		duration = int64(time.Since(*room.StartedAt).Seconds())
	}

	return status, onlineCount, duration, nil
}

// EnterRoom 进入房间
func (uc *RoomUseCase) EnterRoom(ctx context.Context, roomID, userID int64) (string, error) {
	_, err := uc.repo.GetByID(ctx, roomID)
	if err != nil {
		return "", ErrRoomNotFound
	}

	// 添加到在线列表
	if err := uc.repo.AddViewer(ctx, roomID, userID); err != nil {
		return "", err
	}

	// 生成播放地址
	playURL := fmt.Sprintf("%s/%d.flv", uc.live.PlayBaseURL, roomID)

	return playURL, nil
}

// LeaveRoom 离开房间
func (uc *RoomUseCase) LeaveRoom(ctx context.Context, roomID, userID int64) error {
	return uc.repo.RemoveViewer(ctx, roomID, userID)
}

// GetOnlineCount 获取在线人数
func (uc *RoomUseCase) GetOnlineCount(ctx context.Context, roomID int64) (int64, error) {
	return uc.repo.GetOnlineCount(ctx, roomID)
}

// generateStreamKey 生成推流密钥
func (uc *RoomUseCase) generateStreamKey(roomID, ownerID int64) string {
	data := fmt.Sprintf("%d:%d:%s", roomID, ownerID, uc.live.Secret)
	hash := md5.Sum([]byte(data))
	return hex.EncodeToString(hash[:])
}
