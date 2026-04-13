package viper

import (
	"context"
	"flag"
	"fmt"
	"sync"

	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"
)

type viperConfig struct {
	v        *viper.Viper
	confPath string
	// defaultCfg 默认配置路径
	defaultCfg string
	// once 保证flag仅解析一次
	once sync.Once
	// 反序列化后的配置
	all *AllConfig
}

// Instance 配置单例
var instance *viperConfig

const (
	// DefaultConfPath 默认配置文件路径
	DefaultConfPath = "./conf/app.zjy-dev-v.toml"
	// ConfigType 配置文件格式
	ConfigType = "toml"
)

func initInstance() {
	instance = &viperConfig{
		v:          viper.New(),
		defaultCfg: DefaultConfPath,
	}
}

// Init 初始化读取配置文件
func Init(ctx context.Context) error {
	initInstance()

	// 保证flag仅解析一次，避免重复调用panic
	instance.once.Do(func() {
		// 绑定命令行参数到私有confPath
		flag.StringVar(&instance.confPath, "c", instance.defaultCfg, "-c set config file path")
		flag.Parse()
	})

	// 校验配置路径非空
	if instance.confPath == "" {
		return fmt.Errorf("viper_config_init_error||config file path is empty")
	}

	// 配置viper
	instance.v.SetConfigFile(instance.confPath)
	// 指定配置格式
	instance.v.SetConfigType(ConfigType)

	// 读取配置文件
	if err := instance.v.ReadInConfig(); err != nil {
		// 增强错误信息：包含配置路径 + 原错误
		return fmt.Errorf("viper_config_init_error||failed to read config file [path=%s]: %w", instance.confPath, err)
	}

	conf := new(AllConfig)
	// viper反序列化时对应字段的tag设置为toml
	err := instance.v.Unmarshal(conf, func(d *mapstructure.DecoderConfig) {
		d.TagName = ConfigType
	})
	if err != nil {
		return fmt.Errorf("viper_config_init_error||failed to unmarshal config file [path=%s]: %w", instance.confPath, err)
	}
	instance.all = conf

	return nil
}

// InitByPath 指定配置文件初始化配置，用于单测
func InitByPath(ctx context.Context, path string) error {
	if path == "" {
		return fmt.Errorf("viper_config_init_error||config file path is empty")
	}

	initInstance()
	instance.confPath = path
	instance.v.SetConfigFile(instance.confPath)
	instance.v.SetConfigType(ConfigType)

	if err := instance.v.ReadInConfig(); err != nil {
		return fmt.Errorf("viper_config_init_error||failed to read config file [path=%s]: %w", instance.confPath, err)
	}

	conf := new(AllConfig)
	// viper反序列化时对应字段的tag设置为toml
	err := instance.v.Unmarshal(conf, func(d *mapstructure.DecoderConfig) {
		d.TagName = ConfigType
	})
	if err != nil {
		return fmt.Errorf("viper_config_init_error||failed to unmarshal config file [path=%s]: %w", instance.confPath, err)
	}
	instance.all = conf

	return nil
}

func GetAllConfig() *AllConfig {
	if instance == nil || instance.v == nil {
		panic("请先调用config.Init()/InitByPath()初始化配置")
	}
	return instance.all
}
