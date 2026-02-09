"use client";

import { useState } from "react";
import { api, type EvaluateResponse } from "@/lib/api";
import { Zap, CheckCircle, XCircle } from "lucide-react";

interface LogEntry {
  id: number;
  tenantId: string;
  route: string;
  allowed: boolean;
  remaining: number;
  limit: number;
  timestamp: Date;
}

export function EvaluateTester() {
  const [tenantId, setTenantId] = useState("t-free-01");
  const [route, setRoute] = useState("/api/resource");
  const [apiKey, setApiKey] = useState("txk_t-free-01");
  const [burstCount, setBurstCount] = useState(1);
  const [loading, setLoading] = useState(false);
  const [logs, setLogs] = useState<LogEntry[]>([]);
  const [counter, setCounter] = useState(0);

  const sendRequests = async () => {
    setLoading(true);
    const newLogs: LogEntry[] = [];

    for (let i = 0; i < burstCount; i++) {
      try {
        const res: EvaluateResponse = await api.evaluate(
          { tenantId, route },
          apiKey
        );
        newLogs.push({
          id: counter + i,
          tenantId,
          route,
          allowed: res.allow,
          remaining: res.remaining,
          limit: res.limit,
          timestamp: new Date(),
        });
      } catch (err) {
        newLogs.push({
          id: counter + i,
          tenantId,
          route,
          allowed: false,
          remaining: 0,
          limit: 0,
          timestamp: new Date(),
        });
      }
    }

    setCounter((c) => c + burstCount);
    setLogs((prev) => [...newLogs.reverse(), ...prev].slice(0, 100));
    setLoading(false);
  };

  const allowedCount = logs.filter((l) => l.allowed).length;
  const blockedCount = logs.filter((l) => !l.allowed).length;

  return (
    <div className="space-y-6">
      {/* Input Form */}
      <div className="rounded-xl border border-[var(--border)] bg-[var(--card)] p-5">
        <h3 className="text-sm font-medium text-[var(--muted-foreground)] mb-4">
          Send Evaluate Request
        </h3>
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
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
              Route
            </label>
            <input
              type="text"
              value={route}
              onChange={(e) => setRoute(e.target.value)}
              className="w-full px-3 py-2 rounded-lg bg-[var(--background)] border border-[var(--border)] text-sm focus:outline-none focus:border-[var(--accent)]"
            />
          </div>
          <div>
            <label className="block text-xs text-[var(--muted-foreground)] mb-1.5">
              API Key
            </label>
            <input
              type="text"
              value={apiKey}
              onChange={(e) => setApiKey(e.target.value)}
              className="w-full px-3 py-2 rounded-lg bg-[var(--background)] border border-[var(--border)] text-sm focus:outline-none focus:border-[var(--accent)] font-mono text-xs"
            />
          </div>
          <div>
            <label className="block text-xs text-[var(--muted-foreground)] mb-1.5">
              Burst Count
            </label>
            <div className="flex gap-2">
              <input
                type="number"
                min={1}
                max={100}
                value={burstCount}
                onChange={(e) => setBurstCount(parseInt(e.target.value) || 1)}
                className="w-full px-3 py-2 rounded-lg bg-[var(--background)] border border-[var(--border)] text-sm focus:outline-none focus:border-[var(--accent)]"
              />
              <button
                onClick={sendRequests}
                disabled={loading}
                className="flex items-center gap-2 px-4 py-2 rounded-lg bg-[var(--accent)] text-white text-sm font-medium hover:bg-[var(--accent-light)] disabled:opacity-50 transition-colors whitespace-nowrap"
              >
                <Zap className="w-4 h-4" />
                {loading ? "Sending..." : "Send"}
              </button>
            </div>
          </div>
        </div>
      </div>

      {/* Stats Bar */}
      {logs.length > 0 && (
        <div className="flex gap-4">
          <div className="flex items-center gap-2 px-3 py-1.5 rounded-lg bg-[var(--success)]/10 border border-[var(--success)]/20">
            <CheckCircle className="w-3.5 h-3.5 text-[var(--success)]" />
            <span className="text-sm font-medium text-[var(--success)]">
              {allowedCount} Allowed
            </span>
          </div>
          <div className="flex items-center gap-2 px-3 py-1.5 rounded-lg bg-[var(--danger)]/10 border border-[var(--danger)]/20">
            <XCircle className="w-3.5 h-3.5 text-[var(--danger)]" />
            <span className="text-sm font-medium text-[var(--danger)]">
              {blockedCount} Blocked
            </span>
          </div>
        </div>
      )}

      {/* Live Feed */}
      <div className="rounded-xl border border-[var(--border)] bg-[var(--card)] overflow-hidden">
        <div className="px-5 py-3 border-b border-[var(--border)] flex items-center justify-between">
          <h3 className="text-sm font-medium text-[var(--muted-foreground)]">
            Request Log
          </h3>
          {logs.length > 0 && (
            <button
              onClick={() => {
                setLogs([]);
                setCounter(0);
              }}
              className="text-xs text-[var(--muted-foreground)] hover:text-[var(--foreground)]"
            >
              Clear
            </button>
          )}
        </div>
        <div className="max-h-96 overflow-y-auto">
          {logs.length === 0 ? (
            <div className="flex items-center justify-center py-12 text-sm text-[var(--muted-foreground)]">
              No requests yet. Send one above ↑
            </div>
          ) : (
            <table className="w-full text-sm">
              <thead className="bg-[var(--background)]">
                <tr className="text-left text-xs text-[var(--muted-foreground)]">
                  <th className="px-5 py-2 font-medium">Status</th>
                  <th className="px-5 py-2 font-medium">Tenant</th>
                  <th className="px-5 py-2 font-medium">Route</th>
                  <th className="px-5 py-2 font-medium">Remaining</th>
                  <th className="px-5 py-2 font-medium">Time</th>
                </tr>
              </thead>
              <tbody>
                {logs.map((log) => (
                  <tr
                    key={log.id}
                    className="border-t border-[var(--border)] hover:bg-[var(--muted)]/30"
                  >
                    <td className="px-5 py-2.5">
                      {log.allowed ? (
                        <span className="inline-flex items-center gap-1.5 text-[var(--success)]">
                          <CheckCircle className="w-3.5 h-3.5" />
                          Allowed
                        </span>
                      ) : (
                        <span className="inline-flex items-center gap-1.5 text-[var(--danger)]">
                          <XCircle className="w-3.5 h-3.5" />
                          Blocked
                        </span>
                      )}
                    </td>
                    <td className="px-5 py-2.5 font-mono text-xs">
                      {log.tenantId}
                    </td>
                    <td className="px-5 py-2.5 font-mono text-xs">
                      {log.route}
                    </td>
                    <td className="px-5 py-2.5">
                      {log.remaining}/{log.limit}
                    </td>
                    <td className="px-5 py-2.5 text-[var(--muted-foreground)] text-xs">
                      {log.timestamp.toLocaleTimeString()}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
      </div>
    </div>
  );
}
