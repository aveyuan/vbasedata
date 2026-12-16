package pond

import (
	"errors"
	"sync/atomic"
	"testing"

	"github.com/aveyuan/vbasedata/v2/internal/testenv"
)

func TestNew_DoesNotMutateInputConfig(t *testing.T) {
	c := &Config{}
	p := New(c, testenv.DiscardLogger())
	defer p.Stop()

	if c.MaxWorkers != 0 || c.MaxCapacity != 0 || c.StopAndWait != 0 {
		t.Errorf("New mutated caller config: %+v", c)
	}
	if p.GetPool() == nil {
		t.Error("GetPool returned nil")
	}
}

func TestPool_SubmitAndSubmitErr(t *testing.T) {
	p := New(&Config{MaxWorkers: 4, MaxCapacity: 200}, testenv.DiscardLogger())

	const n = 100
	var counter int64
	for i := 0; i < n; i++ {
		p.Submit(func() {
			atomic.AddInt64(&counter, 1)
		})
	}

	boom := errors.New("boom")
	task := p.SubmitErr(func() error { return boom })
	if err := task.Wait(); !errors.Is(err, boom) {
		t.Fatalf("SubmitErr.Wait() = %v, want %v", err, boom)
	}

	// Panic should be recovered rather than crashing the process.
	panicTask := p.SubmitErr(func() error {
		panic("unexpected")
	})
	if err := panicTask.Wait(); err == nil {
		t.Fatal("expected error from panicking task")
	}

	p.Stop()

	if got := atomic.LoadInt64(&counter); got != n {
		t.Errorf("executed %d tasks, want %d", got, n)
	}
}

func TestNew_NilAndNegativeConfig(t *testing.T) {
	p1 := New(nil, nil)
	var ran atomic.Bool
	p1.Submit(func() { ran.Store(true) })
	p1.Submit(nil)
	p1.Stop()
	if !ran.Load() {
		t.Error("expected task submitted to New(nil, nil) to run")
	}

	p2 := New(&Config{MaxWorkers: -1, MaxCapacity: -5, StopAndWait: -1}, testenv.DiscardLogger())
	p2.Stop()

	var nilPool *Pool
	nilPool.Submit(func() {})
	if nilPool.SubmitErr(func() error { return nil }) != nil {
		t.Error("expected nil from nilPool.SubmitErr")
	}
	nilPool.Stop()
	if nilPool.GetPool() != nil {
		t.Error("expected nil from nilPool.GetPool()")
	}
}
