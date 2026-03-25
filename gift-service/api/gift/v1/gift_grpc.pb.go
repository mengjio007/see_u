package v1

import (
	"context"
	"google.golang.org/grpc"
)

type GiftServer interface {
	ListGifts(context.Context, *ListGiftsRequest) (*ListGiftsReply, error)
	GetGift(context.Context, *GetGiftRequest) (*GiftInfo, error)
	SendGift(context.Context, *SendGiftRequest) (*SendGiftReply, error)
	GetSendHistory(context.Context, *GetSendHistoryRequest) (*GetSendHistoryReply, error)
	GetReceiveHistory(context.Context, *GetReceiveHistoryRequest) (*GetReceiveHistoryReply, error)
	GetTodayIncome(context.Context, *GetTodayIncomeRequest) (*GetTodayIncomeReply, error)
}

type UnimplementedGiftServer struct{}

func (UnimplementedGiftServer) ListGifts(context.Context, *ListGiftsRequest) (*ListGiftsReply, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedGiftServer) GetGift(context.Context, *GetGiftRequest) (*GiftInfo, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedGiftServer) SendGift(context.Context, *SendGiftRequest) (*SendGiftReply, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedGiftServer) GetSendHistory(context.Context, *GetSendHistoryRequest) (*GetSendHistoryReply, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedGiftServer) GetReceiveHistory(context.Context, *GetReceiveHistoryRequest) (*GetReceiveHistoryReply, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedGiftServer) GetTodayIncome(context.Context, *GetTodayIncomeRequest) (*GetTodayIncomeReply, error) {
	return nil, grpc.ErrServerStopped
}

func RegisterGiftServer(s *grpc.Server, srv GiftServer) {
	s.RegisterService(&_Gift_serviceDesc, srv)
}

var _Gift_serviceDesc = grpc.ServiceDesc{
	ServiceName: "gift.v1.Gift",
	HandlerType: (*GiftServer)(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "ListGifts"},
		{MethodName: "GetGift"},
		{MethodName: "SendGift"},
		{MethodName: "GetSendHistory"},
		{MethodName: "GetReceiveHistory"},
		{MethodName: "GetTodayIncome"},
	},
}
