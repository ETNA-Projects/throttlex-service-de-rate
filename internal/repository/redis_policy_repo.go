// Package repository provides data access for rate limiting policies.
// It uses Redis as the primary storage with an in-memory cache for performance.
package repository

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"throttlex/internal/domain"

	"github.com/redis/go-redis/v9"
)

const (
	policyPrefix = "policies:" // Redis key prefix for policy hashes
	globalField  = "_global_"  // Hash field for tenant-wide policies
	cacheTTL     = 2 * time.Second
	cacheCleanup = 30 * time.Second
)

// PolicyRepository defines the interface for policy storage.
type PolicyRepository interface {
	Save(ctx context.Context, policy *domain.Policy) error
	GetByTenant(ctx context.Context, tenantID string) ([]*domain.Policy, error)
	GetByTenantAndRoute(ctx context.Context, tenantID, route string) (*domain.Policy, error)
	Delete(ctx context.Context, tenantID, route string) error
	InvalidateCache(tenantID string)
}

// cacheEntry stores a policy with its expiration time.
type cacheEntry struct {
	policy    *domain.Policy
	expiresAt time.Time
}

// redisPolicyRepo implements PolicyRepository using Redis.
// It includes a local cache to reduce Redis round-trips on the hot path.
type redisPolicyRepo struct {
	client    *redis.Client
	cache     map[string]*cacheEntry
	cacheMu   sync.RWMutex
	keyBuffer sync.Pool // Reuses strings.Builder to avoid allocations
}

// NewRedisPolicyRepository creates a new repository with Redis backend.
func NewRedisPolicyRepository(client *redis.Client) PolicyRepository {
	repo := &redisPolicyRepo{
		client: client,
		cache:  make(map[string]*cacheEntry),
		keyBuffer: sync.Pool{
			New: func() interface{} {
				return &strings.Builder{}
			},
		},
	}
	go repo.cleanupLoop()
	return repo
}

// cleanupLoop removes expired cache entries every 30 seconds.
func (r *redisPolicyRepo) cleanupLoop() {
	ticker := time.NewTicker(cacheCleanup)
	defer ticker.Stop()
	for range ticker.C {
		r.cacheMu.Lock()
		now := time.Now()
		for key, entry := range r.cache {
			if now.After(entry.expiresAt) {
				delete(r.cache, key)
			}
		}
		r.cacheMu.Unlock()
	}
}

// buildHashKey creates a Redis key like "policies:tenant-123".
// Uses sync.Pool to avoid memory allocations.
func (r *redisPolicyRepo) buildHashKey(tenantID string) string {
	sb := r.keyBuffer.Get().(*strings.Builder)
	sb.Reset()
	sb.WriteString(policyPrefix)
	sb.WriteString(tenantID)
	key := sb.String()
	r.keyBuffer.Put(sb)
	return key
}

// buildCacheKey creates a cache key like "tenant-123:/api/users".
func (r *redisPolicyRepo) buildCacheKey(tenantID, route string) string {
	sb := r.keyBuffer.Get().(*strings.Builder)
	sb.Reset()
	sb.WriteString(tenantID)
	sb.WriteByte(':')
	sb.WriteString(route)
	key := sb.String()
	r.keyBuffer.Put(sb)
	return key
}

// Save stores a policy in Redis using a Hash structure.
// Each tenant has one hash, with fields for each route (or "_global_").
func (r *redisPolicyRepo) Save(ctx context.Context, policy *domain.Policy) error {
	hashKey := r.buildHashKey(policy.TenantID)
	field := r.getRouteField(policy.Route)

	data, err := json.Marshal(policy)
	if err != nil {
		return err
	}

	// Pipeline: HSET + optional EXPIRE in one round-trip
	pipe := r.client.Pipeline()
	pipe.HSet(ctx, hashKey, field, data)
	if policy.TTLSeconds != nil && *policy.TTLSeconds > 0 {
		pipe.Expire(ctx, hashKey, time.Duration(*policy.TTLSeconds)*time.Second)
	}
	if _, err = pipe.Exec(ctx); err != nil {
		return err
	}

	r.InvalidateCache(policy.TenantID)
	return nil
}

