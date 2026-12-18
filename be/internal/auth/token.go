package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"time"
)

var ErrInvalidToken = errors.New("invalid token")

type Signer struct {
	secret []byte
	ttl    time.Duration
}

func NewSigner(secret []byte, ttl time.Duration) *Signer {
	return &Signer{secret: secret, ttl: ttl}
}

func (s *Signer) Issue() (string, time.Time) {
	expiresAt := time.Now().Add(s.ttl).UTC().Truncate(time.Second)
	payload := strconv.FormatInt(expiresAt.Unix(), 10)
	return payload + "." + s.sign(payload), expiresAt
}

func (s *Signer) Verify(token string) error {
	payload, sig, ok := strings.Cut(token, ".")
	if !ok || !hmac.Equal([]byte(sig), []byte(s.sign(payload))) {
		return ErrInvalidToken
	}
	expiresAt, err := strconv.ParseInt(payload, 10, 64)
	if err != nil || time.Now().Unix() >= expiresAt {
		return ErrInvalidToken
	}
	return nil
}

func (s *Signer) sign(payload string) string {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
