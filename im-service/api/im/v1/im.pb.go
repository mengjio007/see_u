package v1

type Message struct {
	Id             int64  `json:"id,omitempty"`
	ConversationId int64  `json:"conversation_id,omitempty"`
	FromUserId     int64  `json:"from_user_id,omitempty"`
	ToUserId       int64  `json:"to_user_id,omitempty"`
	Type           int32  `json:"type,omitempty"`
	Content        string `json:"content,omitempty"`
	IsRead         bool   `json:"is_read,omitempty"`
	CreatedAt      int64  `json:"created_at,omitempty"`
}

type SendMessageRequest struct {
	FromUserId int64  `json:"from_user_id,omitempty"`
	ToUserId   int64  `json:"to_user_id,omitempty"`
	Type       int32  `json:"type,omitempty"`
	Content    string `json:"content,omitempty"`
}

type SendMessageReply struct {
	Message *Message `json:"message,omitempty"`
}

type Conversation struct {
	ConversationId int64  `json:"conversation_id,omitempty"`
	UserId         int64  `json:"user_id,omitempty"`
	Nickname       string `json:"nickname,omitempty"`
	Avatar         string `json:"avatar,omitempty"`
	LastMessage    string `json:"last_message,omitempty"`
	UnreadCount    int64  `json:"unread_count,omitempty"`
	UpdatedAt      int64  `json:"updated_at,omitempty"`
}

type GetConversationsRequest struct {
	UserId   int64 `json:"user_id,omitempty"`
	Page     int32 `json:"page,omitempty"`
	PageSize int32 `json:"page_size,omitempty"`
}

type GetConversationsReply struct {
	Conversations []*Conversation `json:"conversations,omitempty"`
	TotalUnread   int64           `json:"total_unread,omitempty"`
}

type GetMessagesRequest struct {
	UserId      int64 `json:"user_id,omitempty"`
	OtherUserId int64 `json:"other_user_id,omitempty"`
	Cursor      int64 `json:"cursor,omitempty"`
	Limit       int32 `json:"limit,omitempty"`
}

type GetMessagesReply struct {
	Messages   []*Message `json:"messages,omitempty"`
	NextCursor int64      `json:"next_cursor,omitempty"`
}

type MarkAsReadRequest struct {
	UserId         int64 `json:"user_id,omitempty"`
	ConversationId int64 `json:"conversation_id,omitempty"`
}

type MarkAsReadReply struct{}

type Notification struct {
	Id        int64  `json:"id,omitempty"`
	UserId    int64  `json:"user_id,omitempty"`
	Type      int32  `json:"type,omitempty"`
	Title     string `json:"title,omitempty"`
	Content   string `json:"content,omitempty"`
	IsRead    bool   `json:"is_read,omitempty"`
	CreatedAt int64  `json:"created_at,omitempty"`
}

type SendNotificationRequest struct {
	UserId  int64  `json:"user_id,omitempty"`
	Type    int32  `json:"type,omitempty"`
	Title   string `json:"title,omitempty"`
	Content string `json:"content,omitempty"`
}

type SendNotificationReply struct {
	Notification *Notification `json:"notification,omitempty"`
}

type GetNotificationsRequest struct {
	UserId   int64 `json:"user_id,omitempty"`
	Page     int32 `json:"page,omitempty"`
	PageSize int32 `json:"page_size,omitempty"`
}

type GetNotificationsReply struct {
	Notifications []*Notification `json:"notifications,omitempty"`
	UnreadCount   int64           `json:"unread_count,omitempty"`
}

func (x *Message) Reset()                    {}
func (x *SendMessageRequest) Reset()         {}
func (x *SendMessageReply) Reset()           {}
func (x *Conversation) Reset()               {}
func (x *GetConversationsRequest) Reset()    {}
func (x *GetConversationsReply) Reset()      {}
func (x *GetMessagesRequest) Reset()         {}
func (x *GetMessagesReply) Reset()           {}
func (x *MarkAsReadRequest) Reset()          {}
func (x *MarkAsReadReply) Reset()            {}
func (x *Notification) Reset()               {}
func (x *SendNotificationRequest) Reset()    {}
func (x *SendNotificationReply) Reset()      {}
func (x *GetNotificationsRequest) Reset()    {}
func (x *GetNotificationsReply) Reset()      {}
