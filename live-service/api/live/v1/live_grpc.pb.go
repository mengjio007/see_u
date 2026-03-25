package v1

import (
	"context"
	"google.golang.org/grpc"
)

type LiveServer interface {
	GetPushURL(context.Context, *GetPushURLRequest) (*GetPushURLReply, error)
	VerifyStream(context.Context, *VerifyStreamRequest) (*VerifyStreamReply, error)
	StreamCallback(context.Context, *StreamCallbackRequest) (*StreamCallbackReply, error)
	GetPlayURL(context.Context, *GetPlayURLRequest) (*GetPlayURLReply, error)
	GetPlayURLByRoom(context.Context, *GetPlayURLByRoomRequest) (*GetPlayURLByRoomReply, error)
	GetStreamStatus(context.Context, *GetStreamStatusRequest) (*GetStreamStatusReply, error)
	GetActiveStreams(context.Context, *GetActiveStreamsRequest) (*GetActiveStreamsReply, error)
}

type UnimplementedLiveServer struct{}

func (UnimplementedLiveServer) GetPushURL(context.Context, *GetPushURLRequest) (*GetPushURLReply, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedLiveServer) VerifyStream(context.Context, *VerifyStreamRequest) (*VerifyStreamReply, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedLiveServer) StreamCallback(context.Context, *StreamCallbackRequest) (*StreamCallbackReply, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedLiveServer) GetPlayURL(context.Context, *GetPlayURLRequest) (*GetPlayURLReply, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedLiveServer) GetPlayURLByRoom(context.Context, *GetPlayURLByRoomRequest) (*GetPlayURLByRoomReply, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedLiveServer) GetStreamStatus(context.Context, *GetStreamStatusRequest) (*GetStreamStatusReply, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedLiveServer) GetActiveStreams(context.Context, *GetActiveStreamsRequest) (*GetActiveStreamsReply, error) {
	return nil, grpc.ErrServerStopped
}

func RegisterLiveServer(s *grpc.Server, srv LiveServer) {
	s.RegisterService(&_Live_serviceDesc, srv)
}

var _Live_serviceDesc = grpc.ServiceDesc{
	ServiceName: "live.v1.Live",
	HandlerType: (*LiveServer)(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "GetPushURL"},
		{MethodName: "VerifyStream"},
		{MethodName: "StreamCallback"},
		{MethodName: "GetPlayURL"},
		{MethodName: "GetPlayURLByRoom"},
		{MethodName: "GetStreamStatus"},
		{MethodName: "GetActiveStreams"},
	},
}
