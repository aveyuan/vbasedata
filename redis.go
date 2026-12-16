package vbasedata

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	redis "github.com/redis/go-redis/v9"
)

type RedisConfig struct {
	Addr                  []string `json:"addr" yaml:"addr"`                                         // redis地址
	Username              string   `json:"username" yaml:"username"`                                 // redis ACL 用户名（可选）
	Auth                  string   `json:"auth" yaml:"auth"`                                         // redis密码
	PoolSize              int      `json:"pool_size" yaml:"pool_size"`                               // 连接池最大
	MaxIdle               int      `json:"max_idle" yaml:"max_idle"`                                 // 空闲连接数
	DialTimeout           int      `json:"dial_timeout" yaml:"dial_timeout"`                         // 建连超时时间，单位秒
	ReadTimeout           int      `json:"read_timeout" yaml:"read_timeout"`                         // 读取超时时间，单位秒
	WriteTimeout          int      `json:"write_timeout" yaml:"write_timeout"`                       // 写入超时时间，单位秒
	MaxIdleTime           int      `json:"max_idle_time" yaml:"max_idle_time"`                       // 最大空闲时间，单位秒
	DB                    int      `json:"db" yaml:"db"`                                             // redis数据库
	MasterName            string   `json:"master_name" yaml:"master_name"`                           // 哨兵模式下的主节点名称
	SentinelUsername      string   `json:"sentinel_username" yaml:"sentinel_username"`               // 哨兵模式下的用户名
	SentinelPassword      string   `json:"sentinel_password" yaml:"sentinel_password"`               // 哨兵模式下的密码
	TLS                   bool     `json:"tls" yaml:"tls"`                                           // 是否启用 TLS
	TLSInsecureSkipVerify bool     `json:"tls_insecure_skip_verify" yaml:"tls_insecure_skip_verify"` // TLS 是否跳过证书校验
}

func buildRedisUniversalOptions(c *RedisConfig) (*redis.UniversalOptions, error) {
	if c == nil {
		return nil, errors.New("redis配置参数不能为空")
	}
	if len(c.Addr) == 0 {
		return nil, errors.New("redis地址不能为空")
	}
	addrs := make([]string, 0, len(c.Addr))
	for _, addr := range c.Addr {
		trimmed := strings.TrimSpace(addr)
		if trimmed == "" {
			return nil, errors.New("redis地址不能为空")
		}
		addrs = append(addrs, trimmed)
	}

	opts := &redis.UniversalOptions{
		PoolSize:         c.PoolSize,
		MaxIdleConns:     c.MaxIdle,
		Addrs:            addrs,
		Username:         c.Username,
		Password:         c.Auth,
		DialTimeout:      time.Duration(c.DialTimeout) * time.Second,
		ReadTimeout:      time.Duration(c.ReadTimeout) * time.Second,
		WriteTimeout:     time.Duration(c.WriteTimeout) * time.Second,
		DB:               c.DB,
		MasterName:       c.MasterName,
		SentinelUsername: c.SentinelUsername,
		SentinelPassword: c.SentinelPassword,
		ConnMaxIdleTime:  time.Duration(c.MaxIdleTime) * time.Second,
	}
	if c.TLS {
		opts.TLSConfig = &tls.Config{
			MinVersion:         tls.VersionTLS12,
			InsecureSkipVerify: c.TLSInsecureSkipVerify,
		}
	}
	return opts, nil
}

// NewRedis redis连接
func NewRedis(c *RedisConfig, logger *slog.Logger) (redis.UniversalClient, func(), error) {
	opts, err := buildRedisUniversalOptions(c)
	if err != nil {
		return nil, nil, err
	}
	if logger == nil {
		logger = slog.Default()
	}

	logger.Info("初始化 Redis 客户端", "addresses", opts.Addrs)
	rdb := redis.NewUniversalClient(opts)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pong, err := rdb.Ping(ctx).Result()
	if err != nil {
		_ = rdb.Close()
		return nil, nil, fmt.Errorf("ping redis: %w", err)
	}
	logger.Info("Redis ping 成功", "result", pong)

	closeFn := func() {
		logger.Info("Redis 连接池关闭")
		if err := rdb.Close(); err != nil {
			logger.Error("Redis 连接池关闭失败", "error", err)
		}
	}
	return rdb, closeFn, nil
}
