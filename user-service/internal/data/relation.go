package data

import (
	"context"
	"time"
)

// UserRelation GORM模型
type UserRelation struct {
	ID        int64 `gorm:"primaryKey"`
	UserID    int64 `gorm:"uniqueIndex:uk_user_follow"`
	FollowID  int64 `gorm:"uniqueIndex:uk_user_follow"`
	CreatedAt time.Time
}

func (UserRelation) TableName() string {
	return "user_relation"
}

type relationRepo struct {
	data *Data
}

func (r *relationRepo) CreateFollow(ctx context.Context, userID, followID int64) error {
	relation := &UserRelation{
		UserID:   userID,
		FollowID: followID,
	}
	return r.data.db.WithContext(ctx).Create(relation).Error
}

func (r *relationRepo) DeleteFollow(ctx context.Context, userID, followID int64) error {
	return r.data.db.WithContext(ctx).
		Where("user_id = ? AND follow_id = ?", userID, followID).
		Delete(&UserRelation{}).Error
}

func (r *relationRepo) GetFollowIDs(ctx context.Context, userID int64, offset, limit int) ([]int64, int64, error) {
	var total int64
	if err := r.data.db.WithContext(ctx).Model(&UserRelation{}).
		Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var relations []UserRelation
	if err := r.data.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset(offset).Limit(limit).
		Find(&relations).Error; err != nil {
		return nil, 0, err
	}

	ids := make([]int64, len(relations))
	for i, rel := range relations {
		ids[i] = rel.FollowID
	}
	return ids, total, nil
}

func (r *relationRepo) GetFanIDs(ctx context.Context, userID int64, offset, limit int) ([]int64, int64, error) {
	var total int64
	if err := r.data.db.WithContext(ctx).Model(&UserRelation{}).
		Where("follow_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var relations []UserRelation
	if err := r.data.db.WithContext(ctx).
		Where("follow_id = ?", userID).
		Order("created_at DESC").
		Offset(offset).Limit(limit).
		Find(&relations).Error; err != nil {
		return nil, 0, err
	}

	ids := make([]int64, len(relations))
	for i, rel := range relations {
		ids[i] = rel.UserID
	}
	return ids, total, nil
}

func (r *relationRepo) GetFollowCount(ctx context.Context, userID int64) (int64, error) {
	var count int64
	err := r.data.db.WithContext(ctx).Model(&UserRelation{}).
		Where("user_id = ?", userID).Count(&count).Error
	return count, err
}

func (r *relationRepo) GetFanCount(ctx context.Context, userID int64) (int64, error) {
	var count int64
	err := r.data.db.WithContext(ctx).Model(&UserRelation{}).
		Where("follow_id = ?", userID).Count(&count).Error
	return count, err
}
