package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// mockAPIKeyStore implements APIKeyStore for testing.
type mockAPIKeyStore struct {
	keys map[string]struct{ tenantID, role string }
}

func (m *mockAPIKeyStore) GetByKey(_ context.Context, key string) (string, string, error) {
	if entry, ok := m.keys[key]; ok {
		return entry.tenantID, entry.role, nil
	}
	return "", "", errors.New("api key not found")
}

func TestAPIKeyAuth_MissingHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &mockAPIKeyStore{keys: map[string]struct{ tenantID, role string }{}}

	r := gin.New()
	r.Use(APIKeyAuth(store))
	r.GET("/test", func(c *gin.Context) { c.Status(200) })

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected 401, got %d", w.Code)
	}
}

func TestAPIKeyAuth_InvalidKey(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &mockAPIKeyStore{keys: map[string]struct{ tenantID, role string }{}}

	r := gin.New()
	r.Use(APIKeyAuth(store))
	r.GET("/test", func(c *gin.Context) { c.Status(200) })

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("X-API-Key", "invalid-key")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected 401, got %d", w.Code)
	}
}

func TestAPIKeyAuth_ValidTenantKey(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &mockAPIKeyStore{keys: map[string]struct{ tenantID, role string }{
		"txk_tenant-1": {tenantID: "tenant-1", role: "tenant"},
	}}

	r := gin.New()
	r.Use(APIKeyAuth(store))
	r.GET("/test", func(c *gin.Context) {
		tenantID := c.GetString("authTenantId")
		role := c.GetString("authRole")
		if tenantID != "tenant-1" {
			t.Errorf("Expected authTenantId=tenant-1, got %s", tenantID)
		}
		if role != "tenant" {
			t.Errorf("Expected authRole=tenant, got %s", role)
		}
		c.Status(200)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("X-API-Key", "txk_tenant-1")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", w.Code)
	}
}

func TestAPIKeyAuth_ValidAdminKey(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &mockAPIKeyStore{keys: map[string]struct{ tenantID, role string }{
		"txk_admin": {tenantID: "_admin", role: "admin"},
	}}

	r := gin.New()
	r.Use(APIKeyAuth(store))
	r.GET("/test", func(c *gin.Context) {
		role := c.GetString("authRole")
		if role != "admin" {
			t.Errorf("Expected authRole=admin, got %s", role)
		}
		c.Status(200)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("X-API-Key", "txk_admin")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", w.Code)
	}
}

func TestRequireAdmin_NonAdmin(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("authTenantId", "tenant-1")
		c.Set("authRole", "tenant")
		c.Next()
	})
	r.Use(RequireAdmin())
	r.GET("/admin", func(c *gin.Context) { c.Status(200) })

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/admin", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("Expected 403, got %d", w.Code)
	}
}

func TestRequireAdmin_Admin(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("authTenantId", "_admin")
		c.Set("authRole", "admin")
		c.Next()
	})
	r.Use(RequireAdmin())
	r.GET("/admin", func(c *gin.Context) { c.Status(200) })

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/admin", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", w.Code)
	}
}
