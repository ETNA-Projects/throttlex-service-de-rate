"use client";

import { useEffect, useState, useCallback, useRef } from "react";
import { api } from "@/lib/api";
import { parsePrometheusMetrics, type ParsedMetrics } from "@/lib/metrics";
import {
  RequestsByStatusChart,
  AllowedBlockedChart,
  LatencyHistogramChart,
  LiveRequestsChart,
} from "@/components/Charts";
import { StatusCard } from "@/components/StatusCard";
import { Activity, Shield, Clock, Heart, AlertTriangle } from "lucide-react";

interface TimeSeriesPoint {
  time: string;
  total: number;
  blocked: number;
}

const EMPTY_METRICS: ParsedMetrics = {
  totalRequests: 0,
  requestsByStatus: {},
  requestsByPath: {},
  avgDuration: 0,
  histogramBuckets: [],
};

export default function Home() {
  const [metrics, setMetrics] = useState<ParsedMetrics>(EMPTY_METRICS);
  const [health, setHealth] = useState<{ status: string; redis: string } | null>(null);
  const [history, setHistory] = useState<TimeSeriesPoint[]>([]);
  const [error, setError] = useState<string | null>(null);
  const prevTotal = useRef(0);
  const prevBlocked = useRef(0);

  const fetchData = useCallback(async () => {
    try {
      const [metricsRaw, healthData] = await Promise.all([
        api.getMetricsRaw(),
        api.health(),
      ]);
      const parsed = parsePrometheusMetrics(metricsRaw);
      setMetrics(parsed);
      setHealth(healthData);
      setError(null);

      const now = new Date().toLocaleTimeString("fr-FR", {
        hour: "2-digit",
        minute: "2-digit",
        second: "2-digit",
      });
      const newTotal = parsed.totalRequests;
      const newBlocked = parsed.requestsByStatus["429"] || 0;
      const deltaTotal = Math.max(0, newTotal - prevTotal.current);
      const deltaBlocked = Math.max(0, newBlocked - prevBlocked.current);
      prevTotal.current = newTotal;
      prevBlocked.current = newBlocked;

      setHistory((prev) => [
        ...prev.slice(-29),
        { time: now, total: deltaTotal, blocked: deltaBlocked },
      ]);
    } catch {
      setError("Cannot connect to ThrottleX backend. Is it running on :8080?");
    }
  }, []);

  useEffect(() => {
    fetchData();
    const interval = setInterval(fetchData, 2000);
    return () => clearInterval(interval);
  }, [fetchData]);

  const blocked429 = metrics.requestsByStatus["429"] || 0;
  const blockRate =
    metrics.totalRequests > 0
      ? ((blocked429 / metrics.totalRequests) * 100).toFixed(1)
      : "0.0";

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">Overview</h1>
        <p className="text-sm text-[var(--muted-foreground)] mt-1">
          Real-time monitoring of your ThrottleX instance
        </p>
      </div>

      {error && (
        <div className="flex items-center gap-3 px-4 py-3 rounded-xl bg-[var(--danger)]/10 border border-[var(--danger)]/20">
          <AlertTriangle className="w-4 h-4 text-[var(--danger)]" />
          <span className="text-sm text-[var(--danger)]">{error}</span>
        </div>
      )}

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <StatusCard
          title="Total Requests"
          value={metrics.totalRequests.toLocaleString()}
          subtitle="All time"
          icon={<Activity className="w-5 h-5 text-[var(--accent-light)]" />}
        />
        <StatusCard
          title="Rate Limited"
          value={blocked429.toLocaleString()}
          subtitle={`${blockRate}% block rate`}
          icon={<Shield className="w-5 h-5 text-[var(--danger)]" />}
          color="danger"
        />
        <StatusCard
          title="Avg Latency"
          value={`${(metrics.avgDuration * 1000).toFixed(1)}ms`}
          subtitle="Request duration"
          icon={<Clock className="w-5 h-5 text-[var(--warning)]" />}
          color="warning"
        />
        <StatusCard
          title="Health"
          value={health?.status === "ok" ? "Healthy" : "Down"}
          subtitle={`Redis: ${health?.redis || "unknown"}`}
          icon={<Heart className="w-5 h-5 text-[var(--success)]" />}
          color={health?.status === "ok" ? "success" : "danger"}
        />
      </div>

      <LiveRequestsChart history={history} />

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
        <RequestsByStatusChart metrics={metrics} />
        <AllowedBlockedChart metrics={metrics} />
        <LatencyHistogramChart metrics={metrics} />
      </div>
    </div>
  );
}
