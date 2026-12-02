package datastore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/mitchell.blanchard/secret-relay/internal/secret"
	"github.com/redis/go-redis/v9"
)

type Redis struct {
	client *redis.Client
}

type secretKey struct {
	Iv     string `json:"key"`
	Cipher string `json:"cipher"`
}

func NewRedis(ctx context.Context, addr string, pass string) (*Redis, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: pass,
		DB:       0,
	})

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		return nil, fmt.Errorf("connecting to redis: %w", err)
	}

	return &Redis{client: client}, nil
}

func (r *Redis) Save(ctx context.Context, s secret.Secret) error {
	val, _ := json.Marshal(secretKey{
		Iv:     s.Iv,
		Cipher: s.Cipher,
	})

	if err := r.client.Set(ctx, s.Id, val, s.TTL).Err(); err != nil {
		return fmt.Errorf("saving secret: %w", err)
	}
	return nil
}

func (r *Redis) Take(ctx context.Context, id string) (secret.Secret, error) {
	e, err := r.client.GetDel(ctx, id).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return secret.Secret{}, secret.ErrNotFound
		}
		return secret.Secret{}, fmt.Errorf("taking secret: %w", err)
	}

	sec := secretKey{}
	json.Unmarshal([]byte(e), &sec)
	return secret.Secret{Iv: sec.Iv, Cipher: sec.Cipher}, nil
}

func (r *Redis) Close() {
	r.client.Close()
}
