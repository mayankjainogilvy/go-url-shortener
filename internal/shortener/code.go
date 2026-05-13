package shortener

import (
	"crypto/rand"
	"encoding/base64"
)

// GenerateCode returns a URL-safe random short code of approximately the
// requested length. Length must be > 0.
func GenerateCode(length int) (string, error) {
	if length <= 0 {
		return "", ErrInvalidLength
	}
	// 3 random bytes ≈ 4 base64 chars, so size up before truncating.
	raw := make([]byte, length)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	encoded := base64.RawURLEncoding.EncodeToString(raw)
	if len(encoded) > length {
		encoded = encoded[:length]
	}
	return encoded, nil
}
