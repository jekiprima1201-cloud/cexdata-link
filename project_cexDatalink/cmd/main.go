package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"sync"
	"time"

	"cex-data-ingestor/pkg/api"
	"cex-data-ingestor/pkg/buffer"
	"cex-data-ingestor/pkg/storage"
	"cex-data-ingestor/pkg/types"
)

// main sets up the ingestion pipeline, parses runtime configuration,
// spawns the network and storage goroutines, and waits for shutdown.
func main() {
	fmt.Println("=== RUNNING CEX DATA INGESTOR INFRASTRUCTURE ===")

	defaultAPIURL := "wss://stream.binance.com:9443/ws/btcusdt@miniTicker"
	if envURL := os.Getenv("CEX_API_URL"); envURL != "" {
		defaultAPIURL = envURL
	}

	// Allow users to override the WebSocket endpoint via flag or environment.
	apiURL := flag.String("api-url", defaultAPIURL, "WebSocket API URL for the CEX stream")
	flag.Parse()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	dbBuffer := buffer.NewDataBuffer()
	store := storage.NewBinaryStorage("storage_data")

	// dataChannel carries market data from the network agent to the in-memory buffer engine.
	dataChannel := make(chan types.MarketData, 10000)

	var wg sync.WaitGroup

	// -------------------------------------------------------------
	// GOROUTINE THREAD 1: NETWORK AGENT (REAL CEX API)
	// -------------------------------------------------------------
	// This goroutine reads data from the WebSocket API and forwards it to the buffer channel.
	wg.Add(1)
	go func() {
		defer wg.Done()

		fmt.Printf("[THREAD AGEN] Menggunakan API URL: %s\n", *apiURL)
		fmt.Println("[THREAD AGEN] Mencoba menyambungkan ke API Real CEX WebSocket...")

		for dbBuffer.IsActive() && ctx.Err() == nil {
			err := api.StartStreamConn(ctx, *apiURL, dataChannel)
			if err != nil && ctx.Err() == nil {
				fmt.Printf("[THREAD AGEN] Koneksi terputus: %v. Mencoba menyambung kembali dalam 3 detik...\n", err)
				time.Sleep(3 * time.Second)
				continue
			}
			return
		}

		close(dataChannel)
		fmt.Println("[THREAD AGEN] Pipa Jaringan Ditutup. Agen Berhenti.")
	}()

	// -------------------------------------------------------------
	// GOROUTINE THREAD 2: STORAGE ENGINE (BUFFER FLUSHER)
	// -------------------------------------------------------------
	// This goroutine consumes buffered market data and flushes batches to disk when triggered.
	wg.Add(1)
	go func() {
		defer wg.Done()
		fmt.Println("[THREAD ENGINE] PEMANTAU RAM BUFFER SIAP BEROPERASI...")

		for data := range dataChannel {
			// Put incoming market data into the RAM buffer
			_, action := dbBuffer.Push(data)

			switch action {
			case "TRIGGER_FLUSH":
				fmt.Println("[ENGINE] Antrean menyentuh 10.000! Membekukan batch ke disk...")

				// Copy the first 10,000 records from memory for disk flush
				batchData := make([]types.MarketData, 10000)
				copy(batchData, dbBuffer.Slots[0:10000])

				// Shift remaining buffer data from the backup zone to the front while disk writes proceed
				dbBuffer.ResetFirstHalf()

				offset, err := store.FlushBatch(batchData)
				if err != nil {
					dbBuffer.TurnOff("ENGINE_THREAD_UNRESPONSIVE")
					cancel()
					return
				}
				fmt.Printf("[ENGINE] Berhasil Commit 10.000 data pada Byte Offset: %d\n", offset)

			case "CRITICAL":
				fmt.Println("[🚨 EMERGENCY] RAM BUFFER JEBOL (20.000)! Sinyal Sistem Dimatikan.")
				cancel()
				return
			}
		}

		if dbBuffer.Counter > 0 {
			fmt.Println("[ENGINE] Menyelesaikan flush sisa data sebelum shutdown...")
			batchData := make([]types.MarketData, dbBuffer.Counter)
			copy(batchData, dbBuffer.Slots[0:dbBuffer.Counter])
			offset, err := store.FlushBatch(batchData)
			if err != nil {
				dbBuffer.TurnOff("FINAL_FLUSH_FAILED")
				cancel()
				return
			}
			fmt.Printf("[ENGINE] Flush final %d data berhasil pada Byte Offset: %d\n", len(batchData), offset)
		}
	}()

	wg.Wait()
	fmt.Println("=== SISTEM SELESAI DENGAN AMAN ===")
}
