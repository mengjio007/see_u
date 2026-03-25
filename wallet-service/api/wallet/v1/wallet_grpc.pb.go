package v1

import (
	"context"
	"google.golang.org/grpc"
)

type WalletServer interface {
	CreateAccount(context.Context, *CreateAccountRequest) (*AccountInfo, error)
	GetAccount(context.Context, *GetAccountRequest) (*AccountInfo, error)
	GetAccounts(context.Context, *GetAccountsRequest) (*GetAccountsReply, error)
	Deduct(context.Context, *DeductRequest) (*DeductReply, error)
	Recharge(context.Context, *RechargeRequest) (*RechargeReply, error)
	Transfer(context.Context, *TransferRequest) (*TransferReply, error)
	Freeze(context.Context, *FreezeRequest) (*FreezeReply, error)
	Unfreeze(context.Context, *UnfreezeRequest) (*UnfreezeReply, error)
	GetLedger(context.Context, *GetLedgerRequest) (*GetLedgerReply, error)
}

type UnimplementedWalletServer struct{}

func (UnimplementedWalletServer) CreateAccount(context.Context, *CreateAccountRequest) (*AccountInfo, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedWalletServer) GetAccount(context.Context, *GetAccountRequest) (*AccountInfo, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedWalletServer) GetAccounts(context.Context, *GetAccountsRequest) (*GetAccountsReply, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedWalletServer) Deduct(context.Context, *DeductRequest) (*DeductReply, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedWalletServer) Recharge(context.Context, *RechargeRequest) (*RechargeReply, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedWalletServer) Transfer(context.Context, *TransferRequest) (*TransferReply, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedWalletServer) Freeze(context.Context, *FreezeRequest) (*FreezeReply, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedWalletServer) Unfreeze(context.Context, *UnfreezeRequest) (*UnfreezeReply, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedWalletServer) GetLedger(context.Context, *GetLedgerRequest) (*GetLedgerReply, error) {
	return nil, grpc.ErrServerStopped
}

func RegisterWalletServer(s *grpc.Server, srv WalletServer) {
	s.RegisterService(&_Wallet_serviceDesc, srv)
}

var _Wallet_serviceDesc = grpc.ServiceDesc{
	ServiceName: "wallet.v1.Wallet",
	HandlerType: (*WalletServer)(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "CreateAccount"},
		{MethodName: "GetAccount"},
		{MethodName: "GetAccounts"},
		{MethodName: "Deduct"},
		{MethodName: "Recharge"},
		{MethodName: "Transfer"},
		{MethodName: "Freeze"},
		{MethodName: "Unfreeze"},
		{MethodName: "GetLedger"},
	},
}
