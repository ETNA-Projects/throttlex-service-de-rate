package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"throttlex/internal/domain"
	"throttlex/internal/repository"

	"github.com/gin-gonic/gin"
)

// mockAPIKeyRepo implements repository.APIKeyRepository for testing.
type mockAPIKeyRepo struct {
	saveFn     func(ctx context.Context, apiKey *domain.APIKey) error
	getByKeyFn func(ctx context.Context, key string) (string, string, error)
	deleteFn   func(ctx context.Context, key string) error
}

func (m *mockAPIKeyRepo) Save(ctx context.Context, apiKey *domain.APIKey) error {
	if m.saveFn != nil {
		return m.saveFn(ctx, apiKey)
	}
	return nil
}

func (m *mockAPIKeyRepo) GetByKey(ctx context.Context, key string) (string, string, error) {
	if m.getByKeyFn != nil {
		return m.getByKeyFn(ctx, key)
	}
	return "", "", nil
}

func (m *mockAPIKeyRepo) Delete(ctx context.Context, key string) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, key)
	}
	return nil
}

var _ repository.APIKeyRepository = (*mockAPIKeyRepo)(nil)

func setupAPIKeyRouter(repo repository.APIKeyRepository) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewAPIKeyHandler(repo)
	r.POST("/api-keys", h.CreateAPIKey)
	return r
}

func TestCreateAPIKey_Success(t *testing.T) {
	var savedKey *domain.APIKey
	repo := &mockAPIKeyRepo{
		saveFn: func(ctx context.Context, apiKey *domain.APIKey) error {
			savedKey = apiKey
			return nil
		},
	}

	router := setupAPIKeyRouter(repo)
	body, _ := json.Marshal(map[string]string{
		"tenantId": "t-new-01",
		"role":     "tenant",
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api-keys", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected 201, got %d: %s", w.Code, w.Body.String())
	}

	// Verify saved key
	if savedKey == nil {
		t.Fatal("Expected API key to be saved")
	}
	if !strings.HasPrefix(savedKey.Key, "txk_") {
		t.Errorf("Expected key prefix txk_, got %s", savedKey.Key)
	}
	if savedKey.TenantID != "t-new-01" {
		t.Errorf("Expected tenantId t-new-01, got %s", savedKey.TenantID)
	}
	if savedKey.Role != "tenant" {
		t.Errorf("Expected role tenant, got %s", savedKey.Role)
	}

	// Verify response body
	var resp domain.APIKey
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Key == "" {
		t.Error("Expected key in response body")
	}
}

func TestCreateAPIKey_BadRequest_MissingFields(t *testing.T) {
	repo := &mockAPIKeyRepo{}
	router := setupAPIKeyRouter(repo)

	body := []byte(`{"tenantId": "t-01"}`) // missing role
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api-keys", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected 400, got %d", w.Code)
	}
}

func TestCreateAPIKey_BadRequest_InvalidRole(t *testing.T) {
	repo := &mockAPIKeyRepo{}
	router := setupAPIKeyRouter(repo)

	body := []byte(`{"tenantId": "t-01", "role": "superuser"}`) // invalid role
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api-keys", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected 400, got %d", w.Code)
	}
}

func TestCreateAPIKey_SaveError(t *testing.T) {
	repo := &mockAPIKeyRepo{
		saveFn: func(ctx context.Context, apiKey *domain.APIKey) error {
			return errors.New("redis connection refused")
		},
	}

	router := setupAPIKeyRouter(repo)
	body := []byte(`{"tenantId": "t-01", "role": "admin"}`)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api-keys", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected 500, got %d", w.Code)
	}
}
