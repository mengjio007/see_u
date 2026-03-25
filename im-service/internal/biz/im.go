package biz

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

type Message struct {
	ID             int64
	ConversationID int64
	FromUserID     int64
	ToUserID       int64
	Type           int32
	Content        string
	IsRead         bool
	CreatedAt      time.Time
}

type Conversation struct {
	ConversationID int64
	UserID         int64
	Nickname       string
	Avatar         string
	LastMessage    string
	UnreadCount    int64
	UpdatedAt      time.Time
}

type Notification struct {
	ID        int64
	UserID    int64
	Type      int32
	Title     string
	Content   string
	IsRead    bool
	CreatedAt time.Time
}

type IMRepo interface {
	SaveMessage(ctx context.Context, msg *Message) error
	GetMessages(ctx context.Context, userID, otherUserID, cursor int64, limit int) ([]*Message, int64, error)
	GetConversations(ctx context.Context, userID int64, offset, limit int) ([]*Conversation, int64, error)
	MarkAsRead(ctx context.Context, userID, conversationID int64) error
	SaveNotification(ctx context.Context, notification *Notification) error
	GetNotifications(ctx context.Context, userID int64, offset, limit int) ([]*Notification, int64, error)
}

type IMUseCase struct {
	repo   IMRepo
	logger *log.Helper
}

func NewIMUseCase(repo IMRepo, logger log.Logger) *IMUseCase {
	return &IMUseCase{repo: repo, logger: log.NewHelper(logger)}
}

func (uc *IMUseCase) SendMessage(ctx context.Context, fromUserID, toUserID int64, msgType int32, content string) (*Message, error) {
	msg := &Message{
		FromUserID: fromUserID,
		ToUserID:   toUserID,
		Type:       msgType,
		Content:    content,
		CreatedAt:  time.Now(),
	}
	if err := uc.repo.SaveMessage(ctx, msg); err != nil {
		return nil, err
	}
	return msg, nil
}

func (uc *IMUseCase) GetConversations(ctx context.Context, userID int64, page, pageSize int) ([]*Conversation, int64, error) {
	offset := (page - 1) * pageSize
	return uc.repo.GetConversations(ctx, userID, offset, pageSize)
}

func (uc *IMUseCase) GetMessages(ctx context.Context, userID, otherUserID, cursor int64, limit int) ([]*Message, int64, error) {
	return uc.repo.GetMessages(ctx, userID, otherUserID, cursor, limit)
}

func (uc *IMUseCase) MarkAsRead(ctx context.Context, userID, conversationID int64) error {
	return uc.repo.MarkAsRead(ctx, userID, conversationID)
}

func (uc *IMUseCase) SendNotification(ctx context.Context, userID int64, notifType int32, title, content string) (*Notification, error) {
	notification := &Notification{
		UserID:    userID,
		Type:      notifType,
		Title:     title,
		Content:   content,
		CreatedAt: time.Now(),
	}
	if err := uc.repo.SaveNotification(ctx, notification); err != nil {
		return nil, err
	}
	return notification, nil
}

func (uc *IMUseCase) GetNotifications(ctx context.Context, userID int64, page, pageSize int) ([]*Notification, int64, error) {
	offset := (page - 1) * pageSize
	return uc.repo.GetNotifications(ctx, userID, offset, pageSize)
}
