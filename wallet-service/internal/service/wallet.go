package service

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"

	pb "github.com/see_u/wallet-service/api/wallet/v1"
	"github.com/see_u/wallet-service/internal/biz"
)

type WalletService struct {
	pb.UnimplementedWalletServer

	wallet *biz.WalletUseCase
	logger *log.Helper
}

func NewWalletService(wallet *biz.WalletUseCase, logger log.Logger) *WalletService {
	return &WalletService{
		wallet: wallet,
		logger: log.NewHelper(logger),
	}
}

func (s *WalletService) CreateAccount(ctx context.Context, req *pb.CreateAccountRequest) (*pb.AccountInfo, error) {
	account, err := s.wallet.CreateAccount(ctx, req.UserId)
	if err != nil {
		return nil, err
	}
	return s.toAccountInfo(account), nil
}

func (s *WalletService) GetAccount(ctx context.Context, req *pb.GetAccountRequest) (*pb.AccountInfo, error) {
	account, err := s.wallet.GetAccount(ctx, req.UserId)
	if err != nil {
		return nil, err
	}
	return s.toAccountInfo(account), nil
}

func (s *WalletService) GetAccounts(ctx context.Context, req *pb.GetAccountsRequest) (*pb.GetAccountsReply, error) {
	accounts, err := s.wallet.GetAccounts(ctx, req.UserIds)
	if err != nil {
		return nil, err
	}
	infos := make([]*pb.AccountInfo, len(accounts))
	for i, acc := range accounts {
		infos[i] = s.toAccountInfo(acc)
	}
	return &pb.GetAccountsReply{Accounts: infos}, nil
}

func (s *WalletService) Deduct(ctx context.Context, req *pb.DeductRequest) (*pb.DeductReply, error) {
	success, balance, message, err := s.wallet.Deduct(ctx, req.RequestId, req.UserId, req.Amount, req.BizType, req.BizId, req.Description)
	if err != nil {
		return &pb.DeductReply{
			Success: false,
			Balance: balance,
			Message: err.Error(),
		}, nil
	}
	return &pb.DeductReply{
		Success: success,
		Balance: balance,
		Message: message,
	}, nil
}

func (s *WalletService) Recharge(ctx context.Context, req *pb.RechargeRequest) (*pb.RechargeReply, error) {
	success, balance, err := s.wallet.Recharge(ctx, req.RequestId, req.UserId, req.Amount, req.BizType, req.BizId, req.Description)
	if err != nil {
		return nil, err
	}
	return &pb.RechargeReply{
		Success: success,
		Balance: balance,
	}, nil
}

func (s *WalletService) Transfer(ctx context.Context, req *pb.TransferRequest) (*pb.TransferReply, error) {
	success, fromBalance, toBalance, err := s.wallet.Transfer(ctx, req.RequestId, req.FromUserId, req.ToUserId, req.Amount, req.BizType, req.BizId, req.Description)
	if err != nil {
		return nil, err
	}
	return &pb.TransferReply{
		Success:     success,
		FromBalance: fromBalance,
		ToBalance:   toBalance,
	}, nil
}

func (s *WalletService) Freeze(ctx context.Context, req *pb.FreezeRequest) (*pb.FreezeReply, error) {
	success, balance, frozen, err := s.wallet.Freeze(ctx, req.RequestId, req.UserId, req.Amount, req.BizType, req.BizId)
	if err != nil {
		return nil, err
	}
	return &pb.FreezeReply{
		Success: success,
		Balance: balance,
		Frozen:  frozen,
	}, nil
}

func (s *WalletService) Unfreeze(ctx context.Context, req *pb.UnfreezeRequest) (*pb.UnfreezeReply, error) {
	success, balance, frozen, err := s.wallet.Unfreeze(ctx, req.RequestId, req.UserId, req.Amount, req.Deduct, req.BizType, req.BizId)
	if err != nil {
		return nil, err
	}
	return &pb.UnfreezeReply{
		Success: success,
		Balance: balance,
		Frozen:  frozen,
	}, nil
}

func (s *WalletService) GetLedger(ctx context.Context, req *pb.GetLedgerRequest) (*pb.GetLedgerReply, error) {
	startTime := time.Unix(req.StartTime, 0)
	endTime := time.Unix(req.EndTime, 0)

	ledgers, total, err := s.wallet.GetLedger(ctx, req.UserId, startTime, endTime, int(req.Page), int(req.PageSize))
	if err != nil {
		return nil, err
	}

	items := make([]*pb.LedgerItem, len(ledgers))
	for i, l := range ledgers {
		items[i] = &pb.LedgerItem{
			Id:            l.ID,
			RequestId:     l.RequestID,
			UserId:        l.UserID,
			Type:          l.Type,
			Amount:        l.Amount,
			BalanceBefore: l.BalanceBefore,
			BalanceAfter:  l.BalanceAfter,
			BizType:       l.BizType,
			BizId:         l.BizID,
			Description:   l.Description,
			CreatedAt:     l.CreatedAt.Unix(),
		}
	}

	return &pb.GetLedgerReply{
		Items: items,
		Total: total,
	}, nil
}

func (s *WalletService) toAccountInfo(account *biz.Account) *pb.AccountInfo {
	return &pb.AccountInfo{
		AccountId:    account.ID,
		UserId:       account.UserID,
		Balance:      account.Balance,
		Frozen:       account.Frozen,
		TotalIncome:  account.TotalIncome,
		TotalExpense: account.TotalExpense,
		CreatedAt:    account.CreatedAt.Unix(),
		UpdatedAt:    account.UpdatedAt.Unix(),
	}
}
