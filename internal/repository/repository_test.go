package repository

import (
	"context"
	"os"
	"testing"

	"throttlex/internal/domain"

	"github.com/redis/go-redis/v9"
)

// setupTestRedis creates a Redis client for tests on DB 14.
// Skips the test if Redis is not reachable.
func setupTestRedis(t *testing.T) *redis.Client {
	t.Helper()
	redisAddr := "localhost:6379"
	if addr := os.Getenv("REDIS_URL"); addr != "" {
		redisAddr = addr
	}

	client := redis.NewClient(&redis.Options{Addr: redisAddr, DB: 14})
	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		t.Skip("Redis not available, skipping repository integration test")
	}
	client.FlushDB(ctx)
	return client
}

// =========================================================================
// API Key Repository Tests
// =========================================================================

func TestAPIKeyRepo_SaveAndGetByKey(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	repo := NewRedisAPIKeyRepository(client)
	ctx := context.Background()

	apiKey := &domain.APIKey{
		Key:      "txk_test_key_123",
		TenantID: "t-test-01",
		Role:     "tenant",
	}

	// Save
	err := repo.Save(ctx, apiKey)
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// GetByKey
	tenantID, role, err := repo.GetByKey(ctx, "txk_test_key_123")
	if err != nil {
		t.Fatalf("GetByKey failed: %v", err)
	}
	if tenantID != "t-test-01" {
		t.Errorf("Expected tenantID t-test-01, got %s", tenantID)
	}
	if role != "tenant" {
		t.Errorf("Expected role tenant, got %s", role)
	}
}

func TestAPIKeyRepo_GetByKey_NotFound(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	repo := NewRedisAPIKeyRepository(client)
	ctx := context.Background()

	_, _, err := repo.GetByKey(ctx, "txk_nonexistent_key")
	if err == nil {
		t.Error("Expected error for nonexistent key, got nil")
	}
	if err.Error() != "api key not found" {
		t.Errorf("Expected 'api key not found', got '%s'", err.Error())
	}
}

func TestAPIKeyRepo_Delete(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	repo := NewRedisAPIKeyRepository(client)
	ctx := context.Background()

	apiKey := &domain.APIKey{
		Key:      "txk_to_delete",
		TenantID: "t-del-01",
		Role:     "admin",
	}
	repo.Save(ctx, apiKey)

	// Verify exists
	_, _, err := repo.GetByKey(ctx, "txk_to_delete")
	if err != nil {
		t.Fatalf("Key should exist: %v", err)
	}

	// Delete
	err = repo.Delete(ctx, "txk_to_delete")
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// Verify gone
	_, _, err = repo.GetByKey(ctx, "txk_to_delete")
	if err == nil {
		t.Error("Key should not exist after delete")
	}
}

func TestAPIKeyRepo_SaveOverwrite(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	repo := NewRedisAPIKeyRepository(client)
	ctx := context.Background()

	// Save initial
	repo.Save(ctx, &domain.APIKey{Key: "txk_overwrite", TenantID: "t-old", Role: "tenant"})

	// Overwrite
	repo.Save(ctx, &domain.APIKey{Key: "txk_overwrite", TenantID: "t-new", Role: "admin"})

	tenantID, role, err := repo.GetByKey(ctx, "txk_overwrite")
	if err != nil {
		t.Fatalf("GetByKey failed: %v", err)
	}
	if tenantID != "t-new" {
		t.Errorf("Expected updated tenantID t-new, got %s", tenantID)
	}
	if role != "admin" {
		t.Errorf("Expected updated role admin, got %s", role)
	}
}

// =========================================================================
// Policy Repository Tests
// =========================================================================

func TestPolicyRepo_GetByTenant(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	repo := NewRedisPolicyRepository(client)
	ctx := context.Background()

	tenantID := "repo-get-tenant"

	// Empty initially
	policies, err := repo.GetByTenant(ctx, tenantID)
	if err != nil {
		t.Fatalf("GetByTenant failed: %v", err)
	}
	if len(policies) != 0 {
		t.Errorf("Expected 0 policies, got %d", len(policies))
	}

	// Save two policies
	route1 := "/api/one"
	route2 := "/api/two"
	repo.Save(ctx, &domain.Policy{
		TenantID: tenantID, Scope: "ROUTE", Algorithm: "SLIDING_WINDOW",
		Limit: 10, WindowSeconds: 60, Route: &route1,
	})
	repo.Save(ctx, &domain.Policy{
		TenantID: tenantID, Scope: "ROUTE", Algorithm: "TOKEN_BUCKET",
		Limit: 20, WindowSeconds: 30, Route: &route2, Burst: 5,
	})

	policies, err = repo.GetByTenant(ctx, tenantID)
	if err != nil {
		t.Fatalf("GetByTenant failed: %v", err)
	}
	if len(policies) != 2 {
		t.Errorf("Expected 2 policies, got %d", len(policies))
	}
}

