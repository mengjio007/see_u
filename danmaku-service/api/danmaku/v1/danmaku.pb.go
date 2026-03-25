package v1

type DanmakuMessage struct {
	Id        int64  `json:"id,omitempty"`
	RoomId    int64  `json:"room_id,omitempty"`
	UserId    int64  `json:"user_id,omitempty"`
	Nickname  string `json:"nickname,omitempty"`
	Avatar    string `json:"avatar,omitempty"`
	Content   string `json:"content,omitempty"`
	Type      int32  `json:"type,omitempty"`
	Color     string `json:"color,omitempty"`
	Position  int32  `json:"position,omitempty"`
	CreatedAt int64  `json:"created_at,omitempty"`
}

type SendDanmakuRequest struct {
	RoomId   int64  `json:"room_id,omitempty"`
	UserId   int64  `json:"user_id,omitempty"`
	Content  string `json:"content,omitempty"`
	Type     int32  `json:"type,omitempty"`
	Color    string `json:"color,omitempty"`
	Position int32  `json:"position,omitempty"`
}

type SendDanmakuReply struct {
	Message *DanmakuMessage `json:"message,omitempty"`
}

type GetHistoryRequest struct {
	RoomId int64 `json:"room_id,omitempty"`
	Cursor int64 `json:"cursor,omitempty"`
	Limit  int32 `json:"limit,omitempty"`
}

type GetHistoryReply struct {
	Messages   []*DanmakuMessage `json:"messages,omitempty"`
	NextCursor int64             `json:"next_cursor,omitempty"`
	HasMore    bool              `json:"has_more,omitempty"`
}

type GetStatsRequest struct {
	RoomId int64 `json:"room_id,omitempty"`
}

type GetStatsReply struct {
	TotalCount int64 `json:"total_count,omitempty"`
	TodayCount int64 `json:"today_count,omitempty"`
	ActiveUsers int64 `json:"active_users,omitempty"`
}

type BanUserRequest struct {
	RoomId   int64  `json:"room_id,omitempty"`
	UserId   int64  `json:"user_id,omitempty"`
	Duration int64  `json:"duration,omitempty"`
	Reason   string `json:"reason,omitempty"`
}

type BanUserReply struct{}

type ClearRoomRequest struct {
	RoomId int64 `json:"room_id,omitempty"`
}

type ClearRoomReply struct{}

func (x *DanmakuMessage) Reset()       {}
func (x *SendDanmakuRequest) Reset()   {}
func (x *SendDanmakuReply) Reset()     {}
func (x *GetHistoryRequest) Reset()    {}
func (x *GetHistoryReply) Reset()      {}
func (x *GetStatsRequest) Reset()      {}
func (x *GetStatsReply) Reset()        {}
func (x *BanUserRequest) Reset()       {}
func (x *BanUserReply) Reset()         {}
func (x *ClearRoomRequest) Reset()     {}
func (x *ClearRoomReply) Reset()       {}
