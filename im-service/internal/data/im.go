package data

import (
	"context"
	"time"
	"github.com/see_u/im-service/internal/biz"
)

type MessageModel struct {
	ID             int64     `gorm:"primaryKey"`
	ConversationID int64     `gorm:"index:idx_conv"`
	FromUserID     int64     `gorm:"index:idx_from"`
	ToUserID       int64     `gorm:"index:idx_to"`
	Type           int32
	Content        string    `gorm:"size:1024"`
	IsRead         bool      `gorm:"default:false"`
	CreatedAt      time.Time
}
func (MessageModel) TableName() string { return "message" }

type ConversationModel struct {
	ID             int64     `gorm:"primaryKey"`
	UserID         int64     `gorm:"uniqueIndex:uk_user_other"`
	OtherUserID    int64     `gorm:"uniqueIndex:uk_user_other"`
	LastMessage    string    `gorm:"size:256"`
	UnreadCount    int64
	UpdatedAt      time.Time
}
func (ConversationModel) TableName() string { return "conversation" }

type NotificationModel struct {
	ID        int64     `gorm:"primaryKey"`
	UserID    int64     `gorm:"index:idx_user"`
	Type      int32
	Title     string    `gorm:"size:128"`
	Content   string    `gorm:"size:512"`
	IsRead    bool      `gorm:"default:false"`
	CreatedAt time.Time
}
func (NotificationModel) TableName() string { return "notification" }

type imRepo struct{ data *Data }

func (r *imRepo) SaveMessage(ctx context.Context, msg *biz.Message) error {
	po := &MessageModel{
		FromUserID: msg.FromUserID, ToUserID: msg.ToUserID,
		Type: msg.Type, Content: msg.Content,
	}
	if err := r.data.db.WithContext(ctx).Create(po).Error; err != nil { return err }
	msg.ID = po.ID
	return nil
}

func (r *imRepo) GetMessages(ctx context.Context, userID, otherUserID, cursor int64, limit int) ([]*biz.Message, int64, error) {
	var pos []MessageModel
	query := r.data.db.WithContext(ctx).Where(
		"(from_user_id = ? AND to_user_id = ?) OR (from_user_id = ? AND to_user_id = ?)",
		userID, otherUserID, otherUserID, userID,
	)
	if cursor > 0 { query = query.Where("id < ?", cursor) }
	query.Order("created_at DESC").Limit(limit).Find(&pos)

	msgs := make([]*biz.Message, len(pos))
	for i, po := range pos {
		msgs[i] = &biz.Message{
			ID: po.ID, FromUserID: po.FromUserID, ToUserID: po.ToUserID,
			Type: po.Type, Content: po.Content, IsRead: po.IsRead, CreatedAt: po.CreatedAt,
		}
	}
	var nextCursor int64
	if len(pos) > 0 { nextCursor = pos[len(pos)-1].ID }
	return msgs, nextCursor, nil
}

func (r *imRepo) GetConversations(ctx context.Context, userID int64, offset, limit int) ([]*biz.Conversation, int64, error) {
	var pos []ConversationModel
	var total int64
	r.data.db.WithContext(ctx).Model(&ConversationModel{}).Where("user_id = ?", userID).Count(&total)
	r.data.db.WithContext(ctx).Where("user_id = ?", userID).Order("updated_at DESC").Offset(offset).Limit(limit).Find(&pos)

	convs := make([]*biz.Conversation, len(pos))
	for i, po := range pos {
		convs[i] = &biz.Conversation{
			ConversationID: po.ID, UserID: po.UserID,
			LastMessage: po.LastMessage, UnreadCount: po.UnreadCount, UpdatedAt: po.UpdatedAt,
		}
	}
	return convs, total, nil
}

func (r *imRepo) MarkAsRead(ctx context.Context, userID, conversationID int64) error {
	r.data.db.WithContext(ctx).Model(&ConversationModel{}).
		Where("id = ? AND user_id = ?", conversationID, userID).
		Update("unread_count", 0)
	return nil
}

func (r *imRepo) SaveNotification(ctx context.Context, notification *biz.Notification) error {
	po := &NotificationModel{
		UserID: notification.UserID, Type: notification.Type,
		Title: notification.Title, Content: notification.Content,
	}
	if err := r.data.db.WithContext(ctx).Create(po).Error; err != nil { return err }
	notification.ID = po.ID
	return nil
}

func (r *imRepo) GetNotifications(ctx context.Context, userID int64, offset, limit int) ([]*biz.Notification, int64, error) {
	var pos []NotificationModel
	var total int64
	var unreadCount int64
	r.data.db.WithContext(ctx).Model(&NotificationModel{}).Where("user_id = ?", userID).Count(&total)
	r.data.db.WithContext(ctx).Model(&NotificationModel{}).Where("user_id = ? AND is_read = false", userID).Count(&unreadCount)
	r.data.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC").Offset(offset).Limit(limit).Find(&pos)

	notifs := make([]*biz.Notification, len(pos))
	for i, po := range pos {
		notifs[i] = &biz.Notification{
			ID: po.ID, UserID: po.UserID, Type: po.Type,
			Title: po.Title, Content: po.Content, IsRead: po.IsRead, CreatedAt: po.CreatedAt,
		}
	}
	return notifs, unreadCount, nil
}
