"use client";

import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  BarElement,
  PointElement,
  LineElement,
  ArcElement,
  Title,
  Tooltip,
  Legend,
  Filler,
} from "chart.js";
import { Bar, Doughnut, Line } from "react-chartjs-2";
import type { ParsedMetrics } from "@/lib/metrics";

ChartJS.register(
  CategoryScale,
  LinearScale,
  BarElement,
  PointElement,
  LineElement,
  ArcElement,
  Title,
  Tooltip,
  Legend,
  Filler
);

const chartDefaults = {
  responsive: true,
  maintainAspectRatio: false,
  plugins: {
    legend: {
      labels: { color: "#a1a1aa", font: { size: 11 } },
    },
  },
  scales: {
    x: {
      ticks: { color: "#a1a1aa", font: { size: 10 } },
      grid: { color: "rgba(39,39,42,0.5)" },
    },
    y: {
      ticks: { color: "#a1a1aa", font: { size: 10 } },
      grid: { color: "rgba(39,39,42,0.5)" },
    },
  },
};

export function RequestsByStatusChart({ metrics }: { metrics: ParsedMetrics }) {
  const statusEntries = Object.entries(metrics.requestsByStatus);
  const labels = statusEntries.map(([status]) => `HTTP ${status}`);
  const values = statusEntries.map(([, count]) => count);

  const colors = labels.map((l) => {
    if (l.startsWith("HTTP 2")) return "#22c55e";
    if (l.startsWith("HTTP 4")) return "#f59e0b";
    if (l.startsWith("HTTP 5")) return "#ef4444";
    return "#6d28d9";
  });

  return (
    <div className="rounded-xl border border-[var(--border)] bg-[var(--card)] p-5">
      <h3 className="text-sm font-medium text-[var(--muted-foreground)] mb-4">
        Requests by Status Code
      </h3>
      <div className="h-64">
        <Bar
          data={{
            labels,
            datasets: [
              {
                label: "Requests",
                data: values,
                backgroundColor: colors,
                borderRadius: 6,
              },
            ],
          }}
          options={{
            ...chartDefaults,
            plugins: {
              ...chartDefaults.plugins,
              legend: { display: false },
            },
          }}
        />
      </div>
    </div>
  );
}

export function AllowedBlockedChart({ metrics }: { metrics: ParsedMetrics }) {
  const allowed =
    (metrics.requestsByStatus["200"] || 0) +
    (metrics.requestsByStatus["201"] || 0);
  const blocked = metrics.requestsByStatus["429"] || 0;
  const errors =
    (metrics.requestsByStatus["500"] || 0) +
    (metrics.requestsByStatus["401"] || 0) +
    (metrics.requestsByStatus["403"] || 0);

  return (
    <div className="rounded-xl border border-[var(--border)] bg-[var(--card)] p-5">
      <h3 className="text-sm font-medium text-[var(--muted-foreground)] mb-4">
        Allowed vs Blocked
      </h3>
      <div className="h-64 flex items-center justify-center">
        <Doughnut
          data={{
            labels: ["Allowed", "Rate Limited (429)", "Errors"],
            datasets: [
              {
                data: [allowed, blocked, errors],
                backgroundColor: ["#22c55e", "#ef4444", "#f59e0b"],
                borderColor: "#18181b",
                borderWidth: 3,
              },
            ],
          }}
          options={{
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
              legend: {
                position: "bottom",
                labels: { color: "#a1a1aa", font: { size: 11 }, padding: 16 },
              },
            },
          }}
        />
      </div>
    </div>
  );
}

export function LatencyHistogramChart({
  metrics,
}: {
  metrics: ParsedMetrics;
}) {
  const sorted = [...metrics.histogramBuckets].sort(
    (a, b) => parseFloat(a.le) - parseFloat(b.le)
  );
  const labels = sorted.map((b) =>
    b.le === "+Inf" ? "∞" : `${parseFloat(b.le) * 1000}ms`
  );
  const values = sorted.map((b) => b.count);

  return (
    <div className="rounded-xl border border-[var(--border)] bg-[var(--card)] p-5">
      <h3 className="text-sm font-medium text-[var(--muted-foreground)] mb-4">
        Latency Distribution
      </h3>
      <div className="h-64">
        <Line
          data={{
            labels,
            datasets: [
              {
                label: "Cumulative Requests",
                data: values,
                borderColor: "#8b5cf6",
                backgroundColor: "rgba(139,92,246,0.1)",
                fill: true,
                tension: 0.3,
                pointRadius: 3,
                pointBackgroundColor: "#8b5cf6",
              },
            ],
          }}
          options={chartDefaults}
        />
      </div>
    </div>
  );
}

interface TimeSeriesPoint {
  time: string;
  total: number;
  blocked: number;
}

export function LiveRequestsChart({ history }: { history: TimeSeriesPoint[] }) {
  return (
    <div className="rounded-xl border border-[var(--border)] bg-[var(--card)] p-5">
      <div className="flex items-center justify-between mb-4">
        <h3 className="text-sm font-medium text-[var(--muted-foreground)]">
          Live Requests
        </h3>
        <div className="flex items-center gap-1">
          <div className="w-2 h-2 rounded-full bg-[var(--success)] animate-pulse" />
          <span className="text-xs text-[var(--muted-foreground)]">Live</span>
        </div>
      </div>
      <div className="h-64">
        <Line
          data={{
            labels: history.map((p) => p.time),
            datasets: [
              {
                label: "Total",
                data: history.map((p) => p.total),
                borderColor: "#8b5cf6",
                backgroundColor: "rgba(139,92,246,0.1)",
                fill: true,
                tension: 0.4,
                pointRadius: 0,
              },
              {
                label: "Blocked (429)",
                data: history.map((p) => p.blocked),
                borderColor: "#ef4444",
                backgroundColor: "rgba(239,68,68,0.1)",
                fill: true,
                tension: 0.4,
                pointRadius: 0,
              },
            ],
          }}
          options={{
            ...chartDefaults,
            animation: { duration: 0 },
          }}
        />
      </div>
    </div>
  );
}
