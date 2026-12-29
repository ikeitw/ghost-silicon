package lifecycle

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

// NewSessionID returns a fresh directory identifier or fails before any
// session data can be written to a shared fallback location.
func NewSessionID() (string, error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", fmt.Errorf("generate session ID: %w", err)
	}
	return hex.EncodeToString(id[:]), nil
}
