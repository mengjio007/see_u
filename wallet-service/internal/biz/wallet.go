package biz

import (
	"context"
	"errors"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

var (
	ErrAccountNotFound   = errors.New("account not found")
	ErrInsufficientBalance = errors.New("insufficient balance")
	ErrDuplicateRequest  = errors.New("duplicate request")
	ErrInvalidAmount     = errors.New("invalid amount")
)

// Account 账户领域模型
type Account struct {
	ID           int64
	UserID       int64
	Balance      int64  // 可用余额(分)
	Frozen       int64  // 冻结金额(分)
	TotalIncome  int64
	TotalExpense int64
	Version      int64  // 乐观锁版本
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Ledger 流水记录
type Ledger struct {
	ID            int64
	RequestID     string
	UserID        int64
	Type          int32  // 1扣款 2充值 3转入 4转出
	Amount        int64
	BalanceBefore int64
	BalanceAfter  int64
	BizType       string
	BizID         string
	Description   string
	CreatedAt     time.Time
}

// WalletRepo 钱包仓储接口
type WalletRepo interface {
	// 账户
	CreateAccount(ctx context.Context, account *Account) error
	GetAccount(ctx context.Context, userID int64) (*Account, error)
	GetAccounts(ctx context.Context, userIDs []int64) ([]*Account, error)
	UpdateAccount(ctx context.Context, account *Account) error

	// 流水
	CreateLedger(ctx context.Context, ledger *Ledger) error
	GetLedgerByRequestID(ctx context.Context, requestID string) (*Ledger, error)
	GetLedgers(ctx context.Context, userID int64, startTime, endTime time.Time, offset, limit int) ([]*Ledger, int64, error)
}

// WalletUseCase 钱包业务逻辑
type WalletUseCase struct {
	repo   WalletRepo
	logger *log.Helper
}

func NewWalletUseCase(repo WalletRepo, logger log.Logger) *WalletUseCase {
	return &WalletUseCase{
		repo:   repo,
		logger: log.NewHelper(logger),
	}
}

// CreateAccount 创建账户
func (uc *WalletUseCase) CreateAccount(ctx context.Context, userID int64) (*Account, error) {
	account := &Account{
		UserID:  userID,
		Balance: 0,
	}
	if err := uc.repo.CreateAccount(ctx, account); err != nil {
		return nil, err
	}
	return account, nil
}

// GetAccount 获取账户
func (uc *WalletUseCase) GetAccount(ctx context.Context, userID int64) (*Account, error) {
	return uc.repo.GetAccount(ctx, userID)
}

// GetAccounts 批量获取账户
func (uc *WalletUseCase) GetAccounts(ctx context.Context, userIDs []int64) ([]*Account, error) {
	return uc.repo.GetAccounts(ctx, userIDs)
}

// Deduct 扣款
func (uc *WalletUseCase) Deduct(ctx context.Context, requestID string, userID, amount int64, bizType, bizID, description string) (bool, int64, string, error) {
	if amount <= 0 {
		return false, 0, "", ErrInvalidAmount
	}

	// 幂等检查
	existing, err := uc.repo.GetLedgerByRequestID(ctx, requestID)
	if err == nil && existing != nil {
		// 已处理过，返回成功
		account, _ := uc.repo.GetAccount(ctx, userID)
		return true, account.Balance, "already processed", nil
	}

	// 获取账户
	account, err := uc.repo.GetAccount(ctx, userID)
	if err != nil {
		return false, 0, "", ErrAccountNotFound
	}

	// 检查余额
	if account.Balance < amount {
		return false, account.Balance, "insufficient balance", ErrInsufficientBalance
	}

	// 扣款
	balanceBefore := account.Balance
	account.Balance -= amount
	account.TotalExpense += amount

	// 写流水
	ledger := &Ledger{
		RequestID:     requestID,
		UserID:        userID,
		Type:          1, // 扣款
		Amount:        amount,
		BalanceBefore: balanceBefore,
		BalanceAfter:  account.Balance,
		BizType:       bizType,
		BizID:         bizID,
		Description:   description,
	}

	if err := uc.repo.UpdateAccount(ctx, account); err != nil {
		return false, balanceBefore, "update failed", err
	}
	if err := uc.repo.CreateLedger(ctx, ledger); err != nil {
		uc.logger.WithContext(ctx).Errorf("create ledger error: %v", err)
	}

	return true, account.Balance, "success", nil
}

// Recharge 充值
func (uc *WalletUseCase) Recharge(ctx context.Context, requestID string, userID, amount int64, bizType, bizID, description string) (bool, int64, error) {
	if amount <= 0 {
		return false, 0, ErrInvalidAmount
	}

	// 幂等检查
	existing, err := uc.repo.GetLedgerByRequestID(ctx, requestID)
	if err == nil && existing != nil {
		account, _ := uc.repo.GetAccount(ctx, userID)
		return true, account.Balance, nil
	}

	account, err := uc.repo.GetAccount(ctx, userID)
	if err != nil {
		return false, 0, ErrAccountNotFound
	}

	balanceBefore := account.Balance
	account.Balance += amount
	account.TotalIncome += amount

	ledger := &Ledger{
		RequestID:     requestID,
		UserID:        userID,
		Type:          2, // 充值
		Amount:        amount,
		BalanceBefore: balanceBefore,
		BalanceAfter:  account.Balance,
		BizType:       bizType,
		BizID:         bizID,
		Description:   description,
	}

	if err := uc.repo.UpdateAccount(ctx, account); err != nil {
		return false, balanceBefore, err
	}
	uc.repo.CreateLedger(ctx, ledger)

	return true, account.Balance, nil
}

// Transfer 转账
func (uc *WalletUseCase) Transfer(ctx context.Context, requestID string, fromUserID, toUserID, amount int64, bizType, bizID, description string) (bool, int64, int64, error) {
	if amount <= 0 {
		return false, 0, 0, ErrInvalidAmount
	}

	// 幂等检查
	existing, err := uc.repo.GetLedgerByRequestID(ctx, requestID)
	if err == nil && existing != nil {
		fromAcc, _ := uc.repo.GetAccount(ctx, fromUserID)
		toAcc, _ := uc.repo.GetAccount(ctx, toUserID)
		return true, fromAcc.Balance, toAcc.Balance, nil
	}

	// 扣款方
	fromAccount, err := uc.repo.GetAccount(ctx, fromUserID)
	if err != nil {
		return false, 0, 0, ErrAccountNotFound
	}
	if fromAccount.Balance < amount {
		return false, fromAccount.Balance, 0, ErrInsufficientBalance
	}

	// 收款方
	toAccount, err := uc.repo.GetAccount(ctx, toUserID)
	if err != nil {
		return false, 0, 0, ErrAccountNotFound
	}

	// 执行转账
	fromAccount.Balance -= amount
	toAccount.Balance += amount

	uc.repo.UpdateAccount(ctx, fromAccount)
	uc.repo.UpdateAccount(ctx, toAccount)

	return true, fromAccount.Balance, toAccount.Balance, nil
}

// Freeze 冻结
func (uc *WalletUseCase) Freeze(ctx context.Context, requestID string, userID, amount int64, bizType, bizID string) (bool, int64, int64, error) {
	account, err := uc.repo.GetAccount(ctx, userID)
	if err != nil {
		return false, 0, 0, ErrAccountNotFound
	}

	if account.Balance < amount {
		return false, account.Balance, account.Frozen, ErrInsufficientBalance
	}

	account.Balance -= amount
	account.Frozen += amount

	uc.repo.UpdateAccount(ctx, account)

	return true, account.Balance, account.Frozen, nil
}

// Unfreeze 解冻
func (uc *WalletUseCase) Unfreeze(ctx context.Context, requestID string, userID, amount int64, deduct bool, bizType, bizID string) (bool, int64, int64, error) {
	account, err := uc.repo.GetAccount(ctx, userID)
	if err != nil {
		return false, 0, 0, ErrAccountNotFound
	}

	if account.Frozen < amount {
		return false, account.Balance, account.Frozen, ErrInvalidAmount
	}

	account.Frozen -= amount
	if !deduct {
		account.Balance += amount
	}

	uc.repo.UpdateAccount(ctx, account)

	return true, account.Balance, account.Frozen, nil
}

// GetLedger 获取流水
func (uc *WalletUseCase) GetLedger(ctx context.Context, userID int64, startTime, endTime time.Time, page, pageSize int) ([]*Ledger, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize
	return uc.repo.GetLedgers(ctx, userID, startTime, endTime, offset, pageSize)
}
