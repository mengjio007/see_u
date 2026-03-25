package service

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"

	pb "github.com/see_u/user-service/api/user/v1"
	"github.com/see_u/user-service/internal/biz"
)

// UserService gRPC服务实现
type UserService struct {
	pb.UnimplementedUserServer

	user     *biz.UserUseCase
	relation *biz.RelationUseCase
	logger   *log.Helper
}

// NewUserService 创建服务实例
func NewUserService(user *biz.UserUseCase, relation *biz.RelationUseCase, logger log.Logger) *UserService {
	return &UserService{
		user:     user,
		relation: relation,
		logger:   log.NewHelper(logger),
	}
}

// Register 注册
func (s *UserService) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.TokenReply, error) {
	tokenPair, err := s.user.Register(ctx, req.Phone, req.Password)
	if err != nil {
		return nil, err
	}
	return s.toTokenReply(tokenPair), nil
}

// Login 登录
func (s *UserService) Login(ctx context.Context, req *pb.LoginRequest) (*pb.TokenReply, error) {
	tokenPair, err := s.user.Login(ctx, req.Phone, req.Password)
	if err != nil {
		return nil, err
	}
	return s.toTokenReply(tokenPair), nil
}

// RefreshToken 刷新Token
func (s *UserService) RefreshToken(ctx context.Context, req *pb.RefreshTokenRequest) (*pb.TokenReply, error) {
	tokenPair, err := s.user.RefreshToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, err
	}
	return s.toTokenReply(tokenPair), nil
}

// Logout 登出
func (s *UserService) Logout(ctx context.Context, req *pb.LogoutRequest) (*pb.LogoutReply, error) {
	if err := s.user.Logout(ctx, req.AccessToken); err != nil {
		return nil, err
	}
	return &pb.LogoutReply{}, nil
}

// VerifyToken 验证Token
func (s *UserService) VerifyToken(ctx context.Context, req *pb.VerifyTokenRequest) (*pb.VerifyTokenReply, error) {
	userID, err := s.user.VerifyToken(ctx, req.AccessToken)
	if err != nil {
		return &pb.VerifyTokenReply{Valid: false}, nil
	}
	return &pb.VerifyTokenReply{
		Valid:  true,
		UserId: userID,
	}, nil
}

// GetProfile 获取用户信息
func (s *UserService) GetProfile(ctx context.Context, req *pb.GetProfileRequest) (*pb.UserProfile, error) {
	user, err := s.user.GetProfile(ctx, req.UserId)
	if err != nil {
		return nil, err
	}
	return s.toUserProfile(user), nil
}

// UpdateProfile 更新用户信息
func (s *UserService) UpdateProfile(ctx context.Context, req *pb.UpdateProfileRequest) (*pb.UserProfile, error) {
	user, err := s.user.UpdateProfile(ctx, req.UserId, req.Nickname, req.Avatar, req.Bio)
	if err != nil {
		return nil, err
	}
	return s.toUserProfile(user), nil
}

// GetUserByIds 批量获取用户
func (s *UserService) GetUserByIds(ctx context.Context, req *pb.GetUserByIdsRequest) (*pb.GetUserByIdsReply, error) {
	users, err := s.user.GetUserByIds(ctx, req.UserIds)
	if err != nil {
		return nil, err
	}

	profiles := make([]*pb.UserProfile, len(users))
	for i, user := range users {
		profiles[i] = s.toUserProfile(user)
	}

	return &pb.GetUserByIdsReply{Users: profiles}, nil
}

// Follow 关注
func (s *UserService) Follow(ctx context.Context, req *pb.FollowRequest) (*pb.FollowReply, error) {
	if err := s.relation.Follow(ctx, req.UserId, req.FollowId); err != nil {
		return nil, err
	}
	return &pb.FollowReply{}, nil
}

// Unfollow 取消关注
func (s *UserService) Unfollow(ctx context.Context, req *pb.UnfollowRequest) (*pb.UnfollowReply, error) {
	if err := s.relation.Unfollow(ctx, req.UserId, req.FollowId); err != nil {
		return nil, err
	}
	return &pb.UnfollowReply{}, nil
}

// GetFollowList 获取关注列表
func (s *UserService) GetFollowList(ctx context.Context, req *pb.GetFollowListRequest) (*pb.GetFollowListReply, error) {
	users, total, err := s.relation.GetFollowList(ctx, req.UserId, int(req.Page), int(req.PageSize))
	if err != nil {
		return nil, err
	}

	profiles := make([]*pb.UserProfile, len(users))
	for i, user := range users {
		profiles[i] = s.toUserProfile(user)
	}

	return &pb.GetFollowListReply{
		Users: profiles,
		Total: total,
	}, nil
}

// GetFansList 获取粉丝列表
func (s *UserService) GetFansList(ctx context.Context, req *pb.GetFansListRequest) (*pb.GetFansListReply, error) {
	users, total, err := s.relation.GetFansList(ctx, req.UserId, int(req.Page), int(req.PageSize))
	if err != nil {
		return nil, err
	}

	profiles := make([]*pb.UserProfile, len(users))
	for i, user := range users {
		profiles[i] = s.toUserProfile(user)
	}

	return &pb.GetFansListReply{
		Users: profiles,
		Total: total,
	}, nil
}

// toTokenReply 转换Token响应
func (s *UserService) toTokenReply(pair *biz.TokenPair) *pb.TokenReply {
	return &pb.TokenReply{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		ExpiresIn:    pair.ExpiresIn,
		User:         s.toUserProfile(pair.User),
	}
}

// toUserProfile 转换用户信息
func (s *UserService) toUserProfile(user *biz.User) *pb.UserProfile {
	return &pb.UserProfile{
		UserId:   user.ID,
		Nickname: user.Nickname,
		Avatar:   user.Avatar,
		Bio:      user.Bio,
		CreatedAt: user.CreatedAt.Unix(),
	}
}
