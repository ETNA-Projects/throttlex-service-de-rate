package service

import (
	"context"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"throttlex/internal/domain"
	"throttlex/internal/repository"

	"github.com/redis/go-redis/v9"
)

func setupTestRedis(t *testing.T) *redis.Client {
	// Use REDIS_URL env var or default to localhost for local dev, redis for Docker
	redisAddr := "localhost:6379"
	if addr := getEnv("REDIS_URL", ""); addr != "" {
		redisAddr = addr
	}

	client := redis.NewClient(&redis.Options{
		Addr: redisAddr,
		DB:   15, // Use separate DB for tests
	})

	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		t.Skip("Redis not available for testing")
	}

	client.FlushDB(ctx)
	return client
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

// =============================================================================
// PROPERTY-BASED TESTS
// These tests prove that rate limiting invariants are NEVER violated
// =============================================================================

// Property 1: Fixed Window NEVER allows more than Limit requests in a window
func TestProperty_FixedWindow_NeverExceedsLimit(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	policyRepo := repository.NewRedisPolicyRepository(client)
	svc := NewRateLimiterService(policyRepo, client)
	ctx := context.Background()

	// Test with various limits
	testCases := []int{1, 5, 10, 50, 100}

	for _, limit := range testCases {
		t.Run("limit_"+string(rune('0'+limit%10)), func(t *testing.T) {
			tenantID := "prop-fw-" + string(rune('a'+limit%26))
			client.FlushDB(ctx)

			policy := &domain.Policy{
				TenantID:      tenantID,
				Scope:         "TENANT",
				Algorithm:     "SLIDING_WINDOW",
				Limit:         limit,
				WindowSeconds: 60,
			}
			svc.CreatePolicy(ctx, policy)

			// Send MORE requests than the limit
			requestCount := limit * 2
			allowedCount := 0

			for i := 0; i < requestCount; i++ {
				result, err := svc.Evaluate(ctx, &domain.EvaluateRequest{
					TenantID: tenantID,
					Route:    "/api/test",
				})
				if err != nil {
					t.Fatalf("Evaluate failed: %v", err)
				}
				if result.Allow {
					allowedCount++
				}
			}

			// PROPERTY: Allowed count must NEVER exceed limit
			if allowedCount > limit {
				t.Errorf("PROPERTY VIOLATED: Allowed %d requests, limit was %d", allowedCount, limit)
			}

			// Should be exactly equal to limit
			if allowedCount != limit {
				t.Errorf("Expected exactly %d allowed, got %d", limit, allowedCount)
			}
		})
	}
}

// Property 2: Token Bucket NEVER allows more than Burst requests instantly
func TestProperty_TokenBucket_BurstNeverExceeded(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	policyRepo := repository.NewRedisPolicyRepository(client)
	svc := NewRateLimiterService(policyRepo, client)
	ctx := context.Background()

	burstLimit := 10
	tenantID := "prop-tb-burst"
	client.FlushDB(ctx)

	policy := &domain.Policy{
		TenantID:      tenantID,
		Scope:         "TENANT",
		Algorithm:     "TOKEN_BUCKET",
		Limit:         100,         // 100 tokens/minute refill rate
		WindowSeconds: 60,
		Burst:         burstLimit,  // Max 10 tokens in bucket
	}
	svc.CreatePolicy(ctx, policy)

	// Send burst of requests instantly (no time for refill)
	requestCount := burstLimit * 3
	allowedCount := 0

	for i := 0; i < requestCount; i++ {
		result, err := svc.Evaluate(ctx, &domain.EvaluateRequest{
			TenantID: tenantID,
			Route:    "/api/expensive",
		})
		if err != nil {
			t.Fatalf("Evaluate failed: %v", err)
		}
		if result.Allow {
			allowedCount++
		}
	}

	// PROPERTY: Initial burst must NEVER exceed Burst limit
	if allowedCount > burstLimit {
		t.Errorf("PROPERTY VIOLATED: Burst allowed %d, limit was %d", allowedCount, burstLimit)
	}
}

