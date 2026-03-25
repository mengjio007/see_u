package v1

type GiftInfo struct {
	GiftId    int64  `json:"gift_id,omitempty"`
	Name      string `json:"name,omitempty"`
	Icon      string `json:"icon,omitempty"`
	Animation string `json:"animation,omitempty"`
	Price     int64  `json:"price,omitempty"`
	Type      int32  `json:"type,omitempty"`
	Sort      int32  `json:"sort,omitempty"`
	Enabled   bool   `json:"enabled,omitempty"`
}

type ListGiftsRequest struct{}

type ListGiftsReply struct {
	Gifts []*GiftInfo `json:"gifts,omitempty"`
}

type GetGiftRequest struct {
	GiftId int64 `json:"gift_id,omitempty"`
}

type SendGiftRequest struct {
	UserId    int64  `json:"user_id,omitempty"`
	RoomId    int64  `json:"room_id,omitempty"`
	ToUserId  int64  `json:"to_user_id,omitempty"`
	GiftId    int64  `json:"gift_id,omitempty"`
	Count     int32  `json:"count,omitempty"`
	RequestId string `json:"request_id,omitempty"`
}

type SendGiftReply struct {
	Success    bool        `json:"success,omitempty"`
	OrderId    string      `json:"order_id,omitempty"`
	TotalPrice int64       `json:"total_price,omitempty"`
	Balance    int64       `json:"balance,omitempty"`
	Record     *GiftRecord `json:"record,omitempty"`
}

type GiftRecord struct {
	Id          int64  `json:"id,omitempty"`
	UserId      int64  `json:"user_id,omitempty"`
	RoomId      int64  `json:"room_id,omitempty"`
	ToUserId    int64  `json:"to_user_id,omitempty"`
	GiftId      int64  `json:"gift_id,omitempty"`
	GiftName    string `json:"gift_name,omitempty"`
	Count       int32  `json:"count,omitempty"`
	TotalPrice  int64  `json:"total_price,omitempty"`
	CreatedAt   int64  `json:"created_at,omitempty"`
}

type GetSendHistoryRequest struct {
	UserId   int64 `json:"user_id,omitempty"`
	Page     int32 `json:"page,omitempty"`
	PageSize int32 `json:"page_size,omitempty"`
}

type GetSendHistoryReply struct {
	Records []*GiftRecord `json:"records,omitempty"`
	Total   int64        `json:"total,omitempty"`
}

type GetReceiveHistoryRequest struct {
	UserId   int64 `json:"user_id,omitempty"`
	Page     int32 `json:"page,omitempty"`
	PageSize int32 `json:"page_size,omitempty"`
}

type GetReceiveHistoryReply struct {
	Records []*GiftRecord `json:"records,omitempty"`
	Total   int64        `json:"total,omitempty"`
}

type GetTodayIncomeRequest struct {
	UserId int64 `json:"user_id,omitempty"`
}

type GetTodayIncomeReply struct {
	Income int64 `json:"income,omitempty"`
}

func (x *GiftInfo) Reset()                    {}
func (x *ListGiftsRequest) Reset()            {}
func (x *ListGiftsReply) Reset()              {}
func (x *GetGiftRequest) Reset()              {}
func (x *SendGiftRequest) Reset()             {}
func (x *SendGiftReply) Reset()               {}
func (x *GiftRecord) Reset()                  {}
func (x *GetSendHistoryRequest) Reset()       {}
func (x *GetSendHistoryReply) Reset()         {}
func (x *GetReceiveHistoryRequest) Reset()    {}
func (x *GetReceiveHistoryReply) Reset()      {}
func (x *GetTodayIncomeRequest) Reset()       {}
func (x *GetTodayIncomeReply) Reset()         {}
