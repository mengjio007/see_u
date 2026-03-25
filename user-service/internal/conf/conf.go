package conf

import (
	"time"
)

// Bootstrap 配置入口
type Bootstrap struct {
	Server *Server `json:"server"`
	Data   *Data   `json:"data"`
}

// Server 服务配置
type Server struct {
	Http *Server_HTTP `json:"http"`
	Grpc *Server_GRPC `json:"grpc"`
}

// Server_HTTP HTTP服务配置
type Server_HTTP struct {
	Addr    string     `json:"addr"`
	Timeout *Duration  `json:"timeout"`
}

// Server_GRPC gRPC服务配置
type Server_GRPC struct {
	Addr    string     `json:"addr"`
	Timeout *Duration  `json:"timeout"`
}

// Data 数据层配置
type Data struct {
	Database *Data_Database `json:"database"`
	Redis    *Data_Redis    `json:"redis"`
	Jwt      *Data_Jwt      `json:"jwt"`
}

// Data_Database 数据库配置
type Data_Database struct {
	Source  string `json:"source"`
	MaxIdle int    `json:"max_idle"`
	MaxOpen int    `json:"max_open"`
}

// Data_Redis Redis配置
type Data_Redis struct {
	Addr     string `json:"addr"`
	Password string `json:"password"`
	DB       int    `json:"db"`
}

// Data_Jwt JWT配置
type Data_Jwt struct {
	Secret        string    `json:"secret"`
	AccessExpire  *Duration `json:"access_expire"`
	RefreshExpire *Duration `json:"refresh_expire"`
}

// Duration 自定义时间类型
type Duration struct {
	time.Duration
}

func (d *Duration) UnmarshalText(text []byte) error {
	var err error
	d.Duration, err = time.ParseDuration(string(text))
	return err
}

func (d Duration) MarshalText() ([]byte, error) {
	return []byte(d.Duration.String()), nil
}
