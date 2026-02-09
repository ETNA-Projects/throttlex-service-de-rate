// Package domain defines the core data structures for the rate limiting service.
// These models are shared across all layers (handlers, service, repository).
package domain

// Policy defines rate limiting rules for a tenant.
//
// Fields:
//   - TenantID: Unique tenant identifier
//   - Route: Optional route-specific policy (nil = applies to all routes)
//   - Scope: TENANT (global) or TENANT_ROUTE (route-specific)
//   - Algorithm: SLIDING_WINDOW (fixed window counter) or TOKEN_BUCKET
//   - Limit: Max requests allowed per window
//   - WindowSeconds: Time window in seconds
//   - Burst: Max burst size for TOKEN_BUCKET (ignored for SLIDING_WINDOW)
//   - TTLSeconds: Optional policy expiration time
type Policy struct {
	TenantID      string  `json:"tenantId" binding:"required"`
	Route         *string `json:"route,omitempty"`
	Scope         string  `json:"scope" binding:"required,oneof=TENANT TENANT_ROUTE"`
	Algorithm     string  `json:"algorithm" binding:"required,oneof=SLIDING_WINDOW FIXED_WINDOW TOKEN_BUCKET"`
	Limit         int     `json:"limit" binding:"required,min=1"`
	WindowSeconds int     `json:"windowSeconds" binding:"required,min=1"`
	Burst         int     `json:"burst"`
	TTLSeconds    *int    `json:"ttlSeconds,omitempty"`
}

// EvaluateRequest is the input for rate limit evaluation.
type EvaluateRequest struct {
	TenantID string `json:"tenantId" binding:"required"`
	Route    string `json:"route" binding:"required"`
}

// EvaluateResponse is the JSON response returned to API clients.
type EvaluateResponse struct {
	Allow     bool   `json:"allow"`
	Remaining *int   `json:"remaining,omitempty"`
	ResetAt   *int64 `json:"resetAt,omitempty"`
}

// RateLimitResult is the internal result used by the service layer.
// It contains all fields needed for HTTP headers (X-RateLimit-*).
type RateLimitResult struct {
	Allow     bool
	Remaining int
	Limit     int
	ResetAt   int64 // Unix timestamp when the limit resets
}

// APIKey represents an authentication key for API access.
// Each key is linked to a tenant and has a role (admin or tenant).
//
// Fields:
//   - Key: The API key string (prefixed with "txk_")
//   - TenantID: The tenant this key belongs to ("_admin" for admin keys)
//   - Role: "admin" (full access) or "tenant" (own resources only)
type APIKey struct {
	Key      string `json:"key"`
	TenantID string `json:"tenantId"`
	Role     string `json:"role"`
}
