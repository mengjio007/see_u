package service

import (
	"context"
	"github.com/go-kratos/kratos/v2/log"
	pb "github.com/see_u/im-service/api/im/v1"
	"github.com/see_u/im-service/internal/biz"
)

type IMService struct {
	pb.UnimplementedIMServer
	im     *biz.IMUseCase
	logger *log.Helper
}

func NewIMService(im *biz.IMUseCase, logger log.Logger) *IMService {
	return &IMService{im: im, logger: log.NewHelper(logger)}
}

func (s *IMService) SendMessage(ctx context.Context, req *pb.SendMessageRequest) (*pb.SendMessageReply, error) {
	msg, err := s.im.SendMessage(ctx, req.FromUserId, req.ToUserId, req.Type, req.Content)
	if err != nil {
		return nil, err
	}
	return &pb.SendMessageReply{
		Message: &pb.Message{
			Id:         msg.ID,
			FromUserId: msg.FromUserID,
			ToUserId:   msg.ToUserID,
			Type:       msg.Type,
			Content:    msg.Content,
			IsRead:     msg.IsRead,
			CreatedAt:  msg.CreatedAt.Unix(),
		},
	}, nil
}

func (s *IMService) GetConversations(ctx context.Context, req *pb.GetConversationsRequest) (*pb.GetConversationsReply, error) {
	convs, totalUnread, err := s.im.GetConversations(ctx, req.UserId, int(req.Page), int(req.PageSize))
	if err != nil {
		return nil, err
	}
	items := make([]*pb.Conversation, len(convs))
	for i, c := range convs {
		items[i] = &pb.Conversation{
			ConversationId: c.ConversationID,
			UserId:         c.UserID,
			Nickname:       c.Nickname,
			Avatar:         c.Avatar,
			LastMessage:    c.LastMessage,
			UnreadCount:    c.UnreadCount,
			UpdatedAt:      c.UpdatedAt.Unix(),
		}
	}
	return &pb.GetConversationsReply{
		Conversations: items,
		TotalUnread:   totalUnread,
	}, nil
}

func (s *IMService) GetMessages(ctx context.Context, req *pb.GetMessagesRequest) (*pb.GetMessagesReply, error) {
	msgs, cursor, err := s.im.GetMessages(ctx, req.UserId, req.OtherUserId, req.Cursor, int(req.Limit))
	if err != nil {
		return nil, err
	}
	items := make([]*pb.Message, len(msgs))
	for i, m := range msgs {
		items[i] = &pb.Message{
			Id:         m.ID,
			FromUserId: m.FromUserID,
			ToUserId:   m.ToUserID,
			Type:       m.Type,
			Content:    m.Content,
			IsRead:     m.IsRead,
			CreatedAt:  m.CreatedAt.Unix(),
		}
	}
	return &pb.GetMessagesReply{
		Messages:   items,
		NextCursor: cursor,
	}, nil
}

func (s *IMService) MarkAsRead(ctx context.Context, req *pb.MarkAsReadRequest) (*pb.MarkAsReadReply, error) {
	s.im.MarkAsRead(ctx, req.UserId, req.ConversationId)
	return &pb.MarkAsReadReply{}, nil
}

func (s *IMService) SendNotification(ctx context.Context, req *pb.SendNotificationRequest) (*pb.SendNotificationReply, error) {
	n, err := s.im.SendNotification(ctx, req.UserId, req.Type, req.Title, req.Content)
	if err != nil {
		return nil, err
	}
	return &pb.SendNotificationReply{
		Notification: &pb.Notification{
			Id:        n.ID,
			UserId:    n.UserID,
			Type:      n.Type,
			Title:     n.Title,
			Content:   n.Content,
			IsRead:    n.IsRead,
			CreatedAt: n.CreatedAt.Unix(),
		},
	}, nil
}

func (s *IMService) GetNotifications(ctx context.Context, req *pb.GetNotificationsRequest) (*pb.GetNotificationsReply, error) {
	notifs, unread, err := s.im.GetNotifications(ctx, req.UserId, int(req.Page), int(req.PageSize))
	if err != nil {
		return nil, err
	}
	items := make([]*pb.Notification, len(notifs))
	for i, n := range notifs {
		items[i] = &pb.Notification{
			Id:        n.ID,
			UserId:    n.UserID,
			Type:      n.Type,
			Title:     n.Title,
			Content:   n.Content,
			IsRead:    n.IsRead,
			CreatedAt: n.CreatedAt.Unix(),
		}
	}
	return &pb.GetNotificationsReply{
		Notifications: items,
		UnreadCount:   unread,
	}, nil
}