func TestPolicyRepo_Delete_RoutePolicy(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	repo := NewRedisPolicyRepository(client)
	ctx := context.Background()

	tenantID := "repo-del-route"
	route := "/api/deleteme"

	repo.Save(ctx, &domain.Policy{
		TenantID: tenantID, Scope: "ROUTE", Algorithm: "SLIDING_WINDOW",
		Limit: 5, WindowSeconds: 60, Route: &route,
	})

	// Verify it exists
	policies, _ := repo.GetByTenant(ctx, tenantID)
	if len(policies) != 1 {
		t.Fatalf("Expected 1 policy, got %d", len(policies))
	}

	// Delete by route
	err := repo.Delete(ctx, tenantID, route)
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	policies, _ = repo.GetByTenant(ctx, tenantID)
	if len(policies) != 0 {
		t.Errorf("Expected 0 policies after delete, got %d", len(policies))
	}
}

func TestPolicyRepo_Delete_GlobalPolicy(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	repo := NewRedisPolicyRepository(client)
	ctx := context.Background()

	tenantID := "repo-del-global"

	// Save a global policy (no route)
	repo.Save(ctx, &domain.Policy{
		TenantID: tenantID, Scope: "TENANT", Algorithm: "SLIDING_WINDOW",
		Limit: 100, WindowSeconds: 60,
	})

	policies, _ := repo.GetByTenant(ctx, tenantID)
	if len(policies) != 1 {
		t.Fatalf("Expected 1 global policy, got %d", len(policies))
	}

	// Delete global policy (empty route → uses _global_)
	err := repo.Delete(ctx, tenantID, "")
	if err != nil {
		t.Fatalf("Delete (global) failed: %v", err)
	}

	policies, _ = repo.GetByTenant(ctx, tenantID)
	if len(policies) != 0 {
		t.Errorf("Expected 0 policies after global delete, got %d", len(policies))
	}
}

func TestPolicyRepo_GetByTenantAndRoute_FallbackToGlobal(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	repo := NewRedisPolicyRepository(client)
	ctx := context.Background()

	tenantID := "repo-fallback"

	// Save only a global policy
	repo.Save(ctx, &domain.Policy{
		TenantID: tenantID, Scope: "TENANT", Algorithm: "SLIDING_WINDOW",
		Limit: 50, WindowSeconds: 60,
	})

	// Query a specific route → should fallback to global
	policy, err := repo.GetByTenantAndRoute(ctx, tenantID, "/api/anything")
	if err != nil {
		t.Fatalf("GetByTenantAndRoute failed: %v", err)
	}
	if policy == nil {
		t.Fatal("Expected global fallback policy, got nil")
	}
	if policy.Limit != 50 {
		t.Errorf("Expected limit 50 from global policy, got %d", policy.Limit)
	}
}

func TestPolicyRepo_GetByTenantAndRoute_NoPolicy(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	repo := NewRedisPolicyRepository(client)
	ctx := context.Background()

	policy, err := repo.GetByTenantAndRoute(ctx, "nonexistent-tenant", "/any")
	if err != nil {
		t.Fatalf("GetByTenantAndRoute failed: %v", err)
	}
	if policy != nil {
		t.Error("Expected nil for nonexistent tenant")
	}
}

func TestPolicyRepo_SaveWithTTL(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	repo := NewRedisPolicyRepository(client)
	ctx := context.Background()

	tenantID := "repo-ttl"
	ttl := 3600 // 1 hour
	repo.Save(ctx, &domain.Policy{
		TenantID: tenantID, Scope: "TENANT", Algorithm: "SLIDING_WINDOW",
		Limit: 10, WindowSeconds: 60, TTLSeconds: &ttl,
	})

	policy, err := repo.GetByTenantAndRoute(ctx, tenantID, "/any")
	if err != nil {
		t.Fatalf("GetByTenantAndRoute failed: %v", err)
	}
	if policy == nil {
		t.Fatal("Expected policy with TTL, got nil")
	}
}

func TestPolicyRepo_InvalidateCache(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	repo := NewRedisPolicyRepository(client)
	ctx := context.Background()

	tenantID := "repo-cache"

	repo.Save(ctx, &domain.Policy{
		TenantID: tenantID, Scope: "TENANT", Algorithm: "SLIDING_WINDOW",
		Limit: 10, WindowSeconds: 60,
	})

	// Warm cache
	repo.GetByTenantAndRoute(ctx, tenantID, "/warm")

	// Invalidate
	repo.InvalidateCache(tenantID)

	// Should still work (fetches from Redis again)
	policy, err := repo.GetByTenantAndRoute(ctx, tenantID, "/warm")
	if err != nil {
		t.Fatalf("After cache invalidation: %v", err)
	}
	if policy == nil {
		t.Error("Expected policy after cache invalidation, got nil")
	}
}

func TestPolicyRepo_GetRouteField(t *testing.T) {
	client := setupTestRedis(t)
	defer client.Close()

	// Access unexported method via the concrete struct
	repo := &redisPolicyRepo{
		client: client,
		cache:  make(map[string]*cacheEntry),
	}

	// nil route → global
	result := repo.getRouteField(nil)
	if result != globalField {
		t.Errorf("Expected %s for nil route, got %s", globalField, result)
	}

	// empty string → global
	empty := ""
	result = repo.getRouteField(&empty)
	if result != globalField {
		t.Errorf("Expected %s for empty route, got %s", globalField, result)
	}

	// specific route
	route := "/api/test"
	result = repo.getRouteField(&route)
	if result != "/api/test" {
		t.Errorf("Expected /api/test, got %s", result)
	}
}
