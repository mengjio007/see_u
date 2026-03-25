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
	Redis *Data_Redis `json:"redis"`
}

type Data_Redis struct {
	Addr     string `json:"addr"`
	Password string `json:"password"`
	DB       int    `json:"db"`
}
