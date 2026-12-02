package session

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

func GenerateSessionID() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return " ", fmt.Errorf("generate session ID: %w", err)

	}
	return hex.EncodeToString(bytes), nil
}
