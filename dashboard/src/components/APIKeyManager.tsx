"use client";

import { useState } from "react";
import { api, DEFAULT_ADMIN_KEY, type APIKey } from "@/lib/api";
import { Key, Plus, Copy, Check } from "lucide-react";

export function APIKeyManager() {
  const [tenantId, setTenantId] = useState("t-new-tenant");
  const [role, setRole] = useState("tenant");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [keys, setKeys] = useState<APIKey[]>([]);
  const [copiedIdx, setCopiedIdx] = useState<number | null>(null);

  const createKey = async () => {
    setLoading(true);
    setError(null);
    try {
      const newKey = await api.createAPIKey(tenantId, role, DEFAULT_ADMIN_KEY);
      setKeys((prev) => [newKey, ...prev]);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to create key");
    }
    setLoading(false);
  };

  const copyKey = (key: string, idx: number) => {
    navigator.clipboard.writeText(key);
    setCopiedIdx(idx);
    setTimeout(() => setCopiedIdx(null), 2000);
  };

  return (
    <div className="space-y-6">
      {/* Create Form */}
      <div className="rounded-xl border border-[var(--border)] bg-[var(--card)] p-5">
        <h3 className="text-sm font-medium text-[var(--muted-foreground)] mb-4">
          Generate New API Key
        </h3>
        <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
          <div>
            <label className="block text-xs text-[var(--muted-foreground)] mb-1.5">
              Tenant ID
            </label>
            <input
              type="text"
              value={tenantId}
              onChange={(e) => setTenantId(e.target.value)}
              className="w-full px-3 py-2 rounded-lg bg-[var(--background)] border border-[var(--border)] text-sm focus:outline-none focus:border-[var(--accent)]"
            />
          </div>
          <div>
            <label className="block text-xs text-[var(--muted-foreground)] mb-1.5">
              Role
            </label>
            <select
              value={role}
              onChange={(e) => setRole(e.target.value)}
              className="w-full px-3 py-2 rounded-lg bg-[var(--background)] border border-[var(--border)] text-sm focus:outline-none focus:border-[var(--accent)]"
            >
              <option value="tenant">Tenant</option>
              <option value="admin">Admin</option>
            </select>
          </div>
          <div className="flex items-end">
            <button
              onClick={createKey}
              disabled={loading}
              className="flex items-center gap-2 px-4 py-2 rounded-lg bg-[var(--accent)] text-white text-sm font-medium hover:bg-[var(--accent-light)] disabled:opacity-50 transition-colors"
            >
              <Plus className="w-4 h-4" />
              {loading ? "Creating..." : "Generate Key"}
            </button>
          </div>
        </div>
      </div>

      {error && (
        <div className="px-4 py-3 rounded-lg bg-[var(--danger)]/10 border border-[var(--danger)]/20 text-sm text-[var(--danger)]">
          {error}
        </div>
      )}

      {/* Generated Keys */}
      <div className="rounded-xl border border-[var(--border)] bg-[var(--card)] overflow-hidden">
        <div className="px-5 py-3 border-b border-[var(--border)]">
          <h3 className="text-sm font-medium text-[var(--muted-foreground)]">
            Generated Keys (this session)
          </h3>
        </div>
        {keys.length === 0 ? (
          <div className="flex flex-col items-center justify-center py-12 text-sm text-[var(--muted-foreground)]">
            <Key className="w-8 h-8 mb-2 opacity-30" />
            No keys generated yet
          </div>
        ) : (
          <div className="divide-y divide-[var(--border)]">
            {keys.map((k, idx) => (
              <div
                key={idx}
                className="flex items-center justify-between px-5 py-3 hover:bg-[var(--muted)]/30"
              >
                <div className="space-y-1">
                  <div className="flex items-center gap-2">
                    <span className="font-mono text-sm text-[var(--accent-light)]">
                      {k.key}
                    </span>
                    <button
                      onClick={() => copyKey(k.key, idx)}
                      className="p-1 rounded hover:bg-[var(--muted)] transition-colors"
                    >
                      {copiedIdx === idx ? (
                        <Check className="w-3.5 h-3.5 text-[var(--success)]" />
                      ) : (
                        <Copy className="w-3.5 h-3.5 text-[var(--muted-foreground)]" />
                      )}
                    </button>
                  </div>
                  <div className="flex items-center gap-3 text-xs text-[var(--muted-foreground)]">
                    <span>
                      Tenant:{" "}
                      <span className="font-mono">{k.tenantId}</span>
                    </span>
                    <span
                      className={`inline-flex px-1.5 py-0.5 rounded text-xs font-medium ${
                        k.role === "admin"
                          ? "bg-[var(--warning)]/15 text-[var(--warning)]"
                          : "bg-[var(--accent)]/15 text-[var(--accent-light)]"
                      }`}
                    >
                      {k.role}
                    </span>
                  </div>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>

      {/* Default Keys Info */}
      <div className="rounded-xl border border-[var(--border)] bg-[var(--card)] p-5">
        <h3 className="text-sm font-medium text-[var(--muted-foreground)] mb-3">
          Default Seeded Keys
        </h3>
        <div className="space-y-2 text-xs font-mono">
          {[
            { key: "txk_admin_master_key", tenant: "admin", role: "admin" },
            { key: "txk_t-free-01", tenant: "t-free-01", role: "tenant" },
            { key: "txk_t-pro-01", tenant: "t-pro-01", role: "tenant" },
            { key: "txk_t-ent-01", tenant: "t-ent-01", role: "tenant" },
          ].map((k) => (
            <div
              key={k.key}
              className="flex items-center gap-3 px-3 py-2 rounded-lg bg-[var(--background)]"
            >
              <span className="text-[var(--accent-light)]">{k.key}</span>
              <span className="text-[var(--muted-foreground)]">→</span>
              <span className="text-[var(--muted-foreground)]">
                {k.tenant}
              </span>
              <span
                className={`px-1.5 py-0.5 rounded ${
                  k.role === "admin"
                    ? "bg-[var(--warning)]/15 text-[var(--warning)]"
                    : "bg-[var(--accent)]/15 text-[var(--accent-light)]"
                }`}
              >
                {k.role}
              </span>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
