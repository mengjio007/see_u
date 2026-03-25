package v1

import (
	"context"
	"google.golang.org/grpc"
)

type DanmakuServer interface {
	SendDanmaku(context.Context, *SendDanmakuRequest) (*SendDanmakuReply, error)
	GetHistory(context.Context, *GetHistoryRequest) (*GetHistoryReply, error)
	GetStats(context.Context, *GetStatsRequest) (*GetStatsReply, error)
	BanUser(context.Context, *BanUserRequest) (*BanUserReply, error)
	ClearRoom(context.Context, *ClearRoomRequest) (*ClearRoomReply, error)
}

type UnimplementedDanmakuServer struct{}

func (UnimplementedDanmakuServer) SendDanmaku(context.Context, *SendDanmakuRequest) (*SendDanmakuReply, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedDanmakuServer) GetHistory(context.Context, *GetHistoryRequest) (*GetHistoryReply, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedDanmakuServer) GetStats(context.Context, *GetStatsRequest) (*GetStatsReply, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedDanmakuServer) BanUser(context.Context, *BanUserRequest) (*BanUserReply, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedDanmakuServer) ClearRoom(context.Context, *ClearRoomRequest) (*ClearRoomReply, error) {
	return nil, grpc.ErrServerStopped
}

func RegisterDanmakuServer(s *grpc.Server, srv DanmakuServer) {
	s.RegisterService(&_Danmaku_serviceDesc, srv)
}

var _Danmaku_serviceDesc = grpc.ServiceDesc{
	ServiceName: "danmaku.v1.Danmaku",
	HandlerType: (*DanmakuServer)(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "SendDanmaku"},
		{MethodName: "GetHistory"},
		{MethodName: "GetStats"},
		{MethodName: "BanUser"},
		{MethodName: "ClearRoom"},
	},
}
