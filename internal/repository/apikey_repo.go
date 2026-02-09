// Package repository provides data access for API keys.
// API keys are stored in Redis with the prefix "apikey:".
package repository

import (
	"context"
	"encoding/json"
	"errors"

	"throttlex/internal/domain"

	"github.com/redis/go-redis/v9"
)

const apikeyPrefix = "apikey:"

// APIKeyRepository defines the interface for API key storage.
type APIKeyRepository interface {
	Save(ctx context.Context, apiKey *domain.APIKey) error
	GetByKey(ctx context.Context, key string) (tenantID, role string, err error)
	Delete(ctx context.Context, key string) error
}

type redisAPIKeyRepo struct {
	client *redis.Client
}

// NewRedisAPIKeyRepository creates a new API key repository backed by Redis.
func NewRedisAPIKeyRepository(client *redis.Client) APIKeyRepository {
	return &redisAPIKeyRepo{client: client}
}

// Save stores an API key in Redis.
// The key is stored as "apikey:{key}" with the full APIKey struct as JSON value.
func (r *redisAPIKeyRepo) Save(ctx context.Context, apiKey *domain.APIKey) error {
	data, err := json.Marshal(apiKey)
	if err != nil {
		return err
	}
	return r.client.Set(ctx, apikeyPrefix+apiKey.Key, data, 0).Err()
}

// GetByKey retrieves the tenantID and role associated with an API key.
// Returns an error if the key does not exist or is malformed.
func (r *redisAPIKeyRepo) GetByKey(ctx context.Context, key string) (string, string, error) {
	data, err := r.client.Get(ctx, apikeyPrefix+key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", "", errors.New("api key not found")
		}
		return "", "", err
	}

	var apiKey domain.APIKey
	if err := json.Unmarshal([]byte(data), &apiKey); err != nil {
		return "", "", err
	}

	return apiKey.TenantID, apiKey.Role, nil
}

// Delete removes an API key from Redis.
func (r *redisAPIKeyRepo) Delete(ctx context.Context, key string) error {
	return r.client.Del(ctx, apikeyPrefix+key).Err()
}
