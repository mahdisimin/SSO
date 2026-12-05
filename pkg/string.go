package pkg

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
)

func GenerateSecureString() (string, error) {
	// Create a byte slice of 16 bytes
	bytes := make([]byte, 16)

	// Fill the slice with cryptographically secure random bytes
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	// Convert the 16 bytes to a 32-character hex string
	return hex.EncodeToString(bytes), nil
}

func NormalizeString(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}
