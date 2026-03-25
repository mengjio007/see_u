package data

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/see_u/room-service/internal/biz"
)

type Room struct {
	ID           int64  `gorm:"primaryKey"`
	OwnerID      int64  `gorm:"index:idx_owner"`
	Title        string `gorm:"size:128"`
	Cover        string `gorm:"size:256"`
	Category     string `gorm:"size:64;index:idx_category"`
	Tags         string `gorm:"size:512"`
	Status       int32  `gorm:"index:idx_status;default:2"`
	OnlineCount  int64
	TotalViewers int64
	StartedAt    *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (Room) TableName() string {
	return "room"
}

type roomRepo struct {
	data *Data
}

func (r *roomRepo) Create(ctx context.Context, room *biz.Room) (*biz.Room, error) {
	po := &Room{
		OwnerID:  room.OwnerID,
		Title:    room.Title,
		Cover:    room.Cover,
		Category: room.Category,
		Status:   room.Status,
	}
	if len(room.Tags) > 0 {
		tagsJSON, _ := json.Marshal(room.Tags)
		po.Tags = string(tagsJSON)
	}
	if err := r.data.db.WithContext(ctx).Create(po).Error; err != nil {
		return nil, err
	}
	return r.toDomain(po), nil
}

func (r *roomRepo) GetByID(ctx context.Context, id int64) (*biz.Room, error) {
	var po Room
	if err := r.data.db.WithContext(ctx).First(&po, id).Error; err != nil {
		return nil, err
	}

	// 从Redis获取实时在线人数
	count, _ := r.getOnlineCount(ctx, id)
	po.OnlineCount = count

	return r.toDomain(&po), nil
}

func (r *roomRepo) GetByOwnerID(ctx context.Context, ownerID int64) (*biz.Room, error) {
	var po Room
	if err := r.data.db.WithContext(ctx).Where("owner_id = ?", ownerID).First(&po).Error; err != nil {
		return nil, err
	}
	return r.toDomain(&po), nil
}

func (r *roomRepo) Update(ctx context.Context, room *biz.Room) (*biz.Room, error) {
	po := &Room{
		ID:       room.ID,
		Title:    room.Title,
		Cover:    room.Cover,
		Category: room.Category,
	}
	if len(room.Tags) > 0 {
		tagsJSON, _ := json.Marshal(room.Tags)
		po.Tags = string(tagsJSON)
	}
	if err := r.data.db.WithContext(ctx).Model(po).Updates(po).Error; err != nil {
		return nil, err
	}
	return r.GetByID(ctx, room.ID)
}

func (r *roomRepo) Delete(ctx context.Context, id int64) error {
	return r.data.db.WithContext(ctx).Delete(&Room{}, id).Error
}

func (r *roomRepo) List(ctx context.Context, category string, status int32, offset, limit int) ([]*biz.Room, int64, error) {
	var total int64
	query := r.data.db.WithContext(ctx).Model(&Room{})

	if category != "" {
		query = query.Where("category = ?", category)
	}
	if status >= 0 {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var pos []Room
	if err := query.Order("online_count DESC").Offset(offset).Limit(limit).Find(&pos).Error; err != nil {
		return nil, 0, err
	}

	rooms := make([]*biz.Room, len(pos))
	for i, po := range pos {
		rooms[i] = r.toDomain(&po)
	}

	return rooms, total, nil
}

func (r *roomRepo) StartLive(ctx context.Context, roomID int64) error {
	now := time.Now()
	return r.data.db.WithContext(ctx).Model(&Room{}).Where("id = ?", roomID).Updates(map[string]interface{}{
		"status":     1,
		"started_at": now,
	}).Error
}

func (r *roomRepo) StopLive(ctx context.Context, roomID int64) error {
	return r.data.db.WithContext(ctx).Model(&Room{}).Where("id = ?", roomID).Updates(map[string]interface{}{
		"status":     2,
		"started_at": nil,
	}).Error
}

func (r *roomRepo) AddViewer(ctx context.Context, roomID, userID int64) error {
	key := fmt.Sprintf("room:online:%d:members", roomID)
	return r.data.rdb.SAdd(ctx, key, userID).Err()
}

func (r *roomRepo) RemoveViewer(ctx context.Context, roomID, userID int64) error {
	key := fmt.Sprintf("room:online:%d", roomID)
	return r.data.rdb.SRem(ctx, key, userID).Err()
}

func (r *roomRepo) GetOnlineCount(ctx context.Context, roomID int64) (int64, error) {
	return r.getOnlineCount(ctx, roomID)
}

func (r *roomRepo) GetViewers(ctx context.Context, roomID int64) ([]int64, error) {
	key := fmt.Sprintf("room:online:%d", roomID)
	members, err := r.data.rdb.SMembers(ctx, key).Result()
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(members))
	for _, m := range members {
		var id int64
		fmt.Sscanf(m, "%d", &id)
		ids = append(ids, id)
	}
	return ids, nil
}

func (r *roomRepo) getOnlineCount(ctx context.Context, roomID int64) (int64, error) {
	key := fmt.Sprintf("room:online:%d", roomID)
	return r.data.rdb.SCard(ctx, key).Result()
}

func (r *roomRepo) toDomain(po *Room) *biz.Room {
	var tags []string
	if po.Tags != "" {
		json.Unmarshal([]byte(po.Tags), &tags)
	}

	return &biz.Room{
		ID:           po.ID,
		OwnerID:      po.OwnerID,
		Title:        po.Title,
		Cover:        po.Cover,
		Category:     po.Category,
		Tags:         tags,
		Status:       po.Status,
		OnlineCount:  po.OnlineCount,
		TotalViewers: po.TotalViewers,
		StartedAt:    po.StartedAt,
		CreatedAt:    po.CreatedAt,
		UpdatedAt:    po.UpdatedAt,
	}
}
