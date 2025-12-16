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
	policyPrefix  = "policies:"
	globalField   = "_global_"
	cacheTTL      = 5 * time.Second // Short TTL for policy cache
	cacheCleanup  = 30 * time.Second
)

// PolicyRepository defines the interface for policy storage operations
type PolicyRepository interface {
	Save(ctx context.Context, policy *domain.Policy) error
	GetByTenant(ctx context.Context, tenantID string) ([]*domain.Policy, error)
	GetByTenantAndRoute(ctx context.Context, tenantID, route string) (*domain.Policy, error)
	InvalidateCache(tenantID string)
}

// cacheEntry holds a cached policy with expiration
type cacheEntry struct {
	policy    *domain.Policy
	expiresAt time.Time
}

type redisPolicyRepo struct {
	client *redis.Client
	// Local cache to avoid Redis RTT on hot path
	cache     map[string]*cacheEntry
	cacheMu   sync.RWMutex
	keyBuffer sync.Pool // Reusable string builders
}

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

	// Start cache cleanup goroutine
	go repo.cleanupLoop()

	return repo
}

// cleanupLoop removes expired cache entries periodically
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

// buildHashKey builds the Redis hash key without fmt.Sprintf allocation
func (r *redisPolicyRepo) buildHashKey(tenantID string) string {
	sb := r.keyBuffer.Get().(*strings.Builder)
	sb.Reset()
	sb.WriteString(policyPrefix)
	sb.WriteString(tenantID)
	key := sb.String()
	r.keyBuffer.Put(sb)
	return key
}

// buildCacheKey builds a cache key for tenant+route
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

// Save stores a policy in Redis using a Hash structure
func (r *redisPolicyRepo) Save(ctx context.Context, policy *domain.Policy) error {
	hashKey := r.buildHashKey(policy.TenantID)
	field := r.getRouteField(policy.Route)

	data, err := json.Marshal(policy)
	if err != nil {
		return err
	}

	// Use pipeline for atomic HSET + optional EXPIRE (1 RTT)
	pipe := r.client.Pipeline()
	pipe.HSet(ctx, hashKey, field, data)

	if policy.TTLSeconds != nil && *policy.TTLSeconds > 0 {
		ttl := time.Duration(*policy.TTLSeconds) * time.Second
		pipe.Expire(ctx, hashKey, ttl)
	}

	_, err = pipe.Exec(ctx)
	if err != nil {
		return err
	}

	// Invalidate cache after write
	r.InvalidateCache(policy.TenantID)

	return nil
}

// GetByTenant retrieves all policies for a tenant
func (r *redisPolicyRepo) GetByTenant(ctx context.Context, tenantID string) ([]*domain.Policy, error) {
	hashKey := r.buildHashKey(tenantID)

	result, err := r.client.HGetAll(ctx, hashKey).Result()
	if err != nil {
		return nil, err
	}

	// Pre-allocate with exact capacity
	policies := make([]*domain.Policy, 0, len(result))
	for _, data := range result {
		policy := &domain.Policy{} // Allocate directly as pointer
		if err := json.Unmarshal([]byte(data), policy); err != nil {
			continue
		}
		policies = append(policies, policy)
	}

	return policies, nil
}

// GetByTenantAndRoute retrieves a specific policy with local cache and Redis pipeline
func (r *redisPolicyRepo) GetByTenantAndRoute(ctx context.Context, tenantID, route string) (*domain.Policy, error) {
	// Check local cache first (no Redis RTT)
	cacheKey := r.buildCacheKey(tenantID, route)
	if policy := r.getFromCache(cacheKey); policy != nil {
		return policy, nil
	}

	// Also check global cache key
	globalCacheKey := r.buildCacheKey(tenantID, globalField)

	hashKey := r.buildHashKey(tenantID)

	// Use pipeline to fetch both route and global in 1 RTT
	pipe := r.client.Pipeline()
	routeCmd := pipe.HGet(ctx, hashKey, route)
	globalCmd := pipe.HGet(ctx, hashKey, globalField)
	pipe.Exec(ctx) // Ignore pipeline error, check individual commands

	// Try route-specific first
	data, err := routeCmd.Result()
	if err == redis.Nil {
		// Fallback to global
		data, err = globalCmd.Result()
		if err == redis.Nil {
			return nil, nil
		}
		cacheKey = globalCacheKey // Cache under global key
	}
	if err != nil {
		return nil, err
	}

	policy := &domain.Policy{}
	if err := json.Unmarshal([]byte(data), policy); err != nil {
		return nil, err
	}

	// Store in local cache
	r.setCache(cacheKey, policy)

	return policy, nil
}

// getFromCache returns cached policy if not expired
func (r *redisPolicyRepo) getFromCache(key string) *domain.Policy {
	r.cacheMu.RLock()
	entry, ok := r.cache[key]
	r.cacheMu.RUnlock()

	if !ok {
		return nil
	}

	if time.Now().After(entry.expiresAt) {
		return nil // Expired
	}

	return entry.policy
}

// setCache stores policy in local cache
func (r *redisPolicyRepo) setCache(key string, policy *domain.Policy) {
	r.cacheMu.Lock()
	r.cache[key] = &cacheEntry{
		policy:    policy,
		expiresAt: time.Now().Add(cacheTTL),
	}
	r.cacheMu.Unlock()
}

// InvalidateCache removes all cached entries for a tenant
func (r *redisPolicyRepo) InvalidateCache(tenantID string) {
	r.cacheMu.Lock()
	prefix := tenantID + ":"
	for key := range r.cache {
		if len(key) >= len(prefix) && key[:len(prefix)] == prefix {
			delete(r.cache, key)
		}
	}
	r.cacheMu.Unlock()
}

// getRouteField returns the hash field name for a route
func (r *redisPolicyRepo) getRouteField(route *string) string {
	if route != nil && *route != "" {
		return *route
	}
	return globalField
}
