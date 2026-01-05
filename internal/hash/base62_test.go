package hash

import (
	"testing"
)

func TestEncode(t *testing.T) {
	tests := []struct {
		name     string
		input    uint64
		expected string
	}{
		{"zero", 0, "0"},
		{"one", 1, "1"},
		{"ten", 10, "A"},
		{"sixty-one", 61, "z"},
		{"sixty-two", 62, "10"},
		{"large number", 123456789, "8M0kX"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Encode(tt.input)
			if result != tt.expected {
				t.Errorf("Encode(%d) = %s, want %s", tt.input, result, tt.expected)
			}
		})
	}
}

func TestDecode(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected uint64
	}{
		{"zero", "0", 0},
		{"one", "1", 1},
		{"ten", "A", 10},
		{"sixty-one", "z", 61},
		{"sixty-two", "10", 62},
		{"large number", "8M0kX", 123456789},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Decode(tt.input)
			if result != tt.expected {
				t.Errorf("Decode(%s) = %d, want %d", tt.input, result, tt.expected)
			}
		})
	}
}

func TestEncodeDecodeRoundTrip(t *testing.T) {
	tests := []uint64{0, 1, 10, 100, 1000, 10000, 1000000, 999999999}

	for _, input := range tests {
		encoded := Encode(input)
		decoded := Decode(encoded)

		if decoded != input {
			t.Errorf("Round trip failed: %d -> %s -> %d", input, encoded, decoded)
		}
	}
}

func TestGenerateShortURL(t *testing.T) {
	// Test that GenerateShortURL returns valid base62 strings
	for i := uint64(1); i <= 100; i++ {
		shortURL := GenerateShortURL(i)
		if shortURL == "" {
			t.Errorf("GenerateShortURL(%d) returned empty string", i)
		}
		// Verify it can be decoded back
		decoded := Decode(shortURL)
		if decoded != i {
			t.Errorf("Decode(GenerateShortURL(%d)) = %d, want %d", i, decoded, i)
		}
	}
}

func BenchmarkEncode(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Encode(uint64(i))
	}
}

func BenchmarkDecode(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Decode(Encode(uint64(i)))
	}
}