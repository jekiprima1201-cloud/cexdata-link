package buffer

import (
	"cex-data-ingestor/pkg/types"
	"testing"
)

func TestResetFirstHalfLessThanHighWatermark(t *testing.T) {
	b := NewDataBuffer()
	b.Counter = 5000
	b.ResetFirstHalf()
	if b.Counter != 0 {
		t.Fatalf("expected counter 0, got %d", b.Counter)
	}
}

func TestResetFirstHalfWithOverflow(t *testing.T) {
	b := NewDataBuffer()
	b.Counter = 15000
	for i := 0; i < b.Counter; i++ {
		b.Slots[i].Timestamp = int64(i + 1)
	}

	b.ResetFirstHalf()
	if b.Counter != 5000 {
		t.Fatalf("expected counter 5000, got %d", b.Counter)
	}
	if b.Slots[0].Timestamp != 10001 {
		t.Fatalf("expected first moved timestamp 10001, got %d", b.Slots[0].Timestamp)
	}
	if b.Slots[4999].Timestamp != 15000 {
		t.Fatalf("expected last moved timestamp 15000, got %d", b.Slots[4999].Timestamp)
	}
}

func TestPushTriggersAndCritical(t *testing.T) {
	b := NewDataBuffer()
	for i := 0; i < HighWatermark-1; i++ {
		ok, action := b.Push(types.MarketData{})
		if !ok || action != "OK" {
			t.Fatalf("expected OK before high watermark, got %s", action)
		}
	}

	ok, action := b.Push(types.MarketData{})
	if !ok || action != "TRIGGER_FLUSH" {
		t.Fatalf("expected TRIGGER_FLUSH at high watermark, got %s", action)
	}

	b.Counter = MaxCapacity
	ok, action = b.Push(types.MarketData{})
	if ok || action != "CRITICAL" {
		t.Fatalf("expected CRITICAL when capacity exceeded, got %s", action)
	}
}
