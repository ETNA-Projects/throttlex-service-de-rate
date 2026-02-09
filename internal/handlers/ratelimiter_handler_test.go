package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"throttlex/internal/domain"
	"throttlex/internal/service"

	"github.com/gin-gonic/gin"
)

// MockRateLimiterService for testing handlers
type mockRateLimiterService struct {
	createPolicyFn func(ctx context.Context, policy *domain.Policy) error
	getPoliciesFn  func(ctx context.Context, tenantID string) ([]*domain.Policy, error)
	deletePolicyFn func(ctx context.Context, tenantID, route string) error
	evaluateFn     func(ctx context.Context, req *domain.EvaluateRequest) (*domain.RateLimitResult, error)
}

func (m *mockRateLimiterService) CreatePolicy(ctx context.Context, policy *domain.Policy) error {
	if m.createPolicyFn != nil {
		return m.createPolicyFn(ctx, policy)
	}
	return nil
}

func (m *mockRateLimiterService) GetPolicies(ctx context.Context, tenantID string) ([]*domain.Policy, error) {
	if m.getPoliciesFn != nil {
		return m.getPoliciesFn(ctx, tenantID)
	}
	return []*domain.Policy{}, nil
}

func (m *mockRateLimiterService) DeletePolicy(ctx context.Context, tenantID, route string) error {
	if m.deletePolicyFn != nil {
		return m.deletePolicyFn(ctx, tenantID, route)
	}
	return nil
}

func (m *mockRateLimiterService) Evaluate(ctx context.Context, req *domain.EvaluateRequest) (*domain.RateLimitResult, error) {
	if m.evaluateFn != nil {
		return m.evaluateFn(ctx, req)
	}
	return &domain.RateLimitResult{Allow: true, Remaining: 10, Limit: 100, ResetAt: 1234567890}, nil
}

var _ service.RateLimiterService = (*mockRateLimiterService)(nil)

func setupTestRouter(svc service.RateLimiterService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewRateLimiterHandler(svc)
	r.POST("/policies", h.CreatePolicy)
	r.GET("/policies/:tenantId", h.GetPolicies)
	r.POST("/evaluate", h.Evaluate)
	return r
}

func TestHandler_CreatePolicy_Success(t *testing.T) {
	mock := &mockRateLimiterService{}
	router := setupTestRouter(mock)

	policy := domain.Policy{
		TenantID:      "test-tenant",
		Scope:         "TENANT",
		Algorithm:     "TOKEN_BUCKET",
		Limit:         100,
		WindowSeconds: 60,
	}
	body, _ := json.Marshal(policy)

	req, _ := http.NewRequest("POST", "/policies", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected 201, got %d", w.Code)
	}
}

func TestHandler_CreatePolicy_InvalidJSON(t *testing.T) {
	mock := &mockRateLimiterService{}
	router := setupTestRouter(mock)

	req, _ := http.NewRequest("POST", "/policies", bytes.NewBufferString("invalid"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected 400, got %d", w.Code)
	}
}

func TestHandler_GetPolicies_Success(t *testing.T) {
	mock := &mockRateLimiterService{
		getPoliciesFn: func(ctx context.Context, tenantID string) ([]*domain.Policy, error) {
			return []*domain.Policy{{TenantID: tenantID, Limit: 100}}, nil
		},
	}
	router := setupTestRouter(mock)

	req, _ := http.NewRequest("GET", "/policies/test-tenant", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", w.Code)
	}
}

func TestHandler_Evaluate_Success(t *testing.T) {
	mock := &mockRateLimiterService{
		evaluateFn: func(ctx context.Context, req *domain.EvaluateRequest) (*domain.RateLimitResult, error) {
			return &domain.RateLimitResult{Allow: true, Remaining: 99, Limit: 100, ResetAt: 1234567890}, nil
		},
	}
	router := setupTestRouter(mock)

	evalReq := domain.EvaluateRequest{TenantID: "test", Route: "/api/test"}
	body, _ := json.Marshal(evalReq)

	req, _ := http.NewRequest("POST", "/evaluate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", w.Code)
	}

	// Check headers
	if w.Header().Get("X-Ratelimit-Limit") != "100" {
		t.Errorf("Expected X-Ratelimit-Limit=100, got %s", w.Header().Get("X-Ratelimit-Limit"))
	}
}

func TestHandler_Evaluate_InvalidJSON(t *testing.T) {
	mock := &mockRateLimiterService{}
	router := setupTestRouter(mock)

	req, _ := http.NewRequest("POST", "/evaluate", bytes.NewBufferString("invalid"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected 400, got %d", w.Code)
	}
}
