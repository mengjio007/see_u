package conf

type Bootstrap struct {
	Server *Server `json:"server"`
	Data   *Data   `json:"data"`
}

type Server struct {
	Grpc *Server_GRPC `json:"grpc"`
}

type Server_GRPC struct {
	Addr string `json:"addr"`
}

type Data struct {
	Database   *Data_Database `json:"database"`
	WalletAddr string         `json:"wallet_addr"`
}

type Data_Database struct {
	Source  string `json:"source"`
	MaxIdle int    `json:"max_idle"`
	MaxOpen int    `json:"max_open"`
}