// Property 3: Concurrent requests NEVER cause race conditions
func TestProperty_ConcurrentSafety_NoRaceCondition(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	policyRepo := repository.NewRedisPolicyRepository(client)
	svc := NewRateLimiterService(policyRepo, client)
	ctx := context.Background()

	limit := 50
	tenantID := "prop-concurrent"
	client.FlushDB(ctx)

	policy := &domain.Policy{
		TenantID:      tenantID,
		Scope:         "TENANT",
		Algorithm:     "SLIDING_WINDOW",
		Limit:         limit,
		WindowSeconds: 60,
	}
	svc.CreatePolicy(ctx, policy)

	// Launch concurrent goroutines
	goroutines := 20
	requestsPerGoroutine := 10
	var allowedCount int64
	var wg sync.WaitGroup

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < requestsPerGoroutine; i++ {
				result, err := svc.Evaluate(ctx, &domain.EvaluateRequest{
					TenantID: tenantID,
					Route:    "/api/concurrent",
				})
				if err == nil && result.Allow {
					atomic.AddInt64(&allowedCount, 1)
				}
			}
		}()
	}

	wg.Wait()

	// PROPERTY: Even under concurrency, allowed count must NEVER exceed limit
	if int(allowedCount) > limit {
		t.Errorf("PROPERTY VIOLATED (RACE CONDITION): Allowed %d, limit was %d", allowedCount, limit)
	}
}

// Property 4: Token Bucket refills correctly over time
func TestProperty_TokenBucket_RefillRate(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	policyRepo := repository.NewRedisPolicyRepository(client)
	svc := NewRateLimiterService(policyRepo, client)
	ctx := context.Background()

	tenantID := "prop-tb-refill"
	client.FlushDB(ctx)

	// 10 tokens per second refill, burst of 5
	policy := &domain.Policy{
		TenantID:      tenantID,
		Scope:         "TENANT",
		Algorithm:     "TOKEN_BUCKET",
		Limit:         10,  // 10 tokens per second
		WindowSeconds: 1,
		Burst:         5,
	}
	svc.CreatePolicy(ctx, policy)

	// Exhaust all tokens
	for i := 0; i < 5; i++ {
		svc.Evaluate(ctx, &domain.EvaluateRequest{TenantID: tenantID, Route: "/api/test"})
	}

	// Verify exhausted
	result, _ := svc.Evaluate(ctx, &domain.EvaluateRequest{TenantID: tenantID, Route: "/api/test"})
	if result.Allow {
		t.Error("Should be rate limited after exhausting tokens")
	}

	// Wait for refill (1 second = 10 tokens, but bucket max is 5)
	// Implementation uses Unix() seconds, so we must wait at least 1s for a tick
	time.Sleep(1200 * time.Millisecond)

	// Should have tokens again
	result, _ = svc.Evaluate(ctx, &domain.EvaluateRequest{TenantID: tenantID, Route: "/api/test"})
	if !result.Allow {
		t.Error("Should be allowed after token refill")
	}
}

// =============================================================================
// UNIT TESTS
// =============================================================================

func TestRateLimiterService_Evaluate_FixedWindow(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	policyRepo := repository.NewRedisPolicyRepository(client)
	svc := NewRateLimiterService(policyRepo, client)
	ctx := context.Background()

	policy := &domain.Policy{
		TenantID:      "test-tenant",
		Scope:         "TENANT",
		Algorithm:     "SLIDING_WINDOW",
		Limit:         5,
		WindowSeconds: 10,
	}
	svc.CreatePolicy(ctx, policy)

	req := &domain.EvaluateRequest{TenantID: "test-tenant", Route: "/api/test"}

	// First 5 should be allowed
	for i := 1; i <= 5; i++ {
		result, _ := svc.Evaluate(ctx, req)
		if !result.Allow {
			t.Errorf("Request %d should be allowed", i)
		}
		if result.Remaining != 5-i {
			t.Errorf("Request %d: expected remaining %d, got %d", i, 5-i, result.Remaining)
		}
	}

	// 6th should be denied
	result, _ := svc.Evaluate(ctx, req)
	if result.Allow {
		t.Error("Request 6 should be denied")
	}
}

