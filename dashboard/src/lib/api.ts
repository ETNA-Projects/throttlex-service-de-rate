// API client for ThrottleX backend
const API_BASE = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

export const DEFAULT_ADMIN_KEY = "txk_admin_master_key";

export interface Policy {
  tenantId: string;
  scope: string;
  algorithm: string;
  limit: number;
  windowSeconds: number;
  route?: string;
  burst?: number;
  ttlSeconds?: number;
}

export interface EvaluateRequest {
  tenantId: string;
  route: string;
}

export interface EvaluateResponse {
  allow: boolean;
  remaining: number;
  limit: number;
  resetAt: number;
}

export interface APIKey {
  key: string;
  tenantId: string;
  role: string;
}

export interface HealthResponse {
  status: string;
  redis: string;
}

async function apiFetch<T>(
  path: string,
  options: RequestInit = {},
  apiKey?: string
): Promise<T> {
  const headers: Record<string, string> = {
    "Content-Type": "application/json",
    ...(options.headers as Record<string, string>),
  };
  if (apiKey) {
    headers["X-API-Key"] = apiKey;
  }

  const res = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers,
  });

  if (!res.ok) {
    const body = await res.text();
    throw new Error(`API ${res.status}: ${body}`);
  }

  const text = await res.text();
  return text ? JSON.parse(text) : ({} as T);
}

export const api = {
  health: () => apiFetch<HealthResponse>("/health"),

  getPolicies: (tenantId: string, apiKey: string) =>
    apiFetch<Policy[]>(`/policies/${tenantId}`, {}, apiKey),

  createPolicy: (policy: Policy, apiKey: string) =>
    apiFetch<Policy>(
      "/policies",
      { method: "POST", body: JSON.stringify(policy) },
      apiKey
    ),

  deletePolicy: (tenantId: string, route: string, apiKey: string) =>
    apiFetch<void>(
      `/policies?tenantId=${encodeURIComponent(
        tenantId
      )}&route=${encodeURIComponent(route)}`,
      { method: "DELETE" },
      apiKey
    ),

  evaluate: (req: EvaluateRequest, apiKey: string) =>
    apiFetch<EvaluateResponse>(
      "/evaluate",
      { method: "POST", body: JSON.stringify(req) },
      apiKey
    ),

  createAPIKey: (tenantId: string, role: string, apiKey: string) =>
    apiFetch<APIKey>(
      "/api-keys",
      { method: "POST", body: JSON.stringify({ tenantId, role }) },
      apiKey
    ),

  getMetricsRaw: () => fetch(`${API_BASE}/metrics`).then((r) => r.text()),
};
