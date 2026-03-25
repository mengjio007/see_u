package conf

type Bootstrap struct {
	Server    *Server    `json:"server"`
	Endpoints *Endpoints `json:"endpoints"`
}

type Server struct {
	Http *Server_HTTP `json:"http"`
}

type Server_HTTP struct {
	Addr    string `json:"addr"`
	Timeout string `json:"timeout"`
}

type Endpoints struct {
	UserService    string `json:"user_service"`
	RoomService    string `json:"room_service"`
	LiveService    string `json:"live_service"`
	DanmakuService string `json:"danmaku_service"`
	GiftService    string `json:"gift_service"`
	WalletService  string `json:"wallet_service"`
	IMService      string `json:"im_service"`
}
