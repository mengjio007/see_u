package v1

import (
	"context"
	"google.golang.org/grpc"
)

type IMServer interface {
	SendMessage(context.Context, *SendMessageRequest) (*SendMessageReply, error)
	GetConversations(context.Context, *GetConversationsRequest) (*GetConversationsReply, error)
	GetMessages(context.Context, *GetMessagesRequest) (*GetMessagesReply, error)
	MarkAsRead(context.Context, *MarkAsReadRequest) (*MarkAsReadReply, error)
	SendNotification(context.Context, *SendNotificationRequest) (*SendNotificationReply, error)
	GetNotifications(context.Context, *GetNotificationsRequest) (*GetNotificationsReply, error)
}

type UnimplementedIMServer struct{}

func (UnimplementedIMServer) SendMessage(context.Context, *SendMessageRequest) (*SendMessageReply, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedIMServer) GetConversations(context.Context, *GetConversationsRequest) (*GetConversationsReply, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedIMServer) GetMessages(context.Context, *GetMessagesRequest) (*GetMessagesReply, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedIMServer) MarkAsRead(context.Context, *MarkAsReadRequest) (*MarkAsReadReply, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedIMServer) SendNotification(context.Context, *SendNotificationRequest) (*SendNotificationReply, error) {
	return nil, grpc.ErrServerStopped
}
func (UnimplementedIMServer) GetNotifications(context.Context, *GetNotificationsRequest) (*GetNotificationsReply, error) {
	return nil, grpc.ErrServerStopped
}

func RegisterIMServer(s *grpc.Server, srv IMServer) {
	s.RegisterService(&_IM_serviceDesc, srv)
}

var _IM_serviceDesc = grpc.ServiceDesc{
	ServiceName: "im.v1.IM",
	HandlerType: (*IMServer)(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "SendMessage"},
		{MethodName: "GetConversations"},
		{MethodName: "GetMessages"},
		{MethodName: "MarkAsRead"},
		{MethodName: "SendNotification"},
		{MethodName: "GetNotifications"},
	},
}
