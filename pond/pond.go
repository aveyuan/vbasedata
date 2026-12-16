package pond

import (
	"fmt"
	"log/slog"
	"time"

	pondv2 "github.com/alitto/pond/v2"
)

type Config struct {
	MaxWorkers  int `yaml:"max_workers" json:"max_workers"`
	MaxCapacity int `yaml:"max_capacity" json:"max_capacity"`
	StopAndWait int `yaml:"stop_and_wait" json:"stop_and_wait"` // 停止时最长等待时间，单位秒，默认 5
}

type Pool struct {
	pool        pondv2.Pool
	log         *slog.Logger
	stopAndWait time.Duration
}

func normalizeConfig(c *Config) Config {
	var cfg Config
	if c != nil {
		cfg = *c
	}
	if cfg.MaxWorkers <= 0 {
		cfg.MaxWorkers = 10
	}
	if cfg.MaxCapacity < 0 {
		cfg.MaxCapacity = 0
	}
	if cfg.StopAndWait <= 0 {
		cfg.StopAndWait = 5
	}
	return cfg
}

// New 创建基于 pond/v2 的任务池封装（不会修改调用方传入的 Config）。
func New(c *Config, log *slog.Logger) *Pool {
	cfg := normalizeConfig(c)
	if log == nil {
		log = slog.Default()
	}

	var opts []pondv2.Option
	if cfg.MaxCapacity > 0 {
		opts = append(opts, pondv2.WithQueueSize(cfg.MaxCapacity))
	}

	return &Pool{
		pool:        pondv2.NewPool(cfg.MaxWorkers, opts...),
		log:         log,
		stopAndWait: time.Duration(cfg.StopAndWait) * time.Second,
	}
}

// Submit 提交一个异步任务；若任务发生 panic 会捕获并记录日志。
func (p *Pool) Submit(f func()) {
	if p == nil || p.pool == nil || f == nil {
		return
	}
	p.pool.Submit(func() {
		defer func() {
			if r := recover(); r != nil {
				p.log.Error(fmt.Sprintf("当前Pond运行的任务异常退出:%v", r))
			}
		}()
		f()
	})
}

// SubmitErr 提交一个可返回 error 的任务并返回 pond/v2 Task，支持调用方 Wait()。
func (p *Pool) SubmitErr(f func() error) pondv2.Task {
	if p == nil || p.pool == nil || f == nil {
		return nil
	}
	return p.pool.SubmitErr(func() (err error) {
		defer func() {
			if r := recover(); r != nil {
				p.log.Error(fmt.Sprintf("当前Pond运行的任务异常退出:%v", r))
				err = fmt.Errorf("pond task panic: %v", r)
			}
		}()
		return f()
	})
}

// GetPool 返回底层 pond/v2 Pool，便于使用 Subpool / TaskGroup 等高级特性。
func (p *Pool) GetPool() pondv2.Pool {
	if p == nil {
		return nil
	}
	return p.pool
}

// Stop 停止任务池并在 StopAndWait 超时内等待在途任务完成。
func (p *Pool) Stop() {
	if p == nil || p.pool == nil {
		return
	}
	done := make(chan struct{})
	go func() {
		p.pool.StopAndWait()
		close(done)
	}()
	timer := time.NewTimer(p.stopAndWait)
	defer timer.Stop()
	select {
	case <-done:
	case <-timer.C:
		p.log.Warn("Pond 停止等待超时", "timeout", p.stopAndWait)
	}
}
