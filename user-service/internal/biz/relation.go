package biz

import (
	"context"
	"errors"

	"github.com/go-kratos/kratos/v2/log"
)

var (
	ErrCannotFollowSelf = errors.New("cannot follow yourself")
	ErrAlreadyFollowing = errors.New("already following")
)

// RelationUseCase 关系业务逻辑
type RelationUseCase struct {
	repo   RelationRepo
	userRepo UserRepo
	logger *log.Helper
}

// NewRelationUseCase 创建关系业务实例
func NewRelationUseCase(repo RelationRepo, userRepo UserRepo, logger log.Logger) *RelationUseCase {
	return &RelationUseCase{
		repo:     repo,
		userRepo: userRepo,
		logger:   log.NewHelper(logger),
	}
}

// Follow 关注
func (uc *RelationUseCase) Follow(ctx context.Context, userID, followID int64) error {
	if userID == followID {
		return ErrCannotFollowSelf
	}

	// 检查用户是否存在
	_, err := uc.userRepo.GetByID(ctx, followID)
	if err != nil {
		return ErrUserNotFound
	}

	return uc.repo.CreateFollow(ctx, userID, followID)
}

// Unfollow 取消关注
func (uc *RelationUseCase) Unfollow(ctx context.Context, userID, followID int64) error {
	return uc.repo.DeleteFollow(ctx, userID, followID)
}

// GetFollowList 获取关注列表
func (uc *RelationUseCase) GetFollowList(ctx context.Context, userID int64, page, pageSize int) ([]*User, int64, error) {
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
	ids, total, err := uc.repo.GetFollowIDs(ctx, userID, offset, pageSize)
	if err != nil {
		return nil, 0, err
	}

	if len(ids) == 0 {
		return nil, total, nil
	}

	users, err := uc.userRepo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// GetFansList 获取粉丝列表
func (uc *RelationUseCase) GetFansList(ctx context.Context, userID int64, page, pageSize int) ([]*User, int64, error) {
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
	ids, total, err := uc.repo.GetFanIDs(ctx, userID, offset, pageSize)
	if err != nil {
		return nil, 0, err
	}

	if len(ids) == 0 {
		return nil, total, nil
	}

	users, err := uc.userRepo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}
