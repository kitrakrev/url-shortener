package hash

import (
	"strings"
)

const base62Chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
const base = 62

// Encode converts an integer ID to a base62 string
func Encode(id uint64) string {
	if id == 0 {
		return string(base62Chars[0])
	}

	var result strings.Builder
	for id > 0 {
		result.WriteByte(base62Chars[id%base])
		id /= base
	}

	// Reverse the string
	s := result.String()
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// Decode converts a base62 string back to an integer ID
func Decode(s string) uint64 {
	var id uint64
	for _, c := range s {
		id = id*base + uint64(strings.IndexByte(base62Chars, byte(c)))
	}
	return id
}

// GenerateShortURL creates a short URL code from an ID
func GenerateShortURL(id uint64) string {
	return Encode(id)
}
