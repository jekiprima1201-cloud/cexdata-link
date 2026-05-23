package calc

import "testing"

func TestCalculate(t *testing.T) {
	tests := []struct {
		name    string
		num1    float64
		num2    float64
		op      string
		want    float64
		wantErr bool
	}{
		{"Penjumlahan Positif", 5, 3, "+", 8, false},
		{"Pengurangan", 10, 4, "-", 6, false},
		{"Perkalian", 3, 4, "*", 12, false},
		{"Pembagian Normal", 10, 2, "/", 5, false},
		{"Error Pembagian Nol", 10, 0, "/", 0, true},
		{"Operator Tidak Valid", 10, 2, "%", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { // Jika menggunakan Go lama, gunakan: t.Run(tt.name, func(t *testing.T) {
			got, err := Calculate(tt.num1, tt.num2, tt.op)
			if (err != nil) != tt.wantErr {
				t.Errorf("Calculate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("Calculate() got = %v, want %v", got, tt.want)
			}
		})
	}
}
