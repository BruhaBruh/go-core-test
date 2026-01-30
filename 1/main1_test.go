package main

import (
	"encoding/hex"
	"testing"
)

func TestHash(t *testing.T) {
	tests := []struct {
		name     string
		value    string
		salt     string
		expected string
	}{
		{
			name:     "пустые input'ы",
			value:    "",
			salt:     "",
			expected: "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		},
		{
			name:     "пустая соль",
			value:    "test-data",
			salt:     "",
			expected: "a186000422feab857329c684e9fe91412b1a5db084100b37a98cfc95b62aa867",
		},
		{
			name:     "пустые данные",
			value:    "",
			salt:     "test-data",
			expected: "a186000422feab857329c684e9fe91412b1a5db084100b37a98cfc95b62aa867",
		},
		{
			name:     "с четным количеством рун",
			value:    "test",
			salt:     "test-data",
			expected: "895d3bde4aabc47da80b2ced28baea125eb8baee6074f73d26abdecfb60035b7",
		},
		{
			name:     "с нечетным количеством рун",
			value:    "testing",
			salt:     "test-data",
			expected: "353685a6dc996959c1c94f40b4cf8d9553dd2be3e1adf1c5c04dbdb571a90622",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runes := []rune(tt.value)
			hashed := hash(runes, tt.salt)
			hashedAsHexString := hex.EncodeToString(hashed[:])
			if tt.expected != hashedAsHexString {
				t.Errorf("hash not equals. Expected %s got %s", tt.expected, hashedAsHexString)
			}
		})
	}
}