// GetByTenant returns all policies for a tenant.
func (r *redisPolicyRepo) GetByTenant(ctx context.Context, tenantID string) ([]*domain.Policy, error) {
	result, err := r.client.HGetAll(ctx, r.buildHashKey(tenantID)).Result()
	if err != nil {
		return nil, err
	}

	policies := make([]*domain.Policy, 0, len(result))
	for _, data := range result {
		policy := &domain.Policy{}
		if err := json.Unmarshal([]byte(data), policy); err != nil {
			continue // Skip malformed entries
		}
		policies = append(policies, policy)
	}
	return policies, nil
}

// GetByTenantAndRoute returns the policy for a specific tenant and route.
// It first checks the local cache, then Redis.
// If no route-specific policy exists, it falls back to the global policy.
func (r *redisPolicyRepo) GetByTenantAndRoute(ctx context.Context, tenantID, route string) (*domain.Policy, error) {
	// Check local cache first (avoids Redis round-trip)
	cacheKey := r.buildCacheKey(tenantID, route)
	if policy := r.getFromCache(cacheKey); policy != nil {
		return policy, nil
	}

	globalCacheKey := r.buildCacheKey(tenantID, globalField)
	hashKey := r.buildHashKey(tenantID)

	// Fetch both route and global in one round-trip
	pipe := r.client.Pipeline()
	routeCmd := pipe.HGet(ctx, hashKey, route)
	globalCmd := pipe.HGet(ctx, hashKey, globalField)
	pipe.Exec(ctx)

	// Try route-specific first, fallback to global
	data, err := routeCmd.Result()
	if err == redis.Nil {
		data, err = globalCmd.Result()
		if err == redis.Nil {
			return nil, nil // No policy found
		}
		cacheKey = globalCacheKey
	}
	if err != nil {
		return nil, err
	}

	policy := &domain.Policy{}
	if err := json.Unmarshal([]byte(data), policy); err != nil {
		return nil, err
	}

	r.setCache(cacheKey, policy)
	return policy, nil
}

func (r *redisPolicyRepo) getFromCache(key string) *domain.Policy {
	r.cacheMu.RLock()
	entry, ok := r.cache[key]
	r.cacheMu.RUnlock()
	if !ok || time.Now().After(entry.expiresAt) {
		return nil
	}
	return entry.policy
}

func (r *redisPolicyRepo) setCache(key string, policy *domain.Policy) {
	r.cacheMu.Lock()
	r.cache[key] = &cacheEntry{policy: policy, expiresAt: time.Now().Add(cacheTTL)}
	r.cacheMu.Unlock()
}

// InvalidateCache removes all cached entries for a tenant.
// Called after policy updates to ensure consistency.
func (r *redisPolicyRepo) InvalidateCache(tenantID string) {
	r.cacheMu.Lock()
	prefix := tenantID + ":"
	for key := range r.cache {
		if strings.HasPrefix(key, prefix) {
			delete(r.cache, key)
		}
	}
	r.cacheMu.Unlock()
}

// getRouteField returns the hash field name for a route.
// Returns "_global_" for tenant-wide policies (when route is nil or empty).
func (r *redisPolicyRepo) getRouteField(route *string) string {
	if route != nil && *route != "" {
		return *route
	}
	return globalField
}

// Delete removes a specific policy.
func (r *redisPolicyRepo) Delete(ctx context.Context, tenantID, route string) error {
	hashKey := r.buildHashKey(tenantID)
	// If route is empty, delete the global policy
	field := route
	if field == "" {
		field = globalField
	}

	if err := r.client.HDel(ctx, hashKey, field).Err(); err != nil {
		return err
	}
	r.InvalidateCache(tenantID)
	return nil
}