func TestRateLimiterService_TokenBucket_Basic(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	policyRepo := repository.NewRedisPolicyRepository(client)
	svc := NewRateLimiterService(policyRepo, client)
	ctx := context.Background()

	policy := &domain.Policy{
		TenantID:      "tb-tenant",
		Scope:         "TENANT",
		Algorithm:     "TOKEN_BUCKET",
		Limit:         60,  // 60 tokens per minute = 1/sec
		WindowSeconds: 60,
		Burst:         5,   // Allow burst of 5
	}
	svc.CreatePolicy(ctx, policy)

	req := &domain.EvaluateRequest{TenantID: "tb-tenant", Route: "/api/burst"}

	// Burst of 5 should all be allowed
	for i := 1; i <= 5; i++ {
		result, _ := svc.Evaluate(ctx, req)
		if !result.Allow {
			t.Errorf("Burst request %d should be allowed", i)
		}
	}

	// 6th should be denied (bucket empty)
	result, _ := svc.Evaluate(ctx, req)
	if result.Allow {
		t.Error("Request 6 should be denied (bucket empty)")
	}
}

func TestRateLimiterService_NoPolicy_AllowByDefault(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	policyRepo := repository.NewRedisPolicyRepository(client)
	svc := NewRateLimiterService(policyRepo, client)
	ctx := context.Background()

	result, _ := svc.Evaluate(ctx, &domain.EvaluateRequest{
		TenantID: "unknown-tenant",
		Route:    "/api/test",
	})

	if !result.Allow {
		t.Error("Should allow by default when no policy exists")
	}
}

// TestRateLimiterService_GetPolicies tests the GetPolicies method.
func TestRateLimiterService_GetPolicies(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	policyRepo := repository.NewRedisPolicyRepository(client)
	svc := NewRateLimiterService(policyRepo, client)
	ctx := context.Background()
	client.FlushDB(ctx)

	tenantID := "svc-get-policies"

	// Initially empty
	policies, err := svc.GetPolicies(ctx, tenantID)
	if err != nil {
		t.Fatalf("GetPolicies failed: %v", err)
	}
	if len(policies) != 0 {
		t.Errorf("Expected 0 policies, got %d", len(policies))
	}

	// Create two policies (different routes)
	route1 := "/api/v1"
	route2 := "/api/v2"
	svc.CreatePolicy(ctx, &domain.Policy{
		TenantID: tenantID, Scope: "ROUTE", Algorithm: "SLIDING_WINDOW",
		Limit: 10, WindowSeconds: 60, Route: &route1,
	})
	svc.CreatePolicy(ctx, &domain.Policy{
		TenantID: tenantID, Scope: "ROUTE", Algorithm: "TOKEN_BUCKET",
		Limit: 20, WindowSeconds: 30, Route: &route2, Burst: 5,
	})

	policies, err = svc.GetPolicies(ctx, tenantID)
	if err != nil {
		t.Fatalf("GetPolicies failed: %v", err)
	}
	if len(policies) != 2 {
		t.Errorf("Expected 2 policies, got %d", len(policies))
	}
}

// TestRateLimiterService_DeletePolicy tests the DeletePolicy method.
func TestRateLimiterService_DeletePolicy(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	policyRepo := repository.NewRedisPolicyRepository(client)
	svc := NewRateLimiterService(policyRepo, client)
	ctx := context.Background()
	client.FlushDB(ctx)

	tenantID := "svc-del-policy"
	route := "/api/del"

	// Create a route-level policy
	svc.CreatePolicy(ctx, &domain.Policy{
		TenantID: tenantID, Scope: "ROUTE", Algorithm: "SLIDING_WINDOW",
		Limit: 10, WindowSeconds: 60, Route: &route,
	})

	// Verify it exists
	policies, _ := svc.GetPolicies(ctx, tenantID)
	if len(policies) != 1 {
		t.Fatalf("Expected 1 policy before delete, got %d", len(policies))
	}

	// Delete it
	err := svc.DeletePolicy(ctx, tenantID, route)
	if err != nil {
		t.Fatalf("DeletePolicy failed: %v", err)
	}

	// Verify it's gone
	policies, _ = svc.GetPolicies(ctx, tenantID)
	if len(policies) != 0 {
		t.Errorf("Expected 0 policies after delete, got %d", len(policies))
	}
}

