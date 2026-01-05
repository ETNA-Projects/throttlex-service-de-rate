// Package service implements the core rate limiting logic.
// It supports two algorithms: Fixed Window and Token Bucket.
// All Redis operations use Lua scripts to ensure atomicity.
package service

import (
	"context"
	"strconv"
	"strings"
	"sync"
	"time"

	"throttlex/internal/domain"
	"throttlex/internal/repository"

	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// luaFixedWindow atomically increments a counter and sets expiration.
// This runs as a single Redis command, preventing race conditions.
const luaFixedWindow = `
local current = redis.call('INCR', KEYS[1])
if current == 1 then
    redis.call('EXPIRE', KEYS[1], ARGV[1])
end
return current
`

// luaTokenBucket implements the token bucket algorithm atomically.
// KEYS[1] = bucket key, ARGV[1-4] = capacity, refill_rate, timestamp, tokens_to_consume
// Returns: {allowed (0/1), remaining_tokens}
const luaTokenBucket = `
local key = KEYS[1]
local capacity = tonumber(ARGV[1])
local refill_rate = tonumber(ARGV[2])
local now = tonumber(ARGV[3])
local requested = tonumber(ARGV[4])

local bucket = redis.call('HMGET', key, 'tokens', 'last_refill')
local tokens = tonumber(bucket[1])
local last_refill = tonumber(bucket[2])

if tokens == nil then
    tokens = capacity
    last_refill = now
end

local elapsed = now - last_refill
local refill = elapsed * refill_rate
tokens = math.min(capacity, tokens + refill)

local allowed = 0
if tokens >= requested then
    tokens = tokens - requested
    allowed = 1
end

redis.call('HMSET', key, 'tokens', tokens, 'last_refill', now)
redis.call('EXPIRE', key, 3600)

return {allowed, math.floor(tokens)}
`

const counterPrefix = "rl:" // Fixed Window counter key prefix
const bucketPrefix = "tb:"  // Token Bucket key prefix

// RateLimiterService defines the rate limiting operations.
type RateLimiterService interface {
	CreatePolicy(ctx context.Context, policy *domain.Policy) error
	GetPolicies(ctx context.Context, tenantID string) ([]*domain.Policy, error)
	DeletePolicy(ctx context.Context, tenantID, route string) error
	Evaluate(ctx context.Context, req *domain.EvaluateRequest) (*domain.RateLimitResult, error)
}

type rateLimiterService struct {
	policyRepo        repository.PolicyRepository
	redisClient       *redis.Client
	failOpen          bool // If true, allow requests when Redis is down
	fixedWindowScript *redis.Script
	tokenBucketScript *redis.Script
	keyBuffer         sync.Pool
}

// failOpenResultInstance is reused to avoid allocations when Redis fails.
var failOpenResultInstance = &domain.RateLimitResult{
	Allow: true, Remaining: -1, Limit: 0, ResetAt: 0,
}

// NewRateLimiterService creates a new rate limiter with fail-open mode enabled.
func NewRateLimiterService(policyRepo repository.PolicyRepository, redisClient *redis.Client) RateLimiterService {
	return &rateLimiterService{
		policyRepo:        policyRepo,
		redisClient:       redisClient,
		failOpen:          true,
		fixedWindowScript: redis.NewScript(luaFixedWindow),
		tokenBucketScript: redis.NewScript(luaTokenBucket),
		keyBuffer: sync.Pool{
			New: func() interface{} {
				b := &strings.Builder{}
				b.Grow(64) // Pre-allocate for typical key size
				return b
			},
		},
	}
}

// CreatePolicy stores a new rate limiting policy.
func (s *rateLimiterService) CreatePolicy(ctx context.Context, policy *domain.Policy) error {
	return s.policyRepo.Save(ctx, policy)
}

// GetPolicies returns all policies for a tenant.
func (s *rateLimiterService) GetPolicies(ctx context.Context, tenantID string) ([]*domain.Policy, error) {
	return s.policyRepo.GetByTenant(ctx, tenantID)
}

// DeletePolicy removes a specific policy.
func (s *rateLimiterService) DeletePolicy(ctx context.Context, tenantID, route string) error {
	return s.policyRepo.Delete(ctx, tenantID, route)
}

// Evaluate checks if a request should be allowed based on rate limits.
// Returns immediately with Allow=true if no policy exists (fail-open).
func (s *rateLimiterService) Evaluate(ctx context.Context, req *domain.EvaluateRequest) (*domain.RateLimitResult, error) {
	policy, err := s.policyRepo.GetByTenantAndRoute(ctx, req.TenantID, req.Route)
	if err != nil {
		if log.Logger.GetLevel() <= zerolog.ErrorLevel {
			log.Error().Err(err).Str("tenantId", req.TenantID).Msg("failed to get policy")
		}
		if s.failOpen {
			return failOpenResultInstance, nil
		}
		return nil, err
	}

	// No policy = no rate limiting
	if policy == nil {
		if log.Logger.GetLevel() <= zerolog.DebugLevel {
			log.Debug().Str("tenantId", req.TenantID).Str("route", req.Route).Msg("no policy found")
		}
		return &domain.RateLimitResult{Allow: true, Remaining: -1, Limit: 0, ResetAt: 0}, nil
	}

	// Route to the appropriate algorithm
	var result *domain.RateLimitResult
	switch policy.Algorithm {
	case "TOKEN_BUCKET":
		result, err = s.evaluateTokenBucket(ctx, req.TenantID, req.Route, policy)
	default:
		result, err = s.evaluateFixedWindow(ctx, req.TenantID, req.Route, policy)
	}

	if err != nil {
		if log.Logger.GetLevel() <= zerolog.ErrorLevel {
			log.Error().Err(err).Str("tenantId", req.TenantID).Str("algorithm", policy.Algorithm).Msg("redis error")
		}
		if s.failOpen {
			return failOpenResultInstance, nil
		}
		return nil, err
	}

	if log.Logger.GetLevel() <= zerolog.DebugLevel {
		log.Debug().
			Str("tenantId", req.TenantID).
			Str("algorithm", policy.Algorithm).
			Bool("allow", result.Allow).
			Int("remaining", result.Remaining).
			Msg("evaluated")
	}

	return result, nil
}

// buildKey creates a Redis key without using fmt.Sprintf (faster, no allocations).
func (s *rateLimiterService) buildKey(prefix, tenantID, route string, suffix int64) string {
	sb := s.keyBuffer.Get().(*strings.Builder)
	sb.Reset()
	sb.WriteString(prefix)
	sb.WriteString(tenantID)
	sb.WriteByte(':')
	sb.WriteString(route)
	if suffix >= 0 {
		sb.WriteByte(':')
		sb.WriteString(strconv.FormatInt(suffix, 10))
	}
	key := sb.String()
	s.keyBuffer.Put(sb)
	return key
}

// evaluateFixedWindow implements the Fixed Window algorithm.
// Requests are counted in fixed time windows (e.g., 60-second intervals).
func (s *rateLimiterService) evaluateFixedWindow(ctx context.Context, tenantID, route string, policy *domain.Policy) (*domain.RateLimitResult, error) {
	now := time.Now().Unix()
	windowSeconds := int64(policy.WindowSeconds)
	window := now / windowSeconds // Window number (e.g., minute 12345)

	key := s.buildKey(counterPrefix, tenantID, route, window)

	count, err := s.fixedWindowScript.Run(ctx, s.redisClient, []string{key}, policy.WindowSeconds).Int64()
	if err != nil {
		return nil, err
	}

	limit := int64(policy.Limit)
	resetAt := (window + 1) * windowSeconds

	remaining := int(limit - count)
	if remaining < 0 {
		remaining = 0
	}

	return &domain.RateLimitResult{
		Allow:     count <= limit,
		Remaining: remaining,
		Limit:     policy.Limit,
		ResetAt:   resetAt,
	}, nil
}

// evaluateTokenBucket implements the Token Bucket algorithm.
// Allows bursts up to Burst tokens, then refills at Limit/WindowSeconds per second.
func (s *rateLimiterService) evaluateTokenBucket(ctx context.Context, tenantID, route string, policy *domain.Policy) (*domain.RateLimitResult, error) {
	now := time.Now().Unix()
	key := s.buildKey(bucketPrefix, tenantID, route, -1)

	// Bucket capacity = Burst (or Limit if Burst not set)
	capacity := policy.Burst
	if capacity <= 0 {
		capacity = policy.Limit
	}

	// Tokens added per second
	refillRate := float64(policy.Limit) / float64(policy.WindowSeconds)

	result, err := s.tokenBucketScript.Run(ctx, s.redisClient, []string{key},
		capacity, refillRate, now, 1,
	).Slice()
	if err != nil {
		return nil, err
	}

	allowed := result[0].(int64) == 1
	remaining := int(result[1].(int64))

	// Estimate when the next token will be available
	resetAt := now
	if !allowed && refillRate > 0 {
		resetAt = now + int64(1.0/refillRate) + 1
	}

	return &domain.RateLimitResult{
		Allow:     allowed,
		Remaining: remaining,
		Limit:     capacity,
		ResetAt:   resetAt,
	}, nil
}
