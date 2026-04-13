package redis

import (
	"context"
	"safe-interceptor/infrastructure/conf/viper"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	client *redis.Client
)

// Init 初始化Redis客户端
func Init(ctx context.Context) error {
	redisConf := viper.GetAllConfig().Redis
	cli, err := newRedisClient(ctx, redisConf)
	if err != nil {
		return err
	}
	client = cli

	// 验证连接是否正常
	if err := client.Ping(ctx).Err(); err != nil {
		return err
	}

	return nil
}

// GetClient 获取Redis客户端实例（和原函数逻辑对齐，未初始化则panic）
func GetClient() *redis.Client {
	if client == nil {
		panic("redis未初始化，请检查代码逻辑")
	}
	return client
}

// newRedisClient 创建Redis客户端（核心初始化逻辑，适配原配置结构）
func newRedisClient(ctx context.Context, conf viper.RedisConfig) (*redis.Client, error) {
	// 解析配置，适配go-redis的客户端选项
	opts := &redis.Options{
		// 基础连接配置
		Addr:       conf.Addrs, // Redis地址（格式：host:port）
		Password:   conf.Auth,  // 认证密码
		DB:         0,          // 默认DB，可根据需求从配置添加
		MaxRetries: 3,          // 重试次数，可配置化

		// 连接池配置
		PoolSize:     conf.PoolSize, // 连接池大小
		MinIdleConns: 10,            // 最小空闲连接数，可选配置

		ReadTimeout:  time.Duration(conf.ReadTimeout) * time.Millisecond,  // 读超时
		WriteTimeout: time.Duration(conf.WriteTimeout) * time.Millisecond, // 写超时
	}

	// 若原配置是集群模式（Addrs为多个地址），则使用ClusterClient
	// 可根据实际需求切换，以下是单机版（最常用）
	client := redis.NewClient(opts)

	return client, nil
}

func Exists(ctx context.Context, key string) (bool, error) {
	res, err := GetClient().Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return res > 0, nil
}