// TestRateLimiterService_DeletePolicy_GlobalPolicy tests deleting a global (tenant-wide) policy.
func TestRateLimiterService_DeletePolicy_GlobalPolicy(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	policyRepo := repository.NewRedisPolicyRepository(client)
	svc := NewRateLimiterService(policyRepo, client)
	ctx := context.Background()
	client.FlushDB(ctx)

	tenantID := "svc-del-global"

	// Create a tenant-wide (global) policy — no Route
	svc.CreatePolicy(ctx, &domain.Policy{
		TenantID: tenantID, Scope: "TENANT", Algorithm: "SLIDING_WINDOW",
		Limit: 100, WindowSeconds: 60,
	})

	policies, _ := svc.GetPolicies(ctx, tenantID)
	if len(policies) != 1 {
		t.Fatalf("Expected 1 global policy, got %d", len(policies))
	}

	// Delete global policy (empty route)
	err := svc.DeletePolicy(ctx, tenantID, "")
	if err != nil {
		t.Fatalf("DeletePolicy (global) failed: %v", err)
	}

	policies, _ = svc.GetPolicies(ctx, tenantID)
	if len(policies) != 0 {
		t.Errorf("Expected 0 policies after global delete, got %d", len(policies))
	}
}

// TestRateLimiterService_Evaluate_RouteSpecificPolicy tests evaluation with a route-level policy.
func TestRateLimiterService_Evaluate_RouteSpecificPolicy(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	policyRepo := repository.NewRedisPolicyRepository(client)
	svc := NewRateLimiterService(policyRepo, client)
	ctx := context.Background()
	client.FlushDB(ctx)

	tenantID := "svc-route-eval"
	route := "/api/specific"

	svc.CreatePolicy(ctx, &domain.Policy{
		TenantID: tenantID, Scope: "ROUTE", Algorithm: "SLIDING_WINDOW",
		Limit: 2, WindowSeconds: 60, Route: &route,
	})

	// First 2 allowed
	for i := 0; i < 2; i++ {
		result, err := svc.Evaluate(ctx, &domain.EvaluateRequest{TenantID: tenantID, Route: route})
		if err != nil {
			t.Fatalf("Evaluate failed: %v", err)
		}
		if !result.Allow {
			t.Errorf("Request %d should be allowed", i+1)
		}
	}

	// 3rd denied
	result, _ := svc.Evaluate(ctx, &domain.EvaluateRequest{TenantID: tenantID, Route: route})
	if result.Allow {
		t.Error("3rd request should be denied")
	}

	// Different route (no policy) should be allowed
	result, _ = svc.Evaluate(ctx, &domain.EvaluateRequest{TenantID: tenantID, Route: "/other"})
	if !result.Allow {
		t.Error("Different route with no policy should be allowed")
	}
}

// TestRateLimiterService_TokenBucket_NoBurst tests token bucket when Burst is not set (falls back to Limit).
func TestRateLimiterService_TokenBucket_NoBurst(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	policyRepo := repository.NewRedisPolicyRepository(client)
	svc := NewRateLimiterService(policyRepo, client)
	ctx := context.Background()
	client.FlushDB(ctx)

	tenantID := "svc-tb-noburst"
	svc.CreatePolicy(ctx, &domain.Policy{
		TenantID: tenantID, Scope: "TENANT", Algorithm: "TOKEN_BUCKET",
		Limit: 3, WindowSeconds: 60, Burst: 0, // No burst → capacity = Limit = 3
	})

	allowed := 0
	for i := 0; i < 5; i++ {
		result, _ := svc.Evaluate(ctx, &domain.EvaluateRequest{TenantID: tenantID, Route: "/api/x"})
		if result.Allow {
			allowed++
		}
	}
	if allowed != 3 {
		t.Errorf("Expected exactly 3 allowed (capacity=Limit), got %d", allowed)
	}
}
