package data

import (
	"context"
	"time"

	"github.com/see_u/gift-service/internal/biz"
)

type Gift struct {
	GiftId    int64     `gorm:"primaryKey"`
	Name      string    `gorm:"size:64"`
	Icon      string    `gorm:"size:256"`
	Animation string    `gorm:"size:256"`
	Price     int64
	Type      int32
	Sort      int32
	Enabled   bool      `gorm:"default:true"`
	CreatedAt time.Time
}

func (Gift) TableName() string { return "gift" }

type GiftRecord struct {
	ID         int64     `gorm:"primaryKey"`
	OrderId    string    `gorm:"uniqueIndex;size:64"`
	UserId     int64     `gorm:"index:idx_user"`
	RoomId     int64     `gorm:"index:idx_room"`
	ToUserId   int64     `gorm:"index:idx_to_user"`
	GiftId     int64
	GiftName   string    `gorm:"size:64"`
	Count      int32
	TotalPrice int64
	CreatedAt  time.Time
}

func (GiftRecord) TableName() string { return "gift_record" }

type giftRepo struct {
	data *Data
}

func (r *giftRepo) ListGifts(ctx context.Context) ([]*biz.Gift, error) {
	var pos []Gift
	if err := r.data.db.WithContext(ctx).Where("enabled = ?", true).Order("sort ASC").Find(&pos).Error; err != nil {
		return nil, err
	}
	gifts := make([]*biz.Gift, len(pos))
	for i, po := range pos {
		gifts[i] = r.toDomainGift(&po)
	}
	return gifts, nil
}

func (r *giftRepo) GetGift(ctx context.Context, giftID int64) (*biz.Gift, error) {
	var po Gift
	if err := r.data.db.WithContext(ctx).First(&po, giftID).Error; err != nil {
		return nil, err
	}
	return r.toDomainGift(&po), nil
}

func (r *giftRepo) CreateRecord(ctx context.Context, record *biz.GiftRecord) error {
	po := &GiftRecord{
		OrderId:    record.OrderId,
		UserId:     record.UserId,
		RoomId:     record.RoomId,
		ToUserId:   record.ToUserId,
		GiftId:     record.GiftId,
		GiftName:   record.GiftName,
		Count:      record.Count,
		TotalPrice: record.TotalPrice,
	}
	if err := r.data.db.WithContext(ctx).Create(po).Error; err != nil {
		return err
	}
	record.ID = po.ID
	return nil
}

func (r *giftRepo) GetSendHistory(ctx context.Context, userID int64, offset, limit int) ([]*biz.GiftRecord, int64, error) {
	var total int64
	r.data.db.WithContext(ctx).Model(&GiftRecord{}).Where("user_id = ?", userID).Count(&total)

	var pos []GiftRecord
	if err := r.data.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC").Offset(offset).Limit(limit).Find(&pos).Error; err != nil {
		return nil, 0, err
	}

	records := make([]*biz.GiftRecord, len(pos))
	for i, po := range pos {
		records[i] = r.toDomainRecord(&po)
	}
	return records, total, nil
}

func (r *giftRepo) GetReceiveHistory(ctx context.Context, userID int64, offset, limit int) ([]*biz.GiftRecord, int64, error) {
	var total int64
	r.data.db.WithContext(ctx).Model(&GiftRecord{}).Where("to_user_id = ?", userID).Count(&total)

	var pos []GiftRecord
	if err := r.data.db.WithContext(ctx).Where("to_user_id = ?", userID).Order("created_at DESC").Offset(offset).Limit(limit).Find(&pos).Error; err != nil {
		return nil, 0, err
	}

	records := make([]*biz.GiftRecord, len(pos))
	for i, po := range pos {
		records[i] = r.toDomainRecord(&po)
	}
	return records, total, nil
}

func (r *giftRepo) GetTodayIncome(ctx context.Context, userID int64) (int64, error) {
	var total int64
	today := time.Now().Truncate(24 * time.Hour)
	r.data.db.WithContext(ctx).Model(&GiftRecord{}).
		Where("to_user_id = ? AND created_at >= ?", userID, today).
		Select("COALESCE(SUM(total_price), 0)").Scan(&total)
	return total, nil
}

func (r *giftRepo) toDomainGift(po *Gift) *biz.Gift {
	return &biz.Gift{
		GiftId:    po.GiftId,
		Name:      po.Name,
		Icon:      po.Icon,
		Animation: po.Animation,
		Price:     po.Price,
		Type:      po.Type,
		Sort:      po.Sort,
		Enabled:   po.Enabled,
	}
}

func (r *giftRepo) toDomainRecord(po *GiftRecord) *biz.GiftRecord {
	return &biz.GiftRecord{
		ID:         po.ID,
		OrderId:    po.OrderId,
		UserId:     po.UserId,
		RoomId:     po.RoomId,
		ToUserId:   po.ToUserId,
		GiftId:     po.GiftId,
		GiftName:   po.GiftName,
		Count:      po.Count,
		TotalPrice: po.TotalPrice,
		CreatedAt:  po.CreatedAt,
	}
}
