package data

import (
	"context"
	"strconv"
	"time"

	"github.com/see_u/user-service/internal/biz"
)

// User GORM模型
type User struct {
	ID           int64     `gorm:"primaryKey"`
	Phone        string    `gorm:"uniqueIndex;size:20"`
	PasswordHash string    `gorm:"size:128"`
	Nickname     string    `gorm:"size:32"`
	Avatar       string    `gorm:"size:256"`
	Bio          string    `gorm:"size:200"`
	Status       int32     `gorm:"default:1"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (User) TableName() string {
	return "user"
}

type userRepo struct {
	data *Data
}

func (r *userRepo) Create(ctx context.Context, u *biz.User) error {
	po := &User{
		Phone:        u.Phone,
		PasswordHash: u.PasswordHash,
		Nickname:     u.Nickname,
		Avatar:       u.Avatar,
		Bio:          u.Bio,
		Status:       u.Status,
	}
	if err := r.data.db.WithContext(ctx).Create(po).Error; err != nil {
		return err
	}
	u.ID = po.ID
	u.CreatedAt = po.CreatedAt
	u.UpdatedAt = po.UpdatedAt
	return nil
}

func (r *userRepo) GetByID(ctx context.Context, id int64) (*biz.User, error) {
	var po User
	if err := r.data.db.WithContext(ctx).First(&po, id).Error; err != nil {
		return nil, err
	}
	return r.toDomain(&po), nil
}

func (r *userRepo) GetByPhone(ctx context.Context, phone string) (*biz.User, error) {
	var po User
	if err := r.data.db.WithContext(ctx).Where("phone = ?", phone).First(&po).Error; err != nil {
		return nil, err
	}
	return r.toDomain(&po), nil
}

func (r *userRepo) Update(ctx context.Context, u *biz.User) error {
	po := &User{
		ID:       u.ID,
		Nickname: u.Nickname,
		Avatar:   u.Avatar,
		Bio:      u.Bio,
	}
	return r.data.db.WithContext(ctx).Model(po).Updates(po).Error
}

func (r *userRepo) GetByIDs(ctx context.Context, ids []int64) ([]*biz.User, error) {
	var pos []User
	if err := r.data.db.WithContext(ctx).Where("id IN ?", ids).Find(&pos).Error; err != nil {
		return nil, err
	}
	users := make([]*biz.User, len(pos))
	for i, po := range pos {
		users[i] = r.toDomain(&po)
	}
	return users, nil
}

func (r *userRepo) SaveAccessToken(ctx context.Context, token string, userID int64, exp time.Duration) error {
	key := "token:access:" + token
	return r.data.rdb.Set(ctx, key, strconv.FormatInt(userID, 10), exp).Err()
}

func (r *userRepo) GetAccessToken(ctx context.Context, token string) (int64, error) {
	key := "token:access:" + token
	val, err := r.data.rdb.Get(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(val, 10, 64)
}

func (r *userRepo) SaveRefreshToken(ctx context.Context, token string, userID int64, exp time.Duration) error {
	key := "token:refresh:" + token
	return r.data.rdb.Set(ctx, key, strconv.FormatInt(userID, 10), exp).Err()
}

func (r *userRepo) GetRefreshToken(ctx context.Context, token string) (int64, error) {
	key := "token:refresh:" + token
	val, err := r.data.rdb.Get(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(val, 10, 64)
}

func (r *userRepo) AddTokenBlacklist(ctx context.Context, token string, exp time.Duration) error {
	key := "token:blacklist:" + token
	return r.data.rdb.Set(ctx, key, "1", exp).Err()
}

func (r *userRepo) IsTokenBlacklisted(ctx context.Context, token string) (bool, error) {
	key := "token:blacklist:" + token
	val, err := r.data.rdb.Get(ctx, key).Result()
	if err != nil {
		return false, nil // key不存在返回false
	}
	return val == "1", nil
}

func (r *userRepo) toDomain(po *User) *biz.User {
	return &biz.User{
		ID:           po.ID,
		Phone:        po.Phone,
		PasswordHash: po.PasswordHash,
		Nickname:     po.Nickname,
		Avatar:       po.Avatar,
		Bio:          po.Bio,
		Status:       po.Status,
		CreatedAt:    po.CreatedAt,
		UpdatedAt:    po.UpdatedAt,
	}
}
