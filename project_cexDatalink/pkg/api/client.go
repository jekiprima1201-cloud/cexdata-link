package api

import (
	"cex-data-ingestor/pkg/types"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/gorilla/websocket"
)

// CexTickerResponse defines the expected JSON payload shape returned by a CEX ticker WebSocket stream.
// Each exchange may use a slightly different payload format, so this struct represents one common variant.
type CexTickerResponse struct {
	Symbol    string  `json:"s"` // e.g.: "BTCUSDT"
	Timestamp int64   `json:"t"` // Unix timestamp in milliseconds
	Open      float64 `json:"o"`
	High      float64 `json:"h"`
	Low       float64 `json:"l"`
	Close     float64 `json:"c"`
	Volume    float64 `json:"v"`
}

// ParseCexTickerMessage converts the raw JSON message from the exchange feed into the internal MarketData format.
// It validates required fields and applies the fixed-width symbol encoding.
func ParseCexTickerMessage(message []byte) (types.MarketData, error) {
	var cexData CexTickerResponse
	if err := json.Unmarshal(message, &cexData); err != nil {
		return types.MarketData{}, err
	}
	if cexData.Symbol == "" || cexData.Timestamp == 0 {
		return types.MarketData{}, fmt.Errorf("missing required ticker fields")
	}

	return types.MarketData{
		Timestamp: cexData.Timestamp,
		Symbol:    types.ToStaticSymbol(cexData.Symbol),
		Open:      cexData.Open,
		High:      cexData.High,
		Low:       cexData.Low,
		Close:     cexData.Close,
		Volume:    cexData.Volume,
	}, nil
}

// StartStreamConn opens a WebSocket connection to the configured exchange endpoint.
// It reads each message, parses it into MarketData, and sends the result into the provided channel.
func StartStreamConn(ctx context.Context, url string, dataChannel chan<- types.MarketData) error {
	// Dial the CEX WebSocket server using context for graceful shutdown.
	dialer := websocket.DefaultDialer
	conn, _, err := dialer.DialContext(ctx, url, nil)
	if err != nil {
		log.Printf("Gagal terhubung ke CEX: %v", err)
		return err
	}
	defer conn.Close()

	for {
		// Check for shutdown request before attempting a new read.
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		conn.SetReadDeadline(time.Now().Add(30 * time.Second))
		_, message, err := conn.ReadMessage()
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			log.Printf("Koneksi terputus: %v", err)
			return err
		}

		marketData, err := ParseCexTickerMessage(message)
		if err != nil {
			continue // Skip if the incoming message does not match the expected format
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case dataChannel <- marketData:
		}
	}
}
