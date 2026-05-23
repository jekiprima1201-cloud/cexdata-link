package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cex-data-ingestor/pkg/types"

	"github.com/gorilla/websocket"
)

func TestStartStreamConnWithLocalServer(t *testing.T) {
	upgrader := websocket.Upgrader{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()

		payload := `{"s":"BTCUSDT","t":1680000000000,"o":30000.5,"h":31000.75,"l":29500.25,"c":30500.125,"v":42.75}`
		if err := conn.WriteMessage(websocket.TextMessage, []byte(payload)); err != nil {
			t.Fatal(err)
		}
		// keep connection open long enough for the client to read
		time.Sleep(200 * time.Millisecond)
	}))
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	dataChannel := make(chan types.MarketData, 1)
	go func() {
		_ = StartStreamConn(ctx, wsURL, dataChannel)
	}()

	select {
	case got := <-dataChannel:
		if got.Timestamp != 1680000000000 {
			t.Fatalf("expected timestamp 1680000000000, got %d", got.Timestamp)
		}
		if string(got.Symbol[:7]) != "BTCUSDT" {
			t.Fatalf("expected symbol BTCUSDT, got %s", string(got.Symbol[:7]))
		}
	case <-ctx.Done():
		t.Fatal("timeout waiting for market data")
	}
}
