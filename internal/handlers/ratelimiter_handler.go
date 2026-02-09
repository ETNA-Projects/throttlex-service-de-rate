// Package handlers provides HTTP handlers for the rate limiting API.
// All handlers follow the same pattern: validate input, call service, return JSON response.
package handlers

import (
	"net/http"
	"strconv"

	"throttlex/internal/domain"
	"throttlex/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

// RateLimiterHandler handles all rate limiting HTTP endpoints.
type RateLimiterHandler struct {
	service service.RateLimiterService
}

// NewRateLimiterHandler creates a new handler with the given service.
func NewRateLimiterHandler(service service.RateLimiterService) *RateLimiterHandler {
	return &RateLimiterHandler{service: service}
}

// CreatePolicy handles POST /policies
// Creates or replaces a rate limiting policy for a tenant.
func (h *RateLimiterHandler) CreatePolicy(c *gin.Context) {
	var policy domain.Policy
	if err := c.ShouldBindJSON(&policy); err != nil {
		log.Error().Err(err).Msg("invalid policy request")
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.CreatePolicy(c.Request.Context(), &policy); err != nil {
		log.Error().Err(err).Msg("failed to create policy")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusCreated, policy)
}

// GetPolicies handles GET /policies/:tenantId
// Returns all policies for the specified tenant.
func (h *RateLimiterHandler) GetPolicies(c *gin.Context) {
	tenantID := c.Param("tenantId")
	if tenantID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tenantId required"})
		return
	}

	policies, err := h.service.GetPolicies(c.Request.Context(), tenantID)
	if err != nil {
		log.Error().Err(err).Str("tenantId", tenantID).Msg("failed to get policies")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, policies)
}

// Evaluate handles POST /evaluate
// Checks if a request should be allowed based on the tenant's rate limit policy.
// Sets X-RateLimit-* headers in the response.
func (h *RateLimiterHandler) Evaluate(c *gin.Context) {
	var req domain.EvaluateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error().Err(err).Msg("invalid evaluate request")
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate tenant access: non-admin keys can only evaluate their own tenant
	if authTenant, exists := c.Get("authTenantId"); exists {
		if c.GetString("authRole") != "admin" && authTenant.(string) != req.TenantID {
			c.JSON(http.StatusForbidden, gin.H{"error": "access denied: cannot evaluate for another tenant"})
			return
		}
	}

	// Store tenantId in Gin context for the logging middleware
	c.Set("tenantId", req.TenantID)

	result, err := h.service.Evaluate(c.Request.Context(), &req)
	if err != nil {
		log.Error().Err(err).Msg("evaluation failed")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	// Standard rate limit headers (RFC 6585)
	c.Header("X-RateLimit-Limit", strconv.Itoa(result.Limit))
	c.Header("X-RateLimit-Remaining", strconv.Itoa(result.Remaining))
	c.Header("X-RateLimit-Reset", strconv.FormatInt(result.ResetAt, 10))

	response := domain.EvaluateResponse{
		Allow:     result.Allow,
		Remaining: &result.Remaining,
		ResetAt:   &result.ResetAt,
	}

	c.JSON(http.StatusOK, response)
}

// DeletePolicy handles DELETE /policies
// Deletes a rate limiting policy.
func (h *RateLimiterHandler) DeletePolicy(c *gin.Context) {
	tenantID := c.Query("tenantId")
	route := c.Query("route")

	if tenantID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tenantId required"})
		return
	}

	if err := h.service.DeletePolicy(c.Request.Context(), tenantID, route); err != nil {
		log.Error().Err(err).Msg("failed to delete policy")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.Status(http.StatusNoContent)
}

// HeadPolicy handles HEAD /policies/:tenantId
// Checks existence of policies for a tenant (Metadata only).
func (h *RateLimiterHandler) HeadPolicy(c *gin.Context) {
	tenantID := c.Param("tenantId")
	if tenantID == "" {
		c.Status(http.StatusBadRequest)
		return
	}

	policies, err := h.service.GetPolicies(c.Request.Context(), tenantID)
	if err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}
	
	if len(policies) == 0 {
		c.Status(http.StatusNotFound)
		return
	}

	// Returns 200 OK if found, but no body (HEAD)
	c.Status(http.StatusOK)
}
