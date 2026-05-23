package types

import "testing"

func TestMarketDataBinaryRoundTrip(t *testing.T) {
	input := MarketData{
		Timestamp: 1680000000000,
		Symbol:    ToStaticSymbol("BTCUSDT"),
		Open:      30000.5,
		High:      31000.75,
		Low:       29500.25,
		Close:     30500.125,
		Volume:    42.75,
	}

	data := make([]byte, 56)
	input.ToBinary(data)

	if len(data) != 56 {
		t.Fatalf("expected binary length 56, got %d", len(data))
	}

	var output MarketData
	if err := output.FromBinary(data); err != nil {
		t.Fatal(err)
	}

	if output != input {
		t.Fatalf("round-trip mismatch:\nexpected=%+v\ngot=%+v", input, output)
	}
}

func TestToStaticSymbolPadding(t *testing.T) {
	result := ToStaticSymbol("ETH")
	if string(result[:3]) != "ETH" {
		t.Fatalf("expected prefix ETH, got %s", string(result[:3]))
	}
	for i := 3; i < len(result); i++ {
		if result[i] != 0 {
			t.Fatalf("expected padding zero bytes, got %v at index %d", result[i], i)
		}
	}
}
