package conf

import "time"

type Bootstrap struct {
	Server *Server `json:"server"`
	Data   *Data   `json:"data"`
}

type Server struct {
	Http *Server_HTTP `json:"http"`
	Grpc *Server_GRPC `json:"grpc"`
}

type Server_HTTP struct {
	Addr    string    `json:"addr"`
	Timeout *Duration `json:"timeout"`
}

type Server_GRPC struct {
	Addr    string    `json:"addr"`
	Timeout *Duration `json:"timeout"`
}

type Data struct {
	Database *Data_Database `json:"database"`
	Redis    *Data_Redis    `json:"redis"`
	CDN      *Data_CDN      `json:"cdn"`
}

type Data_Database struct {
	Source  string `json:"source"`
	MaxIdle int    `json:"max_idle"`
	MaxOpen int    `json:"max_open"`
}

type Data_Redis struct {
	Addr     string `json:"addr"`
	Password string `json:"password"`
	DB       int    `json:"db"`
}

type Data_CDN struct {
	RTMPServer  string `json:"rtmp_server"`
	HTTPSServer string `json:"https_server"`
	PlayDomain  string `json:"play_domain"`
	Secret      string `json:"secret"`
}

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
