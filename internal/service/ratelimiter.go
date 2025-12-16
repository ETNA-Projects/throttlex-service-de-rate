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

// Lua script for atomic increment with TTL (prevents race condition)
const luaIncrWithExpire = `
local current = redis.call('INCR', KEYS[1])
if current == 1 then
    redis.call('EXPIRE', KEYS[1], ARGV[1])
end
return current
`

const counterPrefix = "rl:"

type RateLimiterService interface {
	CreatePolicy(ctx context.Context, policy *domain.Policy) error
	GetPolicies(ctx context.Context, tenantID string) ([]*domain.Policy, error)
	Evaluate(ctx context.Context, req *domain.EvaluateRequest) (*domain.RateLimitResult, error)
}

type rateLimiterService struct {
	policyRepo  repository.PolicyRepository
	redisClient *redis.Client
	failOpen    bool
	incrScript  *redis.Script
	keyBuffer   sync.Pool // Reusable string builders
}

// Pre-allocated result for fail-open mode (zero allocation on hot path)
var failOpenResultInstance = &domain.RateLimitResult{
	Allow:     true,
	Remaining: -1,
	Limit:     0,
	ResetAt:   0,
}

func NewRateLimiterService(policyRepo repository.PolicyRepository, redisClient *redis.Client) RateLimiterService {
	return &rateLimiterService{
		policyRepo:  policyRepo,
		redisClient: redisClient,
		failOpen:    true,
		incrScript:  redis.NewScript(luaIncrWithExpire),
		keyBuffer: sync.Pool{
			New: func() interface{} {
				// Pre-size for typical key: "rl:tenant-id:route:1234567890"
				b := &strings.Builder{}
				b.Grow(64)
				return b
			},
		},
	}
}

func (s *rateLimiterService) CreatePolicy(ctx context.Context, policy *domain.Policy) error {
	return s.policyRepo.Save(ctx, policy)
}

func (s *rateLimiterService) GetPolicies(ctx context.Context, tenantID string) ([]*domain.Policy, error) {
	return s.policyRepo.GetByTenant(ctx, tenantID)
}

func (s *rateLimiterService) Evaluate(ctx context.Context, req *domain.EvaluateRequest) (*domain.RateLimitResult, error) {
	// Get policy (uses local cache, then Redis)
	policy, err := s.policyRepo.GetByTenantAndRoute(ctx, req.TenantID, req.Route)
	if err != nil {
		// Only log if error level is enabled (avoid arg construction)
		if log.Logger.GetLevel() <= zerolog.ErrorLevel {
			log.Error().Err(err).Str("tenantId", req.TenantID).Msg("failed to get policy")
		}
		if s.failOpen {
			return failOpenResultInstance, nil // Zero allocation
		}
		return nil, err
	}

	if policy == nil {
		// No policy = allow (no rate limiting configured)
		if log.Logger.GetLevel() <= zerolog.DebugLevel {
			log.Debug().Str("tenantId", req.TenantID).Str("route", req.Route).Msg("no policy found")
		}
		return &domain.RateLimitResult{Allow: true, Remaining: -1, Limit: 0, ResetAt: 0}, nil
	}

	// Evaluate using Fixed Window
	result, err := s.evaluateFixedWindow(ctx, req.TenantID, req.Route, policy)
	if err != nil {
		if log.Logger.GetLevel() <= zerolog.ErrorLevel {
			log.Error().Err(err).Str("tenantId", req.TenantID).Msg("redis error")
		}
		if s.failOpen {
			return failOpenResultInstance, nil
		}
		return nil, err
	}

	// Debug log only if enabled
	if log.Logger.GetLevel() <= zerolog.DebugLevel {
		log.Debug().
			Str("tenantId", req.TenantID).
			Bool("allow", result.Allow).
			Int("remaining", result.Remaining).
			Msg("evaluated")
	}

	return result, nil
}

// buildCounterKey builds the rate limit counter key without fmt.Sprintf
func (s *rateLimiterService) buildCounterKey(tenantID, route string, window int64) string {
	sb := s.keyBuffer.Get().(*strings.Builder)
	sb.Reset()
	sb.WriteString(counterPrefix)
	sb.WriteString(tenantID)
	sb.WriteByte(':')
	sb.WriteString(route)
	sb.WriteByte(':')
	sb.WriteString(strconv.FormatInt(window, 10))
	key := sb.String()
	s.keyBuffer.Put(sb)
	return key
}

func (s *rateLimiterService) evaluateFixedWindow(ctx context.Context, tenantID, route string, policy *domain.Policy) (*domain.RateLimitResult, error) {
	now := time.Now().Unix() // Unix() is cheaper than Now() + Unix()
	windowSeconds := int64(policy.WindowSeconds)
	window := now / windowSeconds
	
	key := s.buildCounterKey(tenantID, route, window)

	// Atomic INCR + EXPIRE via Lua script
	count, err := s.incrScript.Run(ctx, s.redisClient, []string{key}, policy.WindowSeconds).Int64()
	if err != nil {
		return nil, err
	}

	// Calculate values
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
