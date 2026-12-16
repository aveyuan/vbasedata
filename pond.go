package vbasedata

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/alitto/pond"
)

type PondConfig struct {
	MaxWorkers  int `yaml:"max_workers" json:"max_workers"`
	MinWorkers  int `yaml:"min_workers" json:"min_workers"`
	MaxCapacity int `yaml:"max_capacity" json:"max_capacity"`
	StopAndWait int `yaml:"stop_and_wait" json:"stop_and_wait"`
}

type Pond struct {
	pond        *pond.WorkerPool
	stopAndWait int
}

func NewPond(c *PondConfig, log *slog.Logger) *Pond {
	if c == nil {
		c = &PondConfig{}
	}
	if log == nil {
		log = slog.Default()
	}

	if c.MinWorkers <= 0 {
		c.MinWorkers = 2
	}

	if c.MaxWorkers <= 0 {
		c.MaxWorkers = 10
	}

	if c.MaxCapacity < 0 {
		c.MaxCapacity = 0
	}

	// MinWorkers 不能超过 MaxWorkers，否则 pond.New 会 panic。
	if c.MinWorkers > c.MaxWorkers {
		c.MinWorkers = c.MaxWorkers
	}

	if c.StopAndWait <= 0 {
		c.StopAndWait = 5
	}

	return &Pond{
		pond: pond.New(c.MaxWorkers, c.MaxCapacity, pond.MinWorkers(c.MinWorkers), pond.PanicHandler(func(i interface{}) {
			log.Error(fmt.Sprintf("当前Pond运行的任务异常退出:%v", i))
		})),
		stopAndWait: c.StopAndWait,
	}

}

func (t *Pond) Submit(f func()) {
	if t == nil || t.pond == nil || f == nil {
		return
	}
	t.pond.Submit(f)
}

func (t *Pond) GetPond() *pond.WorkerPool {
	if t == nil {
		return nil
	}
	return t.pond
}

func (t *Pond) Stop() {
	if t == nil || t.pond == nil {
		return
	}
	t.pond.StopAndWaitFor(time.Duration(t.stopAndWait) * time.Second)
}
