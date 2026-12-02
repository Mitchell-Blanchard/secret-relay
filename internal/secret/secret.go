package secret

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type Secret struct {
	Id     string
	Iv     string
	Cipher string
	TTL    time.Duration
}

var (
	ErrNotFound   = errors.New("secret not found")
	ErrEmptyValue = errors.New("secret value is empty")
	ErrInvalidTTL = errors.New("ttl must be between 1 minute and 7 days")
)

const (
	minTTL = time.Minute
	maxTTL = 7 * 24 * time.Hour
)

func New(cipher string, iv string, ttl time.Duration) (Secret, error) {
	if cipher == "" {
		return Secret{}, ErrEmptyValue
	}
	if ttl < minTTL || ttl > maxTTL {
		return Secret{}, ErrInvalidTTL
	}

	return Secret{
		Id:     uuid.NewString(),
		Iv:     iv,
		Cipher: cipher,
		TTL:    ttl,
	}, nil
}
