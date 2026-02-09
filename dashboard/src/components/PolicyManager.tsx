"use client";

import { useState, useEffect } from "react";
import { api, DEFAULT_ADMIN_KEY, type Policy } from "@/lib/api";
import { Plus, Trash2, Shield, RefreshCw } from "lucide-react";

export function PolicyManager() {
  const [tenantId, setTenantId] = useState("t-free-01");
  const [policies, setPolicies] = useState<Policy[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [showCreate, setShowCreate] = useState(false);

  // New policy form
  const [form, setForm] = useState<Policy>({
    tenantId: "t-free-01",
    scope: "TENANT_ROUTE",
    algorithm: "FIXED_WINDOW",
    limit: 100,
    windowSeconds: 60,
    route: "/api/resource",
  });

  const fetchPolicies = async () => {
    setLoading(true);
    setError(null);
    try {
      const data = await api.getPolicies(tenantId, DEFAULT_ADMIN_KEY);
      setPolicies(Array.isArray(data) ? data : []);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to fetch");
      setPolicies([]);
    }
    setLoading(false);
  };

  useEffect(() => {
    fetchPolicies();
  }, [tenantId]);

  const createPolicy = async () => {
    try {
      await api.createPolicy({ ...form, tenantId }, DEFAULT_ADMIN_KEY);
      setShowCreate(false);
      fetchPolicies();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Create failed");
    }
  };

  const deletePolicy = async (route: string) => {
    try {
      await api.deletePolicy(tenantId, route, DEFAULT_ADMIN_KEY);
      fetchPolicies();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Delete failed");
    }
  };

  return (
    <div className="space-y-6">
      {/* Tenant Selector */}
      <div className="flex items-center gap-4">
        <div className="flex-1">
          <label className="block text-xs text-[var(--muted-foreground)] mb-1.5">
            Tenant ID
          </label>
          <div className="flex gap-2">
            <input
              type="text"
              value={tenantId}
              onChange={(e) => setTenantId(e.target.value)}
              className="w-full max-w-xs px-3 py-2 rounded-lg bg-[var(--background)] border border-[var(--border)] text-sm focus:outline-none focus:border-[var(--accent)]"
            />
            <button
              onClick={fetchPolicies}
              className="flex items-center gap-2 px-3 py-2 rounded-lg border border-[var(--border)] text-sm hover:bg-[var(--muted)] transition-colors"
            >
              <RefreshCw className="w-3.5 h-3.5" />
              Refresh
            </button>
          </div>
        </div>
        <button
          onClick={() => setShowCreate(!showCreate)}
          className="flex items-center gap-2 px-4 py-2 mt-5 rounded-lg bg-[var(--accent)] text-white text-sm font-medium hover:bg-[var(--accent-light)] transition-colors"
        >
          <Plus className="w-4 h-4" />
          New Policy
        </button>
      </div>

      {error && (
        <div className="px-4 py-3 rounded-lg bg-[var(--danger)]/10 border border-[var(--danger)]/20 text-sm text-[var(--danger)]">
          {error}
        </div>
      )}

      {/* Create Form */}
      {showCreate && (
        <div className="rounded-xl border border-[var(--accent)]/30 bg-[var(--card)] p-5 space-y-4">
          <h3 className="text-sm font-medium">Create New Policy</h3>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div>
              <label className="block text-xs text-[var(--muted-foreground)] mb-1.5">
                Algorithm
              </label>
              <select
                value={form.algorithm}
                onChange={(e) =>
                  setForm({ ...form, algorithm: e.target.value })
                }
                className="w-full px-3 py-2 rounded-lg bg-[var(--background)] border border-[var(--border)] text-sm focus:outline-none focus:border-[var(--accent)]"
              >
                <option value="FIXED_WINDOW">Fixed Window</option>
                <option value="TOKEN_BUCKET">Token Bucket</option>
              </select>
            </div>
            <div>
              <label className="block text-xs text-[var(--muted-foreground)] mb-1.5">
                Route
              </label>
              <input
                type="text"
                value={form.route}
                onChange={(e) => setForm({ ...form, route: e.target.value })}
                className="w-full px-3 py-2 rounded-lg bg-[var(--background)] border border-[var(--border)] text-sm focus:outline-none focus:border-[var(--accent)]"
              />
            </div>
            <div>
              <label className="block text-xs text-[var(--muted-foreground)] mb-1.5">
                Limit
              </label>
              <input
                type="number"
                value={form.limit}
                onChange={(e) =>
                  setForm({ ...form, limit: parseInt(e.target.value) || 0 })
                }
                className="w-full px-3 py-2 rounded-lg bg-[var(--background)] border border-[var(--border)] text-sm focus:outline-none focus:border-[var(--accent)]"
              />
            </div>
            <div>
              <label className="block text-xs text-[var(--muted-foreground)] mb-1.5">
                Window (seconds)
              </label>
              <input
                type="number"
                value={form.windowSeconds}
                onChange={(e) =>
                  setForm({
                    ...form,
                    windowSeconds: parseInt(e.target.value) || 0,
                  })
                }
                className="w-full px-3 py-2 rounded-lg bg-[var(--background)] border border-[var(--border)] text-sm focus:outline-none focus:border-[var(--accent)]"
              />
            </div>
            <div>
              <label className="block text-xs text-[var(--muted-foreground)] mb-1.5">
                Scope
              </label>
              <select
                value={form.scope}
                onChange={(e) => setForm({ ...form, scope: e.target.value })}
                className="w-full px-3 py-2 rounded-lg bg-[var(--background)] border border-[var(--border)] text-sm focus:outline-none focus:border-[var(--accent)]"
              >
                <option value="TENANT_ROUTE">Route</option>
                <option value="TENANT">Global</option>
              </select>
            </div>
          </div>
          <div className="flex gap-2 pt-2">
            <button
              onClick={createPolicy}
              className="px-4 py-2 rounded-lg bg-[var(--accent)] text-white text-sm font-medium hover:bg-[var(--accent-light)] transition-colors"
            >
              Create
            </button>
            <button
              onClick={() => setShowCreate(false)}
              className="px-4 py-2 rounded-lg border border-[var(--border)] text-sm hover:bg-[var(--muted)] transition-colors"
            >
              Cancel
            </button>
          </div>
        </div>
      )}

      {/* Policies List */}
      <div className="rounded-xl border border-[var(--border)] bg-[var(--card)] overflow-hidden">
        <div className="px-5 py-3 border-b border-[var(--border)]">
          <h3 className="text-sm font-medium text-[var(--muted-foreground)]">
            Policies for{" "}
            <span className="text-[var(--foreground)] font-mono">
              {tenantId}
            </span>
          </h3>
        </div>
        {loading ? (
          <div className="flex items-center justify-center py-12 text-sm text-[var(--muted-foreground)]">
            Loading...
          </div>
        ) : policies.length === 0 ? (
          <div className="flex flex-col items-center justify-center py-12 text-sm text-[var(--muted-foreground)]">
            <Shield className="w-8 h-8 mb-2 opacity-30" />
            No policies found
          </div>
        ) : (
          <table className="w-full text-sm">
            <thead className="bg-[var(--background)]">
              <tr className="text-left text-xs text-[var(--muted-foreground)]">
                <th className="px-5 py-2 font-medium">Route</th>
                <th className="px-5 py-2 font-medium">Algorithm</th>
                <th className="px-5 py-2 font-medium">Limit</th>
                <th className="px-5 py-2 font-medium">Window</th>
                <th className="px-5 py-2 font-medium">Scope</th>
                <th className="px-5 py-2 font-medium"></th>
              </tr>
            </thead>
            <tbody>
              {policies.map((p, i) => (
                <tr
                  key={i}
                  className="border-t border-[var(--border)] hover:bg-[var(--muted)]/30"
                >
                  <td className="px-5 py-2.5 font-mono text-xs">
                    {p.route || "—"}
                  </td>
                  <td className="px-5 py-2.5">
                    <span
                      className={`inline-flex px-2 py-0.5 rounded text-xs font-medium ${
                        p.algorithm === "TOKEN_BUCKET"
                          ? "bg-[var(--accent)]/15 text-[var(--accent-light)]"
                          : "bg-[var(--success)]/15 text-[var(--success)]"
                      }`}
                    >
                      {p.algorithm}
                    </span>
                  </td>
                  <td className="px-5 py-2.5 font-mono">{p.limit}</td>
                  <td className="px-5 py-2.5">{p.windowSeconds}s</td>
                  <td className="px-5 py-2.5">{p.scope}</td>
                  <td className="px-5 py-2.5">
                    <button
                      onClick={() => p.route && deletePolicy(p.route)}
                      className="p-1.5 rounded-lg text-[var(--muted-foreground)] hover:text-[var(--danger)] hover:bg-[var(--danger)]/10 transition-colors"
                    >
                      <Trash2 className="w-3.5 h-3.5" />
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </div>
  );
}
