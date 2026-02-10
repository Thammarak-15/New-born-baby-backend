package token

import (
	"crypto/rand"
	"encoding/hex"
)

func GenToken(number int) (string, error) {
	b := make([]byte, number)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
