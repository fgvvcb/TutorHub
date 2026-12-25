package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
)

const refreshTokenLength = 32

func (m *JWTManager) GenerateRefreshToken() (string, []byte, error) {
	token := make([]byte, refreshTokenLength)

	if _, err := rand.Read(token); err != nil {
		return "", nil, fmt.Errorf("generate refresh token: %w", err)
	}

	raw := base64.RawURLEncoding.EncodeToString(token)

	return raw, m.HashRefreshToken(raw), nil
}

func (m *JWTManager) HashRefreshToken(token string) []byte {
	hash := sha256.Sum256([]byte(token))

	return hash[:]
}
