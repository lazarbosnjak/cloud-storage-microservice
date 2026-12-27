package file

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"file-service/internal/domain/models"
)

type GrantClaims struct {
	Version     int       `json:"v"`
	JTI         string    `json:"jti"`
	OwnerID     string    `json:"owner_id"`
	ParentID    string    `json:"parent_id"`
	Name        string    `json:"name"`
	ContentType string    `json:"content_type"`
	Size        uint64    `json:"size"`
	StorageKey  string    `json:"storage_key"`
	IssuedAt    time.Time `json:"iat"`
	ExpiresAt   time.Time `json:"exp"`
}

type GrantSigner struct {
	secret []byte
}

func NewGrantSigner(secret string) (*GrantSigner, error) {
	if len(secret) < 32 {
		return nil, fmt.Errorf("grant signing secret must contain at least 32 characters")
	}
	return &GrantSigner{secret: []byte(secret)}, nil
}

func (s *GrantSigner) Sign(claims GrantClaims) (string, error) {
	if claims.JTI == "" || claims.OwnerID == "" || claims.StorageKey == "" || claims.ExpiresAt.IsZero() {
		return "", fmt.Errorf("grant claims are incomplete")
	}

	payload, err := json.Marshal(claims)
	if err != nil {
		return "", fmt.Errorf("marshal grant claims: %w", err)
	}

	mac := hmac.New(sha256.New, s.secret)
	_, _ = mac.Write(payload)
	signature := mac.Sum(nil)

	return base64.RawURLEncoding.EncodeToString(payload) + "." +
		base64.RawURLEncoding.EncodeToString(signature), nil
}

func (s *GrantSigner) Verify(token string) (*GrantClaims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return nil, models.ErrInvalidGrant
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, models.ErrInvalidGrant
	}

	signature, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, models.ErrInvalidGrant
	}

	mac := hmac.New(sha256.New, s.secret)
	_, _ = mac.Write(payload)
	if !hmac.Equal(signature, mac.Sum(nil)) {
		return nil, models.ErrInvalidGrant
	}

	var claims GrantClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, models.ErrInvalidGrant
	}

	if claims.Version != 1 || claims.JTI == "" || claims.OwnerID == "" || claims.StorageKey == "" || claims.ExpiresAt.IsZero() {
		return nil, models.ErrInvalidGrant
	}

	if time.Now().UTC().After(claims.ExpiresAt) {
		return nil, models.ErrGrantExpired
	}

	return &claims, nil
}
