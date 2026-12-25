package auth

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"tutorhub/identity/internal/config"
	"tutorhub/identity/internal/user"
)

const (
	issuer   = "tutorhub-identity"
	audience = "tutorhub-api"
)

type Claims struct {
	Role      user.Role `json:"role"`
	SessionID uuid.UUID `json:"sid"`
	jwt.RegisteredClaims
}

type JWTManager struct {
	privateKey ed25519.PrivateKey
	publicKeys map[string]ed25519.PublicKey
	activeKID  string
	accessTTL  time.Duration
}

func NewJWTManager(cfg config.JWTConfig) (*JWTManager, error) {
	privateDER, err := base64.StdEncoding.DecodeString(cfg.PrivateKey)
	if err != nil {
		return nil, errors.New("invalid JWT private key encoding")
	}

	key, err := x509.ParsePKCS8PrivateKey(privateDER)
	if err != nil {
		return nil, errors.New("invalid JWT private key")
	}

	privateKey, ok := key.(ed25519.PrivateKey)
	if !ok {
		return nil, errors.New("expected Ed25519 private key")
	}

	publicKeys := make(map[string]ed25519.PublicKey)

	for _, entry := range strings.Split(cfg.VerifyKeys, ",") {
		kid, encoded, ok := strings.Cut(entry, ":")
		if !ok || kid == "" {
			return nil, errors.New("invalid JWT verification key format")
		}

		if _, exists := publicKeys[kid]; exists {
			return nil, errors.New("duplicate JWT key ID")
		}

		der, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			return nil, errors.New("invalid public key encoding")
		}

		parsed, err := x509.ParsePKIXPublicKey(der)
		if err != nil {
			return nil, errors.New("invalid JWT public key")
		}

		publicKey, ok := parsed.(ed25519.PublicKey)
		if !ok {
			return nil, errors.New("expected Ed25519 public key")
		}

		publicKeys[kid] = publicKey
	}

	activePublicKey, ok := publicKeys[cfg.ActiveKID]
	if !ok {
		return nil, errors.New("active JWT public key not found")
	}

	if !activePublicKey.Equal(privateKey.Public()) {
		return nil, errors.New("JWT key pair mismatch")
	}

	return &JWTManager{
		privateKey: privateKey,
		publicKeys: publicKeys,
		activeKID:  cfg.ActiveKID,
		accessTTL:  cfg.AccessTTL,
	}, nil
}

func (m *JWTManager) GenerateAccessToken(
	userID uuid.UUID,
	role user.Role,
	sessionID uuid.UUID,
) (string, error) {
	now := time.Now().UTC()

	claims := Claims{
		Role:      role,
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   userID.String(),
			Audience:  jwt.ClaimStrings{audience},
			ID:        uuid.NewString(),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.accessTTL)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims)

	token.Header["kid"] = m.activeKID

	signed, err := token.SignedString(m.privateKey)
	if err != nil {
		return "", fmt.Errorf("sign access token: %w", err)
	}

	return signed, nil
}

func (m *JWTManager) ParseAccessToken(raw string) (*Claims, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(
		raw,
		claims,
		func(token *jwt.Token) (any, error) {
			kid, ok := token.Header["kid"].(string)
			if !ok {
				return nil, errors.New("missing key ID")
			}

			key, exists := m.publicKeys[kid]
			if !exists {
				return nil, errors.New("unknown key ID")
			}

			return key, nil
		},
		jwt.WithValidMethods([]string{"EdDSA"}),
		jwt.WithIssuer(issuer),
		jwt.WithAudience(audience),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)

	if err != nil || !token.Valid {
		return nil, errors.New("invalid access token")
	}

	id, err := uuid.Parse(claims.Subject)
	if err != nil || id == uuid.Nil {
		return nil, errors.New("invalid token subject")
	}

	if claims.NotBefore == nil ||
		claims.IssuedAt == nil ||
		claims.ID == "" ||
		claims.SessionID == uuid.Nil {
		return nil, errors.New("missing token claims")
	}

	switch claims.Role {
	case user.RoleStudent, user.RoleTutor, user.RoleAdmin:
	default:
		return nil, errors.New("invalid token role")
	}

	return claims, nil
}

func (m *JWTManager) AccessTTL() time.Duration {
	return m.accessTTL
}
