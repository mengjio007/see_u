package v1

type GetPushURLRequest struct {
	RoomId int64 `json:"room_id,omitempty"`
	UserId int64 `json:"user_id,omitempty"`
}

type GetPushURLReply struct {
	PushUrl    string `json:"push_url,omitempty"`
	StreamKey  string `json:"stream_key,omitempty"`
	ExpireAt   int64  `json:"expire_at,omitempty"`
}

type VerifyStreamRequest struct {
	StreamKey string `json:"stream_key,omitempty"`
	RoomId    int64  `json:"room_id,omitempty"`
}

type VerifyStreamReply struct {
	Valid bool `json:"valid,omitempty"`
}

type StreamCallbackRequest struct {
	Event     string `json:"event,omitempty"`
	RoomId    int64  `json:"room_id,omitempty"`
	StreamKey string `json:"stream_key,omitempty"`
	Timestamp int64  `json:"timestamp,omitempty"`
}

type StreamCallbackReply struct{}

type GetPlayURLRequest struct {
	RoomId   int64  `json:"room_id,omitempty"`
	Protocol string `json:"protocol,omitempty"`
}

type GetPlayURLReply struct {
	PlayUrl string `json:"play_url,omitempty"`
}

type GetPlayURLByRoomRequest struct {
	RoomId int64 `json:"room_id,omitempty"`
}

type GetPlayURLByRoomReply struct {
	FlvUrl    string `json:"flv_url,omitempty"`
	HlsUrl    string `json:"hls_url,omitempty"`
	RtmpUrl   string `json:"rtmp_url,omitempty"`
	WebrtcUrl string `json:"webrtc_url,omitempty"`
}

type GetStreamStatusRequest struct {
	RoomId int64 `json:"room_id,omitempty"`
}

type GetStreamStatusReply struct {
	IsActive   bool   `json:"is_active,omitempty"`
	StartTime  int64  `json:"start_time,omitempty"`
	Duration   int64  `json:"duration,omitempty"`
	Bitrate    int64  `json:"bitrate,omitempty"`
	Resolution string `json:"resolution,omitempty"`
}

type GetActiveStreamsRequest struct{}

type GetActiveStreamsReply struct {
	Streams []*StreamInfo `json:"streams,omitempty"`
	Total   int64        `json:"total,omitempty"`
}

type StreamInfo struct {
	RoomId    int64 `json:"room_id,omitempty"`
	StartTime int64 `json:"start_time,omitempty"`
	Duration  int64 `json:"duration,omitempty"`
	Viewers   int64 `json:"viewers,omitempty"`
}

func (x *GetPushURLRequest) Reset()           {}
func (x *GetPushURLReply) Reset()             {}
func (x *VerifyStreamRequest) Reset()         {}
func (x *VerifyStreamReply) Reset()           {}
func (x *StreamCallbackRequest) Reset()       {}
func (x *StreamCallbackReply) Reset()         {}
func (x *GetPlayURLRequest) Reset()           {}
func (x *GetPlayURLReply) Reset()             {}
func (x *GetPlayURLByRoomRequest) Reset()     {}
func (x *GetPlayURLByRoomReply) Reset()       {}
func (x *GetStreamStatusRequest) Reset()      {}
func (x *GetStreamStatusReply) Reset()        {}
func (x *GetActiveStreamsRequest) Reset()      {}
func (x *GetActiveStreamsReply) Reset()        {}
func (x *StreamInfo) Reset()                  {}
