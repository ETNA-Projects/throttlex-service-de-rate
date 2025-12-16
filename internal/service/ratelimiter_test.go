package service

import (
	"context"
	"testing"
	"time"

	"throttlex/internal/domain"
	"throttlex/internal/repository"

	"github.com/redis/go-redis/v9"
)

func setupTestRedis(t *testing.T) *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		DB:   15, // Use separate DB for tests
	})

	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		t.Skip("Redis not available for testing")
	}

	// Flush test DB
	client.FlushDB(ctx)

	return client
}

func TestRateLimiterService_Evaluate_FixedWindow(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	policyRepo := repository.NewRedisPolicyRepository(client)
	svc := NewRateLimiterService(policyRepo, client)

	ctx := context.Background()

	// Create policy: 5 requests per 10 seconds
	policy := &domain.Policy{
		TenantID:      "test-tenant",
		Scope:         "TENANT",
		Algorithm:     "SLIDING_WINDOW",
		Limit:         5,
		WindowSeconds: 10,
	}

	err := svc.CreatePolicy(ctx, policy)
	if err != nil {
		t.Fatalf("Failed to create policy: %v", err)
	}

	req := &domain.EvaluateRequest{
		TenantID: "test-tenant",
		Route:    "/api/test",
	}

	// First 5 requests should be allowed
	for i := 1; i <= 5; i++ {
		result, err := svc.Evaluate(ctx, req)
		if err != nil {
			t.Fatalf("Evaluate failed: %v", err)
		}

		if !result.Allow {
			t.Errorf("Request %d should be allowed", i)
		}

		expectedRemaining := 5 - i
		if result.Remaining != expectedRemaining {
			t.Errorf("Request %d: expected remaining %d, got %d", i, expectedRemaining, result.Remaining)
		}
	}

	// 6th request should be denied
	result, err := svc.Evaluate(ctx, req)
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}

	if result.Allow {
		t.Error("Request 6 should be denied")
	}

	if result.Remaining != 0 {
		t.Errorf("Expected remaining 0, got %d", result.Remaining)
	}

	// Clean up
	client.FlushDB(ctx)
}

func TestRateLimiterService_NoPolicy_AllowByDefault(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	policyRepo := repository.NewRedisPolicyRepository(client)
	svc := NewRateLimiterService(policyRepo, client)

	ctx := context.Background()

	req := &domain.EvaluateRequest{
		TenantID: "unknown-tenant",
		Route:    "/api/test",
	}

	result, err := svc.Evaluate(ctx, req)
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}

	if !result.Allow {
		t.Error("Should allow by default when no policy exists")
	}
}

func TestRateLimiterService_RouteSpecificPolicy(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	policyRepo := repository.NewRedisPolicyRepository(client)
	svc := NewRateLimiterService(policyRepo, client)

	ctx := context.Background()

	// Create global policy: 10 requests per minute
	globalPolicy := &domain.Policy{
		TenantID:      "test-tenant",
		Scope:         "TENANT",
		Algorithm:     "SLIDING_WINDOW",
		Limit:         10,
		WindowSeconds: 60,
	}

	// Create route-specific policy: 2 requests per minute for /api/expensive
	expensiveRoute := "/api/expensive"
	routePolicy := &domain.Policy{
		TenantID:      "test-tenant",
		Route:         &expensiveRoute,
		Scope:         "TENANT_ROUTE",
		Algorithm:     "SLIDING_WINDOW",
		Limit:         2,
		WindowSeconds: 60,
	}

	if err := svc.CreatePolicy(ctx, globalPolicy); err != nil {
		t.Fatalf("Failed to create global policy: %v", err)
	}
	if err := svc.CreatePolicy(ctx, routePolicy); err != nil {
		t.Fatalf("Failed to create route policy: %v", err)
	}

	// Test route-specific policy
	reqExpensive := &domain.EvaluateRequest{
		TenantID: "test-tenant",
		Route:    "/api/expensive",
	}

	// First 2 requests should be allowed
	for i := 1; i <= 2; i++ {
		result, err := svc.Evaluate(ctx, reqExpensive)
		if err != nil {
			t.Fatalf("Evaluate failed: %v", err)
		}
		if !result.Allow {
			t.Errorf("Request %d to /api/expensive should be allowed", i)
		}
	}

	// 3rd request should be denied
	result, err := svc.Evaluate(ctx, reqExpensive)
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}
	if result.Allow {
		t.Error("Request 3 to /api/expensive should be denied")
	}

	// Test fallback to global policy for other routes
	reqOther := &domain.EvaluateRequest{
		TenantID: "test-tenant",
		Route:    "/api/other",
	}

	result, err = svc.Evaluate(ctx, reqOther)
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}
	if !result.Allow {
		t.Error("Request to /api/other should use global policy and be allowed")
	}
	// Global policy limit is 10, this is the first request
	if result.Limit != 10 {
		t.Errorf("Expected limit 10 (global), got %d", result.Limit)
	}

	// Clean up
	client.FlushDB(ctx)
}

func TestRateLimiterService_PolicyWithTTL(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	policyRepo := repository.NewRedisPolicyRepository(client)
	svc := NewRateLimiterService(policyRepo, client)

	ctx := context.Background()

	// Create policy with 2 second TTL
	ttl := 2
	policy := &domain.Policy{
		TenantID:      "ttl-tenant",
		Scope:         "TENANT",
		Algorithm:     "SLIDING_WINDOW",
		Limit:         100,
		WindowSeconds: 60,
		TTLSeconds:    &ttl,
	}

	if err := svc.CreatePolicy(ctx, policy); err != nil {
		t.Fatalf("Failed to create policy: %v", err)
	}

	// Verify policy exists
	policies, err := svc.GetPolicies(ctx, "ttl-tenant")
	if err != nil {
		t.Fatalf("Failed to get policies: %v", err)
	}
	if len(policies) != 1 {
		t.Errorf("Expected 1 policy, got %d", len(policies))
	}

	// Wait for TTL to expire
	time.Sleep(3 * time.Second)

	// Verify policy is gone
	policies, err = svc.GetPolicies(ctx, "ttl-tenant")
	if err != nil {
		t.Fatalf("Failed to get policies: %v", err)
	}
	if len(policies) != 0 {
		t.Errorf("Expected 0 policies after TTL, got %d", len(policies))
	}

	// Clean up
	client.FlushDB(ctx)
}
