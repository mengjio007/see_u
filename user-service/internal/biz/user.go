package biz

import (
	"context"
	"errors"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserNotFound      = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrInvalidPassword   = errors.New("invalid password")
	ErrTokenInvalid      = errors.New("token invalid")
	ErrTokenExpired      = errors.New("token expired")
	ErrTokenBlacklisted  = errors.New("token blacklisted")
)

// JWTConfig JWT配置
type JWTConfig struct {
	Secret        string
	AccessExpire  time.Duration
	RefreshExpire time.Duration
}

// UserUseCase 用户业务逻辑
type UserUseCase struct {
	repo     UserRepo
	jwtCfg   *JWTConfig
	logger   *log.Helper
}

// NewUserUseCase 创建用户业务实例
func NewUserUseCase(repo UserRepo, jwtCfg *JWTConfig, logger log.Logger) *UserUseCase {
	return &UserUseCase{
		repo:   repo,
		jwtCfg: jwtCfg,
		logger: log.NewHelper(logger),
	}
}

// Register 注册
func (uc *UserUseCase) Register(ctx context.Context, phone, password string) (*TokenPair, error) {
	// 检查手机号是否已注册
	_, err := uc.repo.GetByPhone(ctx, phone)
	if err == nil {
		return nil, ErrUserAlreadyExists
	}

	// 加密密码
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// 创建用户
	user := &User{
		Phone:        phone,
		PasswordHash: string(hash),
		Nickname:     "用户" + phone[len(phone)-4:],
		Status:       1,
	}
	if err := uc.repo.Create(ctx, user); err != nil {
		return nil, err
	}

	// 生成Token
	return uc.generateTokenPair(ctx, user)
}

// Login 登录
func (uc *UserUseCase) Login(ctx context.Context, phone, password string) (*TokenPair, error) {
	// 查用户
	user, err := uc.repo.GetByPhone(ctx, phone)
	if err != nil {
		return nil, ErrUserNotFound
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, ErrInvalidPassword
	}

	// 生成Token
	return uc.generateTokenPair(ctx, user)
}

// RefreshToken 刷新Token
func (uc *UserUseCase) RefreshToken(ctx context.Context, refreshToken string) (*TokenPair, error) {
	// 检查黑名单
	blacklisted, err := uc.repo.IsTokenBlacklisted(ctx, refreshToken)
	if err != nil {
		return nil, err
	}
	if blacklisted {
		return nil, ErrTokenBlacklisted
	}

	// 查Redis
	userID, err := uc.repo.GetRefreshToken(ctx, refreshToken)
	if err != nil {
		return nil, ErrTokenInvalid
	}

	// 查用户
	user, err := uc.repo.GetByID(ctx, userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	// 旧refresh_token加入黑名单
	uc.repo.AddTokenBlacklist(ctx, refreshToken, uc.jwtCfg.RefreshExpire)

	// 生成新Token
	return uc.generateTokenPair(ctx, user)
}

// Logout 登出
func (uc *UserUseCase) Logout(ctx context.Context, accessToken string) error {
	// 解析Token获取过期时间
	token, err := jwt.Parse(accessToken, func(token *jwt.Token) (interface{}, error) {
		return []byte(uc.jwtCfg.Secret), nil
	})
	if err != nil {
		return nil // Token无效直接返回成功
	}

	// 计算剩余过期时间
	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		if exp, ok := claims["exp"].(float64); ok {
			ttl := time.Until(time.Unix(int64(exp), 0))
			if ttl > 0 {
				uc.repo.AddTokenBlacklist(ctx, accessToken, ttl)
			}
		}
	}

	return nil
}

// VerifyToken 验证Token
func (uc *UserUseCase) VerifyToken(ctx context.Context, accessToken string) (int64, error) {
	// 1. 检查黑名单
	blacklisted, err := uc.repo.IsTokenBlacklisted(ctx, accessToken)
	if err != nil {
		return 0, err
	}
	if blacklisted {
		return 0, ErrTokenBlacklisted
	}

	// 2. 查Redis缓存
	userID, err := uc.repo.GetAccessToken(ctx, accessToken)
	if err == nil {
		return userID, nil
	}

	// 3. 解析JWT
	token, err := jwt.Parse(accessToken, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrTokenInvalid
		}
		return []byte(uc.jwtCfg.Secret), nil
	})
	if err != nil || !token.Valid {
		return 0, ErrTokenInvalid
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, ErrTokenInvalid
	}

	// 检查过期时间
	if exp, ok := claims["exp"].(float64); ok {
		if time.Now().Unix() > int64(exp) {
			return 0, ErrTokenExpired
		}
	}

	// 获取用户ID
	userIDFloat, ok := claims["user_id"].(float64)
	if !ok {
		return 0, ErrTokenInvalid
	}
	userID = int64(userIDFloat)

	// 写入Redis缓存
	ttl := time.Until(time.Unix(int64(claims["exp"].(float64)), 0))
	if ttl > 0 {
		uc.repo.SaveAccessToken(ctx, accessToken, userID, ttl)
	}

	return userID, nil
}

// GetProfile 获取用户信息
func (uc *UserUseCase) GetProfile(ctx context.Context, userID int64) (*User, error) {
	return uc.repo.GetByID(ctx, userID)
}

// UpdateProfile 更新用户信息
func (uc *UserUseCase) UpdateProfile(ctx context.Context, userID int64, nickname, avatar, bio string) (*User, error) {
	user, err := uc.repo.GetByID(ctx, userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	if nickname != "" {
		user.Nickname = nickname
	}
	if avatar != "" {
		user.Avatar = avatar
	}
	if bio != "" {
		user.Bio = bio
	}

	if err := uc.repo.Update(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

// GetUserByIds 批量获取用户
func (uc *UserUseCase) GetUserByIds(ctx context.Context, ids []int64) ([]*User, error) {
	return uc.repo.GetByIDs(ctx, ids)
}

// generateTokenPair 生成Token对
func (uc *UserUseCase) generateTokenPair(ctx context.Context, user *User) (*TokenPair, error) {
	now := time.Now()

	// Access Token
	accessClaims := jwt.MapClaims{
		"user_id": user.ID,
		"phone":   user.Phone,
		"exp":     now.Add(uc.jwtCfg.AccessExpire).Unix(),
		"iat":     now.Unix(),
	}
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessTokenStr, err := accessToken.SignedString([]byte(uc.jwtCfg.Secret))
	if err != nil {
		return nil, err
	}

	// Refresh Token (随机字符串)
	refreshTokenStr := generateRandomString(32)

	// 存入Redis
	if err := uc.repo.SaveAccessToken(ctx, accessTokenStr, user.ID, uc.jwtCfg.AccessExpire); err != nil {
		return nil, err
	}
	if err := uc.repo.SaveRefreshToken(ctx, refreshTokenStr, user.ID, uc.jwtCfg.RefreshExpire); err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  accessTokenStr,
		RefreshToken: refreshTokenStr,
		ExpiresIn:    int64(uc.jwtCfg.AccessExpire.Seconds()),
		User:         user,
	}, nil
}

// generateRandomString 生成随机字符串
func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[time.Now().UnixNano()%int64(len(charset))]
		time.Sleep(1 * time.Nanosecond)
	}
	return string(b)
}
