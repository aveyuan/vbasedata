package vbasedata

import (
	"testing"
)

func TestIdgenerator_Unique(t *testing.T) {
	g := NewIdgenerator(1)

	const n = 5000
	seen := make(map[int64]struct{}, n)
	for i := 0; i < n; i++ {
		id := g.NextId()
		if id <= 0 {
			t.Fatalf("NextId returned non-positive id: %d", id)
		}
		if _, dup := seen[id]; dup {
			t.Fatalf("duplicate id generated: %d", id)
		}
		seen[id] = struct{}{}
	}
}

func TestIdgenerator_Monotonic(t *testing.T) {
	g := NewIdgenerator(2)
	prev := g.NextId()
	for i := 0; i < 1000; i++ {
		id := g.NextId()
		if id <= prev {
			t.Fatalf("ids not strictly increasing: prev=%d cur=%d", prev, id)
		}
		prev = id
	}
}

func TestIdgenerator_LargeWorkId(t *testing.T) {
	for _, workID := range []uint16{16, 63, 1024} {
		g := NewIdgenerator(workID)
		id1 := g.NextId()
		id2 := g.NextId()
		if id1 <= 0 || id2 <= id1 {
			t.Fatalf("workID=%d generated invalid ids: %d, %d", workID, id1, id2)
		}
	}
}

func TestNewIdgeneratorWithConfig(t *testing.T) {
	if _, err := NewIdgeneratorWithConfig(nil); err == nil {
		t.Error("expected error for nil config")
	}
	if _, err := NewIdgeneratorWithConfig(&IdgeneratorConfig{WorkerId: 16, WorkerIdBitLength: 4}); err == nil {
		t.Error("expected error when WorkerId exceeds WorkerIdBitLength capacity")
	}
	if _, err := NewIdgeneratorWithConfig(&IdgeneratorConfig{WorkerId: 1, WorkerIdBitLength: 16}); err == nil {
		t.Error("expected error when WorkerIdBitLength > 15")
	}
	if _, err := NewIdgeneratorWithConfig(&IdgeneratorConfig{WorkerId: 1, WorkerIdBitLength: 12, SeqBitLength: 11}); err == nil {
		t.Error("expected error when WorkerIdBitLength + SeqBitLength > 22")
	}

	g, err := NewIdgeneratorWithConfig(&IdgeneratorConfig{
		WorkerId:          30,
		WorkerIdBitLength: 6,
		SeqBitLength:      8,
	})
	if err != nil {
		t.Fatalf("NewIdgeneratorWithConfig valid: %v", err)
	}
	if id := g.NextId(); id <= 0 {
		t.Fatalf("NextId returned non-positive id: %d", id)
	}
}
