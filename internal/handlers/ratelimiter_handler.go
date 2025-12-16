package handlers

import (
	"net/http"
	"strconv"

	"throttlex/internal/domain"
	"throttlex/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

type RateLimiterHandler struct {
	service service.RateLimiterService
}

func NewRateLimiterHandler(service service.RateLimiterService) *RateLimiterHandler {
	return &RateLimiterHandler{service: service}
}

// CreatePolicy godoc
// @Summary Create or replace a policy
// @Accept json
// @Produce json
// @Param policy body domain.Policy true "Policy"
// @Success 201 {object} domain.Policy
// @Router /policies [post]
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

// GetPolicies godoc
// @Summary Get policies for a tenant
// @Produce json
// @Param tenantId path string true "Tenant ID"
// @Success 200 {array} domain.Policy
// @Router /policies/{tenantId} [get]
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

// Evaluate godoc
// @Summary Evaluate if a request is allowed
// @Accept json
// @Produce json
// @Param request body domain.EvaluateRequest true "Evaluation request"
// @Success 200 {object} domain.EvaluateResponse
// @Router /evaluate [post]
func (h *RateLimiterHandler) Evaluate(c *gin.Context) {
	var req domain.EvaluateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error().Err(err).Msg("invalid evaluate request")
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Store tenantId in context for logging middleware
	c.Set("tenantId", req.TenantID)

	result, err := h.service.Evaluate(c.Request.Context(), &req)
	if err != nil {
		log.Error().Err(err).Msg("evaluation failed")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	// Set rate limit headers
	c.Header("X-RateLimit-Limit", strconv.Itoa(result.Limit))
	c.Header("X-RateLimit-Remaining", strconv.Itoa(result.Remaining))
	c.Header("X-RateLimit-Reset", strconv.FormatInt(result.ResetAt, 10))

	// Build response
	response := domain.EvaluateResponse{
		Allow:     result.Allow,
		Remaining: &result.Remaining,
		ResetAt:   &result.ResetAt,
	}

	c.JSON(http.StatusOK, response)
}

