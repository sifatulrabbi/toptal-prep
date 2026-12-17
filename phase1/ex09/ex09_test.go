package ex09

import (
	"errors"
	"testing"
)

func TestParseAmount(t *testing.T) {
	testCases := []struct {
		input   string
		want    int64
		wantErr error
	}{
		{"12.50", 1250, nil},
		{"12.5", 1250, nil},
		{"12", 1200, nil},
		{"12.", 0, ErrInvalid},
		{" 7.05", 705, nil},
		{"$1,200.00", 120000, nil},
		{"-3.20", -320, nil},
		{"-$0.99", -99, nil},
		{"0", 0, nil},
		{"0.50", 50, nil},
		{"1000000.01", 100000001, nil},
		{"", 0, ErrEmpty},
		{"   ", 0, ErrEmpty},
		{"abc", 0, ErrInvalid},
		{".50", 0, ErrInvalid},
		{"12#05", 0, ErrInvalid},
		{"1.234", 0, ErrInvalid},
		{"12.5.0", 0, ErrInvalid},
		{"$", 0, ErrInvalid},
		{"$-5.00", 0, ErrInvalid},
		{"1e3", 0, ErrInvalid},
	}
	// WARN: float trap: int64(f*100) with f = 0.29 gives 28

	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			got, err := parseAmount(tc.input)
			if got != tc.want {
				t.Fatalf("parseAmount(%q) = %d | want %d", tc.input, got, tc.want)
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("parseAmount(%q) err=%v | want %v", tc.input, err, tc.wantErr)
			}
		})
	}
}
