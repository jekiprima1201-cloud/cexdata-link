package buffer

import (
	"cex-data-ingestor/pkg/types"
	"fmt"
	"os"
	"sync/atomic"
	"time"
)

const (
	MaxCapacity   = 20000 // maximum size of the preallocated fixed-size buffer
	HighWatermark = 10000 // threshold to trigger a disk flush
)

// DataBuffer holds the preallocated fixed-size memory buffer and run state for incoming market data.
type DataBuffer struct {
	Slots       [MaxCapacity]types.MarketData // Reserve 20,000 fixed slots in memory
	Counter     int                           // Current enqueue position in the buffer
	SistemAktif atomic.Bool                   // Circuit breaker state (true = active, false = stopped)
}

// NewDataBuffer allocates and returns a fresh preallocated buffer with the engine enabled.
func NewDataBuffer() *DataBuffer {
	_ = os.MkdirAll("storage_data", os.ModePerm)
	b := &DataBuffer{
		Counter: 0,
	}
	b.SistemAktif.Store(true)
	return b
}

// IsActive returns whether the buffer is still accepting new data.
func (b *DataBuffer) IsActive() bool {
	return b.SistemAktif.Load()
}

// Push appends new market data to the buffer and returns a control action.
// It will trigger a flush at high watermark and stop ingestion at full capacity.
func (b *DataBuffer) Push(data types.MarketData) (bool, string) {
	if !b.SistemAktif.Load() {
		return false, "REJECTED"
	}

	// Failsafe: if the buffer is full, stop ingestion to protect the system.
	if b.Counter >= MaxCapacity {
		b.TurnOff("DATA_TSUNAMI_OR_DISK_BOTTLENECK")
		return false, "CRITICAL"
	}

	b.Slots[b.Counter] = data
	b.Counter++

	// Trigger a disk flush when the high watermark is reached.
	if b.Counter == HighWatermark {
		return true, "TRIGGER_FLUSH"
	}

	return true, "OK"
}

// TurnOff acts as an emergency circuit breaker: it disables data ingestion and logs the failure.
func (b *DataBuffer) TurnOff(alasan string) {
	b.SistemAktif.Store(false)

	logMessage := fmt.Sprintf("[%s] EMERGENCY STOP: Circuit breaker activated. Reason: %s. Memory capacity %d exceeded.\n",
		time.Now().Format("2006-01-02 15:04:05.000"),
		alasan,
		MaxCapacity,
	)

	file, err := os.OpenFile("storage_data/emergency_stop.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err == nil {
		defer file.Close()
		_, _ = file.WriteString(logMessage)
	}
	fmt.Print(logMessage)
}

// ResetFirstHalf shifts remaining buffered records from the backup zone to the start of the buffer.
// This frees room for new incoming data while preserving the unflushed tail.
func (b *DataBuffer) ResetFirstHalf() {
	if b.Counter <= HighWatermark {
		b.Counter = 0
		return
	}

	remainingData := b.Counter - HighWatermark
	copy(b.Slots[0:remainingData], b.Slots[HighWatermark:b.Counter])
	b.Counter = remainingData
}
