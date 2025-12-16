package domain

// Policy represents a rate limiting policy for a tenant
type Policy struct {
	TenantID      string  `json:"tenantId" binding:"required"`
	Route         *string `json:"route,omitempty"`
	Scope         string  `json:"scope" binding:"required,oneof=TENANT TENANT_ROUTE"`
	Algorithm     string  `json:"algorithm" binding:"required,oneof=SLIDING_WINDOW TOKEN_BUCKET"`
	Limit         int     `json:"limit" binding:"required,min=1"`
	WindowSeconds int     `json:"windowSeconds" binding:"required,min=1"`
	Burst         int     `json:"burst"`
	TTLSeconds    *int    `json:"ttlSeconds,omitempty"`
}

// EvaluateRequest represents a rate limit evaluation request
type EvaluateRequest struct {
	TenantID string `json:"tenantId" binding:"required"`
	Route    string `json:"route" binding:"required"`
}

// EvaluateResponse represents the result of rate limit evaluation
type EvaluateResponse struct {
	Allow     bool   `json:"allow"`
	Remaining *int   `json:"remaining,omitempty"`
	ResetAt   *int64 `json:"resetAt,omitempty"`
}

// RateLimitResult contains full evaluation result including headers
type RateLimitResult struct {
	Allow     bool
	Remaining int
	Limit     int
	ResetAt   int64
}
