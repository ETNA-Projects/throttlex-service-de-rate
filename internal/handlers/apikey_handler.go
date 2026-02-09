// Package handlers provides HTTP handlers for API key management.
package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"throttlex/internal/domain"
	"throttlex/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

// APIKeyHandler handles API key management endpoints.
type APIKeyHandler struct {
	repo repository.APIKeyRepository
}

// NewAPIKeyHandler creates a new handler for API key operations.
func NewAPIKeyHandler(repo repository.APIKeyRepository) *APIKeyHandler {
	return &APIKeyHandler{repo: repo}
}

// createAPIKeyRequest is the JSON body for creating a new API key.
type createAPIKeyRequest struct {
	TenantID string `json:"tenantId" binding:"required"`
	Role     string `json:"role" binding:"required,oneof=admin tenant"`
}

// CreateAPIKey handles POST /api-keys
// Generates a cryptographically secure API key for a tenant.
// Requires admin role (enforced by RequireAdmin middleware).
func (h *APIKeyHandler) CreateAPIKey(c *gin.Context) {
	var req createAPIKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate 24 random bytes → 48 hex chars with "txk_" prefix
	keyBytes := make([]byte, 24)
	if _, err := rand.Read(keyBytes); err != nil {
		log.Error().Err(err).Msg("failed to generate random key")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate key"})
		return
	}
	key := "txk_" + hex.EncodeToString(keyBytes)

	apiKey := &domain.APIKey{
		Key:      key,
		TenantID: req.TenantID,
		Role:     req.Role,
	}

	if err := h.repo.Save(c.Request.Context(), apiKey); err != nil {
		log.Error().Err(err).Msg("failed to save API key")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	log.Info().Str("tenantId", req.TenantID).Str("role", req.Role).Msg("API key created")
	c.JSON(http.StatusCreated, apiKey)
}
