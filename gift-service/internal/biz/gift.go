package biz

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

var (
	ErrGiftNotFound = errors.New("gift not found")
	ErrGiftDisabled = errors.New("gift disabled")
	ErrInvalidCount = errors.New("invalid count")
)

// Gift 礼物领域模型
type Gift struct {
	GiftId    int64
	Name      string
	Icon      string
	Animation string
	Price     int64
	Type      int32
	Sort      int32
	Enabled   bool
}

// GiftRecord 送礼记录
type GiftRecord struct {
	ID         int64
	OrderId    string
	UserId     int64
	RoomId     int64
	ToUserId   int64
	GiftId     int64
	GiftName   string
	Count      int32
	TotalPrice int64
	CreatedAt  time.Time
}

// WalletClient 钱包服务客户端接口
type WalletClient interface {
	Deduct(ctx context.Context, requestID string, userID, amount int64, bizType, bizID, description string) (bool, int64, string, error)
	Recharge(ctx context.Context, requestID string, userID, amount int64, bizType, bizID, description string) (bool, int64, error)
}

// GiftRepo 礼物仓储接口
type GiftRepo interface {
	ListGifts(ctx context.Context) ([]*Gift, error)
	GetGift(ctx context.Context, giftID int64) (*Gift, error)
	CreateRecord(ctx context.Context, record *GiftRecord) error
	GetSendHistory(ctx context.Context, userID int64, offset, limit int) ([]*GiftRecord, int64, error)
	GetReceiveHistory(ctx context.Context, userID int64, offset, limit int) ([]*GiftRecord, int64, error)
	GetTodayIncome(ctx context.Context, userID int64) (int64, error)
}

// GiftUseCase 礼物业务逻辑
type GiftUseCase struct {
	repo   GiftRepo
	wallet WalletClient
	mq     MessageQueue
	logger *log.Helper
}

type MessageQueue interface {
	Publish(ctx context.Context, topic string, data interface{}) error
}

func NewGiftUseCase(repo GiftRepo, wallet WalletClient, mq MessageQueue, logger log.Logger) *GiftUseCase {
	return &GiftUseCase{
		repo:   repo,
		wallet: wallet,
		mq:     mq,
		logger: log.NewHelper(logger),
	}
}

// ListGifts 礼物列表
func (uc *GiftUseCase) ListGifts(ctx context.Context) ([]*Gift, error) {
	return uc.repo.ListGifts(ctx)
}

// GetGift 获取礼物
func (uc *GiftUseCase) GetGift(ctx context.Context, giftID int64) (*Gift, error) {
	return uc.repo.GetGift(ctx, giftID)
}

// SendGift 送礼
func (uc *GiftUseCase) SendGift(ctx context.Context, requestID string, userID, roomID, toUserID, giftID int64, count int32) (bool, string, int64, int64, *GiftRecord, error) {
	if count <= 0 {
		return false, "", 0, 0, nil, ErrInvalidCount
	}

	// 获取礼物信息
	gift, err := uc.repo.GetGift(ctx, giftID)
	if err != nil {
		return false, "", 0, 0, nil, ErrGiftNotFound
	}
	if !gift.Enabled {
		return false, "", 0, 0, nil, ErrGiftDisabled
	}

	// 计算总价
	totalPrice := gift.Price * int64(count)

	// 生成订单ID
	orderID := fmt.Sprintf("G%d%d%d", userID, time.Now().UnixNano(), giftID)

	// 调用钱包扣款
	success, balance, _, err := uc.wallet.Deduct(ctx, requestID, userID, totalPrice, "gift", orderID, fmt.Sprintf("送礼:%s x%d", gift.Name, count))
	if err != nil || !success {
		return false, orderID, totalPrice, balance, nil, err
	}

	// 创建送礼记录
	record := &GiftRecord{
		OrderId:    orderID,
		UserId:     userID,
		RoomId:     roomID,
		ToUserId:   toUserID,
		GiftId:     giftID,
		GiftName:   gift.Name,
		Count:      count,
		TotalPrice: totalPrice,
		CreatedAt:  time.Now(),
	}
	uc.repo.CreateRecord(ctx, record)

	// 发送MQ事件（广播送礼消息）
	uc.mq.Publish(ctx, "gift-event", map[string]interface{}{
		"order_id":    orderID,
		"user_id":     userID,
		"room_id":     roomID,
		"to_user_id":  toUserID,
		"gift_id":     giftID,
		"gift_name":   gift.Name,
		"count":       count,
		"total_price": totalPrice,
	})

	// 主播收益入账
	uc.wallet.Recharge(ctx, fmt.Sprintf("income_%s", orderID), toUserID, totalPrice, "gift_income", orderID, fmt.Sprintf("收到礼物:%s x%d", gift.Name, count))

	return true, orderID, totalPrice, balance, record, nil
}

// GetSendHistory 送礼记录
func (uc *GiftUseCase) GetSendHistory(ctx context.Context, userID int64, page, pageSize int) ([]*GiftRecord, int64, error) {
	offset := (page - 1) * pageSize
	return uc.repo.GetSendHistory(ctx, userID, offset, pageSize)
}

// GetReceiveHistory 收礼记录
func (uc *GiftUseCase) GetReceiveHistory(ctx context.Context, userID int64, page, pageSize int) ([]*GiftRecord, int64, error) {
	offset := (page - 1) * pageSize
	return uc.repo.GetReceiveHistory(ctx, userID, offset, pageSize)
}

// GetTodayIncome 今日收入
func (uc *GiftUseCase) GetTodayIncome(ctx context.Context, userID int64) (int64, error) {
	return uc.repo.GetTodayIncome(ctx, userID)
}
