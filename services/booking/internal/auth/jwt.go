package auth

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"tutorhub/booking/internal/config"
)

const (
	issuer   = "tutorhub-identity"
	audience = "tutorhub-api"
)

type Role string

const (
	RoleStudent Role = "STUDENT"
	RoleTutor   Role = "TUTOR"
	RoleAdmin   Role = "ADMIN"
)

type Claims struct {
	Role      Role      `json:"role"`
	SessionID uuid.UUID `json:"sid"`

	jwt.RegisteredClaims
}

type Verifier struct {
	publicKeys map[string]ed25519.PublicKey
}

func NewVerifier(cfg config.JWTConfig) (*Verifier, error) {
	publicKeys := make(map[string]ed25519.PublicKey)

	for _, entry := range strings.Split(cfg.VerifyKeys, ",") {
		kid, encoded, ok := strings.Cut(entry, ":")

		if !ok || kid == "" || encoded == "" {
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

	return &Verifier{
		publicKeys: publicKeys,
	}, nil
}

func (v *Verifier) ParseAccessToken(raw string) (*Claims, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(
		raw,
		claims,
		func(token *jwt.Token) (any, error) {
			kid, ok := token.Header["kid"].(string)
			if !ok || kid == "" {
				return nil, errors.New("missing key ID")
			}

			key, exists := v.publicKeys[kid]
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
	case RoleStudent, RoleTutor, RoleAdmin:
	default:
		return nil, errors.New("invalid token role")
	}

	return claims, nil
}
