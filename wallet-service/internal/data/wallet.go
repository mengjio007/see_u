package data

import (
	"context"
	"time"

	"github.com/see_u/wallet-service/internal/biz"
)

type Account struct {
	ID           int64     `gorm:"primaryKey"`
	UserID       int64     `gorm:"uniqueIndex;not null"`
	Balance      int64     `gorm:"default:0"`
	Frozen       int64     `gorm:"default:0"`
	TotalIncome  int64     `gorm:"default:0"`
	TotalExpense int64     `gorm:"default:0"`
	Version      int64     `gorm:"default:0"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (Account) TableName() string {
	return "account"
}

type Ledger struct {
	ID            int64     `gorm:"primaryKey"`
	RequestID     string    `gorm:"uniqueIndex:uk_request;size:64"`
	UserID        int64     `gorm:"index:idx_user_time"`
	Type          int32
	Amount        int64
	BalanceBefore int64
	BalanceAfter  int64
	BizType       string    `gorm:"size:32"`
	BizID         string    `gorm:"size:64"`
	Description   string    `gorm:"size:256"`
	CreatedAt     time.Time `gorm:"index:idx_user_time"`
}

func (Ledger) TableName() string {
	return "ledger"
}

type walletRepo struct {
	data *Data
}

func (r *walletRepo) CreateAccount(ctx context.Context, account *biz.Account) error {
	po := &Account{
		UserID:  account.UserID,
		Balance: account.Balance,
	}
	if err := r.data.db.WithContext(ctx).Create(po).Error; err != nil {
		return err
	}
	account.ID = po.ID
	return nil
}

func (r *walletRepo) GetAccount(ctx context.Context, userID int64) (*biz.Account, error) {
	var po Account
	if err := r.data.db.WithContext(ctx).Where("user_id = ?", userID).First(&po).Error; err != nil {
		return nil, err
	}
	return r.toDomainAccount(&po), nil
}

func (r *walletRepo) GetAccounts(ctx context.Context, userIDs []int64) ([]*biz.Account, error) {
	var pos []Account
	if err := r.data.db.WithContext(ctx).Where("user_id IN ?", userIDs).Find(&pos).Error; err != nil {
		return nil, err
	}
	accounts := make([]*biz.Account, len(pos))
	for i, po := range pos {
		accounts[i] = r.toDomainAccount(&po)
	}
	return accounts, nil
}

func (r *walletRepo) UpdateAccount(ctx context.Context, account *biz.Account) error {
	return r.data.db.WithContext(ctx).Model(&Account{}).Where("id = ?", account.ID).Updates(map[string]interface{}{
		"balance":       account.Balance,
		"frozen":        account.Frozen,
		"total_income":  account.TotalIncome,
		"total_expense": account.TotalExpense,
		"version":       account.Version + 1,
	}).Error
}

func (r *walletRepo) CreateLedger(ctx context.Context, ledger *biz.Ledger) error {
	po := &Ledger{
		RequestID:     ledger.RequestID,
		UserID:        ledger.UserID,
		Type:          ledger.Type,
		Amount:        ledger.Amount,
		BalanceBefore: ledger.BalanceBefore,
		BalanceAfter:  ledger.BalanceAfter,
		BizType:       ledger.BizType,
		BizID:         ledger.BizID,
		Description:   ledger.Description,
	}
	return r.data.db.WithContext(ctx).Create(po).Error
}

func (r *walletRepo) GetLedgerByRequestID(ctx context.Context, requestID string) (*biz.Ledger, error) {
	var po Ledger
	if err := r.data.db.WithContext(ctx).Where("request_id = ?", requestID).First(&po).Error; err != nil {
		return nil, err
	}
	return r.toDomainLedger(&po), nil
}

func (r *walletRepo) GetLedgers(ctx context.Context, userID int64, startTime, endTime time.Time, offset, limit int) ([]*biz.Ledger, int64, error) {
	var total int64
	query := r.data.db.WithContext(ctx).Model(&Ledger{}).Where("user_id = ?", userID)

	if !startTime.IsZero() {
		query = query.Where("created_at >= ?", startTime)
	}
	if !endTime.IsZero() {
		query = query.Where("created_at <= ?", endTime)
	}

	query.Count(&total)

	var pos []Ledger
	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&pos).Error; err != nil {
		return nil, 0, err
	}

	ledgers := make([]*biz.Ledger, len(pos))
	for i, po := range pos {
		ledgers[i] = r.toDomainLedger(&po)
	}

	return ledgers, total, nil
}

func (r *walletRepo) toDomainAccount(po *Account) *biz.Account {
	return &biz.Account{
		ID:           po.ID,
		UserID:       po.UserID,
		Balance:      po.Balance,
		Frozen:       po.Frozen,
		TotalIncome:  po.TotalIncome,
		TotalExpense: po.TotalExpense,
		Version:      po.Version,
		CreatedAt:    po.CreatedAt,
		UpdatedAt:    po.UpdatedAt,
	}
}

func (r *walletRepo) toDomainLedger(po *Ledger) *biz.Ledger {
	return &biz.Ledger{
		ID:            po.ID,
		RequestID:     po.RequestID,
		UserID:        po.UserID,
		Type:          po.Type,
		Amount:        po.Amount,
		BalanceBefore: po.BalanceBefore,
		BalanceAfter:  po.BalanceAfter,
		BizType:       po.BizType,
		BizID:         po.BizID,
		Description:   po.Description,
		CreatedAt:     po.CreatedAt,
	}
}
