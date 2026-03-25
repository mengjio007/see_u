package biz

import (
	"context"
	"time"
)

// User 用户领域模型
type User struct {
	ID           int64
	Phone        string
	PasswordHash string
	Nickname     string
	Avatar       string
	Bio          string
	Status       int32
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// TokenPair Token对
type TokenPair struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64
	User         *User
}

// UserRepo 用户仓储接口
type UserRepo interface {
	// 用户CRUD
	Create(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id int64) (*User, error)
	GetByPhone(ctx context.Context, phone string) (*User, error)
	Update(ctx context.Context, user *User) error
	GetByIDs(ctx context.Context, ids []int64) ([]*User, error)

	// Token操作
	SaveAccessToken(ctx context.Context, token string, userID int64, exp time.Duration) error
	GetAccessToken(ctx context.Context, token string) (int64, error)
	SaveRefreshToken(ctx context.Context, token string, userID int64, exp time.Duration) error
	GetRefreshToken(ctx context.Context, token string) (int64, error)

	// 黑名单
	AddTokenBlacklist(ctx context.Context, token string, exp time.Duration) error
	IsTokenBlacklisted(ctx context.Context, token string) (bool, error)
}

// RelationRepo 关系仓储接口
type RelationRepo interface {
	CreateFollow(ctx context.Context, userID, followID int64) error
	DeleteFollow(ctx context.Context, userID, followID int64) error
	GetFollowIDs(ctx context.Context, userID int64, offset, limit int) ([]int64, int64, error)
	GetFanIDs(ctx context.Context, userID int64, offset, limit int) ([]int64, int64, error)
	GetFollowCount(ctx context.Context, userID int64) (int64, error)
	GetFanCount(ctx context.Context, userID int64) (int64, error)
}
