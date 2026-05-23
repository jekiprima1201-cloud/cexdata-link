package api

import (
	"testing"
)

func TestParseCexTickerMessage(t *testing.T) {
	message := []byte(`{"s":"BTCUSDT","t":1680000000000,"o":30000.5,"h":31000.75,"l":29500.25,"c":30500.125,"v":42.75}`)

	result, err := ParseCexTickerMessage(message)
	if err != nil {
		t.Fatal(err)
	}

	if result.Timestamp != 1680000000000 {
		t.Fatalf("expected timestamp 1680000000000, got %d", result.Timestamp)
	}
	if string(result.Symbol[:7]) != "BTCUSDT" {
		t.Fatalf("expected symbol BTCUSDT, got %s", string(result.Symbol[:7]))
	}
	if result.Open != 30000.5 {
		t.Fatalf("expected open 30000.5, got %f", result.Open)
	}
	if result.Close != 30500.125 {
		t.Fatalf("expected close 30500.125, got %f", result.Close)
	}
}

func TestParseCexTickerMessageInvalidJSON(t *testing.T) {
	_, err := ParseCexTickerMessage([]byte(`{"invalid":true}`))
	if err == nil {
		t.Fatal("expected error for invalid JSON payload")
	}
}
