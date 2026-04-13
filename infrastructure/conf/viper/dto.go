package viper

type AllConfig struct {
	Pid       string       `toml:"pid"`
	Server    ServerConfig `toml:"server"`
	Dos       DosConfig    `toml:"dos"`
	Rpc       RpcConfig    `toml:"rpc"`
	Disf      DisfConfig   `toml:"disf"`
	Redis     RedisConfig  `toml:"redis"`
	Mysql     MysqlConfig  `toml:"mysql"`
	Log       LogConfig    `toml:"log"`
	PublicLog LogConfig    `toml:"public_log"`
}

type ServerConfig struct {
	Env string `toml:"env"`
}

type DosConfig struct {
	DisfName string `toml:"disf_name"`
	Caller   string `toml:"caller"`
}

type RpcConfig struct {
	HttpAddr        string `toml:"http_addr"`
	HttpReadTimeout int    `toml:"http_read_timeout"`
	HttpIdleTimeout int    `toml:"http_idle_timeout"`
}

type DisfConfig struct {
	ConfigFile string `toml:"config_file"`
}

type RedisConfig struct {
	Addrs         string `toml:"addr"`
	Auth          string `toml:"auth"`
	PoolSize      int    `toml:"pool_size"`
	MaxConn       int    `toml:"max_conn"`
	ConnTimeout   int    `toml:"conn_timeout"`
	ReadTimeout   int    `toml:"read_timeout"`
	WriteTimeout  int    `toml:"write_timeout"`
	MetricsSwitch bool   `toml:"metrics_switch"`
	DisfEnable    bool   `toml:"disf_enable"`
	DisfName      string `toml:"disf_name"`
}

type MysqlConfig struct {
	Username        string `toml:"username"`
	Password        string `toml:"password"`
	Host            string `toml:"host"`
	Port            int    `toml:"port"`
	DbName          string `toml:"db_name"`
	Charset         string `toml:"charset"`
	ConnTimeout     int    `toml:"conn_timeout"`
	ReadTimeout     int    `toml:"read_timeout"`
	WriteTimeout    int    `toml:"write_timeout"`
	ConnMaxLifetime int    `toml:"conn_max_lifetime"`
	ConnMaxIdleTime int    `toml:"conn_max_idle_time"`
	MaxOpenConns    int    `toml:"max_open_conns"`
	MaxIdleConns    int    `toml:"max_idle_conns"`
	DisfEnable      bool   `toml:"disf_enable"`
	DisfName        string `toml:"disf_name"`
}

type LogConfig struct {
	FilePrefix         string `toml:"file_prefix"`
	Dir                string `toml:"dir"`
	Level              string `toml:"level"`
	AutoClear          bool   `toml:"auto_clear"`
	ClearHours         int    `toml:"clear_hours"`
	Separate           bool   `toml:"separate"`
	EnableMasking      bool   `toml:"enable_masking"`
	SlowMaskingLatency int    `toml:"slow_masking_latency"`
}
