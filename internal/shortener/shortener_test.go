package shortener

import (
	"testing"
)

func TestEncode(t *testing.T) {
	tests := []struct {
		name     string
		input    uint64
		expected string
	}{
		{"Zero Value", 0, "0"},
		{"Single Digit Low", 5, "5"},
		{"Single Digit High", 61, "Z"},
		{"Two Digits Start", 62, "10"},
		{"Famous Number", 1337, "lz"},
		{"Max Uint64", 18446744073709551615, "lYGhA16ahyf"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Encode(tt.input)
			if got != tt.expected {
				t.Errorf("Encode(%d) = %v, want %v", tt.input, got, tt.expected)
			}
		})
	}
}

func TestDecode(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expected    uint64
		expectedErr bool
	}{
		{"Zero Value", "0", 0, false},
		{"Single Digit", "Z", 61, false},
		{"Two Digits", "10", 62, false},
		{"Large Number", "lb", 1313, false},
		{"Invalid Character", "abc-123", 0, true},
		{"Empty String", "", 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Decode(tt.input)

			if (err != nil) != tt.expectedErr {
				t.Errorf("Decode(%s) error = %v, expectedErr %v", tt.input, err, tt.expectedErr)
				return
			}

			if got != tt.expected {
				t.Errorf("Decode(%s) = %d, want %d", tt.input, got, tt.expected)
			}
		})
	}
}

func BenchmarkEncode(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Encode(18446744073709551615)
	}
}
