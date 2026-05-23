package types

import (
	"encoding/binary"
	"errors"
	"math"
)

// MarketData is the fixed-width representation of a market quote record.
// It is designed to occupy exactly 56 bytes in memory and disk storage.
type MarketData struct {
	Timestamp int64   // 8 bytes (Unix epoch milliseconds)
	Symbol    [8]byte // 8 bytes (fixed-size string, e.g. "BTCUSDT ")
	Open      float64 // 8 Byte
	High      float64 // 8 Byte
	Low       float64 // 8 Byte
	Close     float64 // 8 Byte
	Volume    float64 // 8 Byte
}

// ToBinary serializes the MarketData record into a provided 56-byte slice without allocation.
func (m *MarketData) ToBinary(buf []byte) {
	binary.BigEndian.PutUint64(buf[0:8], uint64(m.Timestamp))
	copy(buf[8:16], m.Symbol[:])
	binary.BigEndian.PutUint64(buf[16:24], math.Float64bits(m.Open))
	binary.BigEndian.PutUint64(buf[24:32], math.Float64bits(m.High))
	binary.BigEndian.PutUint64(buf[32:40], math.Float64bits(m.Low))
	binary.BigEndian.PutUint64(buf[40:48], math.Float64bits(m.Close))
	binary.BigEndian.PutUint64(buf[48:56], math.Float64bits(m.Volume))
}

// FromBinary deserializes a 56-byte big-endian payload back into the MarketData struct.
func (m *MarketData) FromBinary(b []byte) error {
	if len(b) < 56 {
		return errors.New("insufficient bytes to decode MarketData")
	}
	m.Timestamp = int64(binary.BigEndian.Uint64(b[0:8]))
	copy(m.Symbol[:], b[8:16])
	m.Open = math.Float64frombits(binary.BigEndian.Uint64(b[16:24]))
	m.High = math.Float64frombits(binary.BigEndian.Uint64(b[24:32]))
	m.Low = math.Float64frombits(binary.BigEndian.Uint64(b[32:40]))
	m.Close = math.Float64frombits(binary.BigEndian.Uint64(b[40:48]))
	m.Volume = math.Float64frombits(binary.BigEndian.Uint64(b[48:56]))
	return nil
}

// ToStaticSymbol converts a variable-length symbol string into a fixed-width 8-byte array.
// Longer strings are truncated and shorter strings are zero-padded.
func ToStaticSymbol(s string) [8]byte {
	var sym [8]byte
	copy(sym[:], s)
	return sym
}
