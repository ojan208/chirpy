package auth

import (
	"crypto/rand"
	"encoding/hex"
)

func MakeRefreshToken() (string, error) {
	randomBits := make([]byte, 32)
	rand.Read(randomBits)
	return hex.EncodeToString(randomBits), nil
}
