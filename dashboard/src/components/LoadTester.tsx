"use client";

import { useState, useRef, useCallback, useEffect } from "react";
import {
  api,
  DEFAULT_ADMIN_KEY,
  type EvaluateResponse,
  type Policy,
} from "@/lib/api";
import {
  Flame,
  Play,
  Square,
  RotateCcw,
  TrendingUp,
  ShieldAlert,
  Timer,
  Zap,
  ChevronDown,
  ChevronUp,
  AlertTriangle,
  CheckCircle,
  Shield,
  Loader2,
  Info,
} from "lucide-react";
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
import { Line, Bar, Doughnut } from "react-chartjs-2";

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
  Filler,
);

// ── Types ──────────────────────────────────────────────────────────────────────

interface LoadTestConfig {
  tenantId: string;
  route: string;
  apiKey: string;
  requestsPerSecond: number;
  durationSeconds: number;
  concurrency: number;
}

interface RequestResult {
  timestamp: number;
  allowed: boolean;
  latencyMs: number;
  error: boolean;
}

interface SecondBucket {
  second: number;
  label: string;
  total: number;
  allowed: number;
  blocked: number;
  errors: number;
  avgLatency: number;
  p99Latency: number;
  minLatency: number;
  maxLatency: number;
  latencies: number[];
}

interface TestSummary {
  totalRequests: number;
  totalAllowed: number;
  totalBlocked: number;
  totalErrors: number;
  avgLatency: number;
  p50Latency: number;
  p95Latency: number;
  p99Latency: number;
  minLatency: number;
  maxLatency: number;
  throughput: number;
  elapsedSeconds: number;
  blockRate: number;
}

type TestStatus = "idle" | "running" | "finished" | "stopped";

// ── Presets ────────────────────────────────────────────────────────────────────

const PRESETS = [
  {
    name: "Light",
    icon: "💡",
    rps: 5,
    duration: 10,
    concurrency: 2,
    desc: "5 req/s for 10s",
  },
  {
    name: "Medium",
    icon: "⚡",
    rps: 20,
    duration: 15,
    concurrency: 5,
    desc: "20 req/s for 15s",
  },
  {
    name: "Heavy",
    icon: "🔥",
    rps: 50,
    duration: 20,
    concurrency: 10,
    desc: "50 req/s for 20s",
  },
  {
    name: "Stress",
    icon: "💀",
    rps: 100,
    duration: 30,
    concurrency: 20,
    desc: "100 req/s for 30s",
  },
  {
    name: "Burst",
    icon: "💥",
    rps: 200,
    duration: 5,
    concurrency: 30,
    desc: "200 req/s for 5s",
  },
];

// ── Helpers ────────────────────────────────────────────────────────────────────

function percentile(sorted: number[], p: number): number {
  if (sorted.length === 0) return 0;
  const idx = Math.ceil((p / 100) * sorted.length) - 1;
  return sorted[Math.max(0, idx)];
}

function sleep(ms: number): Promise<void> {
  return new Promise((r) => setTimeout(r, ms));
}

// ── Chart defaults ─────────────────────────────────────────────────────────────

const darkChartOpts = {
  responsive: true,
  maintainAspectRatio: false,
  animation: { duration: 0 } as const,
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
      beginAtZero: true,
    },
  },
};

// ── Component ──────────────────────────────────────────────────────────────────

export function LoadTester() {
  // Config
  const [config, setConfig] = useState<LoadTestConfig>({
    tenantId: "t-free-01",
    route: "/api/resource",
    apiKey: "txk_t-free-01",
    requestsPerSecond: 20,
    durationSeconds: 15,
    concurrency: 5,
  });
  const [showAdvanced, setShowAdvanced] = useState(false);
  const [activePreset, setActivePreset] = useState<string | null>("Medium");

  // Policy detection
  const [policyStatus, setPolicyStatus] = useState<
    "loading" | "none" | "found" | "error"
  >("loading");
  const [currentPolicy, setCurrentPolicy] = useState<Policy | null>(null);
  const [creatingPolicy, setCreatingPolicy] = useState(false);

  // Check if a policy exists for the current tenant+route
  const checkPolicy = useCallback(
    async (tenantId: string) => {
      setPolicyStatus("loading");
      try {
        const policies = await api.getPolicies(tenantId, DEFAULT_ADMIN_KEY);
        const arr = Array.isArray(policies) ? policies : [];
        const match = arr.find((p) => p.route === config.route || !p.route);
        if (match) {
          setPolicyStatus("found");
          setCurrentPolicy(match);
        } else {
          setPolicyStatus("none");
          setCurrentPolicy(null);
        }
      } catch {
        setPolicyStatus("error");
        setCurrentPolicy(null);
      }
    },
    [config.route],
  );

  // Auto-check when tenant or route changes
  useEffect(() => {
    const timeout = setTimeout(() => checkPolicy(config.tenantId), 300);
    return () => clearTimeout(timeout);
  }, [config.tenantId, config.route, checkPolicy]);

  // Quick-create a demo policy
  const quickCreatePolicy = useCallback(
    async (limit: number, windowSeconds: number, algorithm: string) => {
      setCreatingPolicy(true);
      try {
        await api.createPolicy(
          {
            tenantId: config.tenantId,
            scope: "TENANT_ROUTE",
            algorithm,
            limit,
            windowSeconds,
            route: config.route,
          },
          DEFAULT_ADMIN_KEY,
        );
        await checkPolicy(config.tenantId);
      } catch (err) {
        console.error("Failed to create policy:", err);
        setPolicyStatus("error");
      }
      setCreatingPolicy(false);
    },
    [config.tenantId, config.route, checkPolicy],
  );

  // State
  const [status, setStatus] = useState<TestStatus>("idle");
  const [results, setResults] = useState<RequestResult[]>([]);
  const [buckets, setBuckets] = useState<SecondBucket[]>([]);
  const [summary, setSummary] = useState<TestSummary | null>(null);
  const [elapsed, setElapsed] = useState(0);
  const [liveCount, setLiveCount] = useState(0);

  // Refs for cancellation
  const abortRef = useRef(false);
  const startTimeRef = useRef(0);
  const resultsRef = useRef<RequestResult[]>([]);

  // Compute summary from results
  const computeSummary = useCallback(
    (res: RequestResult[], elapsedSec: number): TestSummary => {
      const latencies = res.map((r) => r.latencyMs).sort((a, b) => a - b);
      const total = res.length;
      const allowed = res.filter((r) => r.allowed && !r.error).length;
      const blocked = res.filter((r) => !r.allowed && !r.error).length;
      const errors = res.filter((r) => r.error).length;

      return {
        totalRequests: total,
        totalAllowed: allowed,
        totalBlocked: blocked,
        totalErrors: errors,
        avgLatency:
          total > 0 ? latencies.reduce((a, b) => a + b, 0) / total : 0,
        p50Latency: percentile(latencies, 50),
        p95Latency: percentile(latencies, 95),
        p99Latency: percentile(latencies, 99),
        minLatency: latencies[0] || 0,
        maxLatency: latencies[latencies.length - 1] || 0,
        throughput: elapsedSec > 0 ? total / elapsedSec : 0,
        elapsedSeconds: elapsedSec,
        blockRate: total > 0 ? (blocked / total) * 100 : 0,
      };
    },
    [],
  );

  // Compute second-by-second buckets
  const computeBuckets = useCallback(
    (res: RequestResult[], start: number): SecondBucket[] => {
      const map = new Map<number, RequestResult[]>();
      for (const r of res) {
        const sec = Math.floor((r.timestamp - start) / 1000);
        if (!map.has(sec)) map.set(sec, []);
        map.get(sec)!.push(r);
      }

      const maxSec = Math.max(...Array.from(map.keys()), 0);
      const result: SecondBucket[] = [];
      for (let s = 0; s <= maxSec; s++) {
        const items = map.get(s) || [];
        const latencies = items.map((i) => i.latencyMs).sort((a, b) => a - b);
        result.push({
          second: s,
          label: `${s}s`,
          total: items.length,
          allowed: items.filter((i) => i.allowed && !i.error).length,
          blocked: items.filter((i) => !i.allowed && !i.error).length,
          errors: items.filter((i) => i.error).length,
          avgLatency:
            latencies.length > 0
              ? latencies.reduce((a, b) => a + b, 0) / latencies.length
              : 0,
          p99Latency: percentile(latencies, 99),
          minLatency: latencies[0] || 0,
          maxLatency: latencies[latencies.length - 1] || 0,
          latencies,
        });
      }
      return result;
    },
    [],
  );

  // Single request sender
  const sendOneRequest = useCallback(
    async (cfg: LoadTestConfig): Promise<RequestResult> => {
      const t0 = performance.now();
      try {
        const res: EvaluateResponse = await api.evaluate(
          { tenantId: cfg.tenantId, route: cfg.route },
          cfg.apiKey,
        );
        return {
          timestamp: Date.now(),
          allowed: res.allow,
          latencyMs: performance.now() - t0,
          error: false,
        };
      } catch {
        return {
          timestamp: Date.now(),
          allowed: false,
          latencyMs: performance.now() - t0,
          error: true,
        };
      }
    },
    [],
  );

  // Update live data periodically
  useEffect(() => {
    if (status !== "running") return;
    const interval = setInterval(() => {
      const now = Date.now();
      const elSec = (now - startTimeRef.current) / 1000;
      setElapsed(elSec);
      setLiveCount(resultsRef.current.length);

      const currentBuckets = computeBuckets(
        resultsRef.current,
        startTimeRef.current,
      );
      setBuckets(currentBuckets);

      const liveSummary = computeSummary(resultsRef.current, elSec);
      setSummary(liveSummary);
    }, 250);
    return () => clearInterval(interval);
  }, [status, computeBuckets, computeSummary]);

  // Main load test runner
  // Uses precise tick-based pacing aligned to server-side window boundaries.
  // Each request is scheduled individually with a target timestamp to avoid
  // micro-bursts that would cause false rate-limit hits at window edges.
  const startTest = useCallback(async () => {
    abortRef.current = false;
    resultsRef.current = [];
    setResults([]);
    setBuckets([]);
    setSummary(null);
    setElapsed(0);
    setLiveCount(0);
    setStatus("running");

    // Wait until the next clean second boundary to align with server windows
    const nowMs = Date.now();
    const msUntilNextSecond = 1000 - (nowMs % 1000);
    await sleep(msUntilNextSecond + 50); // +50ms safety margin

    const start = Date.now();
    startTimeRef.current = start;
    const endTime = start + config.durationSeconds * 1000;

    // Interval between individual requests (in ms)
    const intervalMs = 1000 / config.requestsPerSecond;
    // How many requests can fly in parallel (sliding window of concurrency)
    const maxInFlight = config.concurrency;
    let inFlight = 0;
    let sent = 0;

    // Promise-based pacing: schedule each request at its exact target time
    const allDone: Promise<void>[] = [];

    const scheduleNext = () => {
      while (
        !abortRef.current &&
        Date.now() < endTime &&
        inFlight < maxInFlight
      ) {
        const targetTime = start + sent * intervalMs;
        const now = Date.now();
        const delay = Math.max(0, targetTime - now);

        if (delay > 50) break; // Don't schedule too far ahead

        inFlight++;
        sent++;

        const p = (async () => {
          if (delay > 0) await sleep(delay);
          const result = await sendOneRequest(config);
          resultsRef.current.push(result);
          inFlight--;
        })();
        allDone.push(p);
      }
    };

    // Main loop: schedule requests and yield control periodically
    while (Date.now() < endTime && !abortRef.current) {
      scheduleNext();
      // Yield to the browser event loop — short sleep to keep UI responsive
      await sleep(Math.max(1, intervalMs / 2));
    }

    // Wait for all in-flight requests to complete
    await Promise.all(allDone);
    // Final computation
    const finalElapsed = (Date.now() - start) / 1000;
    const finalBuckets = computeBuckets(resultsRef.current, start);
    const finalSummary = computeSummary(resultsRef.current, finalElapsed);

    setResults([...resultsRef.current]);
    setBuckets(finalBuckets);
    setSummary(finalSummary);
    setElapsed(finalElapsed);
    setLiveCount(resultsRef.current.length);
    setStatus(abortRef.current ? "stopped" : "finished");
  }, [config, sendOneRequest, computeBuckets, computeSummary]);

  const stopTest = useCallback(() => {
    abortRef.current = true;
  }, []);

  const resetTest = useCallback(() => {
    abortRef.current = true;
    resultsRef.current = [];
    setResults([]);
    setBuckets([]);
    setSummary(null);
    setElapsed(0);
    setLiveCount(0);
    setStatus("idle");
  }, []);

  const applyPreset = (preset: (typeof PRESETS)[number]) => {
    setActivePreset(preset.name);
    setConfig((c) => ({
      ...c,
      requestsPerSecond: preset.rps,
      durationSeconds: preset.duration,
      concurrency: preset.concurrency,
    }));
  };

  // ── Progress ───────────────────────────────────────────────────────────────
  const progress =
    status === "running"
      ? Math.min(100, (elapsed / config.durationSeconds) * 100)
      : status === "finished"
        ? 100
        : 0;

  // ── Render ─────────────────────────────────────────────────────────────────
  return (
    <div className="space-y-6">
      {/* ── Policy Status Banner ──────────────────────────────────────────── */}
      {policyStatus === "none" && (
        <div className="rounded-xl border border-[var(--warning)]/30 bg-[var(--warning)]/5 p-5 space-y-4">
          <div className="flex items-start gap-3">
            <AlertTriangle className="w-5 h-5 text-[var(--warning)] mt-0.5 shrink-0" />
            <div className="space-y-1">
              <h3 className="text-sm font-semibold text-[var(--warning)]">
                Aucune policy détectée
              </h3>
              <p className="text-sm text-[var(--muted-foreground)]">
                Le tenant{" "}
                <span className="font-mono text-[var(--foreground)]">
                  {config.tenantId}
                </span>{" "}
                n&apos;a pas de policy sur la route{" "}
                <span className="font-mono text-[var(--foreground)]">
                  {config.route}
                </span>
                .<br />
                <strong>
                  Sans policy, toutes les requêtes sont acceptées
                </strong>{" "}
                (pas de rate limiting). Créez une policy pour voir des requêtes
                bloquées.
              </p>
            </div>
          </div>
          <div className="flex flex-wrap gap-2 ml-8">
            <button
              onClick={() => quickCreatePolicy(10, 60, "FIXED_WINDOW")}
              disabled={creatingPolicy}
              className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-[var(--accent)] text-white text-xs font-medium hover:bg-[var(--accent-light)] disabled:opacity-50 transition-colors"
            >
              {creatingPolicy ? (
                <Loader2 className="w-3 h-3 animate-spin" />
              ) : (
                <Shield className="w-3 h-3" />
              )}
              10 req / 60s (très strict)
            </button>
            <button
              onClick={() => quickCreatePolicy(50, 60, "FIXED_WINDOW")}
              disabled={creatingPolicy}
              className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-[var(--warning)]/20 text-[var(--warning)] border border-[var(--warning)]/30 text-xs font-medium hover:bg-[var(--warning)]/30 disabled:opacity-50 transition-colors"
            >
              {creatingPolicy ? (
                <Loader2 className="w-3 h-3 animate-spin" />
              ) : (
                <Shield className="w-3 h-3" />
              )}
              50 req / 60s (modéré)
            </button>
            <button
              onClick={() => quickCreatePolicy(100, 60, "FIXED_WINDOW")}
              disabled={creatingPolicy}
              className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg border border-[var(--border)] text-xs font-medium hover:bg-[var(--muted)] disabled:opacity-50 transition-colors"
            >
              {creatingPolicy ? (
                <Loader2 className="w-3 h-3 animate-spin" />
              ) : (
                <Shield className="w-3 h-3" />
              )}
              100 req / 60s (souple)
            </button>
            <button
              onClick={() => quickCreatePolicy(20, 10, "TOKEN_BUCKET")}
              disabled={creatingPolicy}
              className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg border border-[var(--accent)]/30 text-[var(--accent-light)] text-xs font-medium hover:bg-[var(--accent)]/10 disabled:opacity-50 transition-colors"
            >
              {creatingPolicy ? (
                <Loader2 className="w-3 h-3 animate-spin" />
              ) : (
                <Zap className="w-3 h-3" />
              )}
              Token Bucket (20 tokens, 2/s refill)
            </button>
          </div>
        </div>
      )}

      {policyStatus === "found" && currentPolicy && (
        <div className="rounded-xl border border-[var(--success)]/30 bg-[var(--success)]/5 p-4 space-y-3">
          <div className="flex items-center gap-3">
            <CheckCircle className="w-5 h-5 text-[var(--success)] shrink-0" />
            <div className="flex items-center gap-3 flex-wrap">
              <span className="text-sm text-[var(--success)] font-medium">
                Policy active
              </span>
              <span className="px-2 py-0.5 rounded text-xs font-mono bg-[var(--background)] border border-[var(--border)]">
                {currentPolicy.algorithm}
              </span>
              <span className="text-sm text-[var(--muted-foreground)]">
                {currentPolicy.limit} req / {currentPolicy.windowSeconds}s
                {currentPolicy.burst ? ` · burst: ${currentPolicy.burst}` : ""}
              </span>
              <span className="text-xs text-[var(--muted-foreground)]">
                → Au-delà de {currentPolicy.limit} requêtes en{" "}
                {currentPolicy.windowSeconds}s, les suivantes seront{" "}
                <strong className="text-[var(--danger)]">bloquées</strong>
              </span>
            </div>
          </div>
          {currentPolicy.algorithm === "FIXED_WINDOW" &&
            currentPolicy.windowSeconds <= 5 && (
              <div className="flex items-start gap-2 ml-8 px-3 py-2 rounded-lg bg-[var(--background)] border border-[var(--border)]">
                <Info className="w-4 h-4 text-[var(--accent-light)] mt-0.5 shrink-0" />
                <p className="text-xs text-[var(--muted-foreground)]">
                  <strong className="text-[var(--foreground)]">
                    Window très courte ({currentPolicy.windowSeconds}s)
                  </strong>{" "}
                  — L&apos;algorithme FIXED_WINDOW découpe le temps en fenêtres
                  alignées sur l&apos;horloge serveur. Si vous envoyez
                  exactement {currentPolicy.limit} req/s, quelques requêtes
                  (~0.5%) peuvent être bloquées aux frontières de fenêtre
                  (latence réseau). C&apos;est normal. Pour un test exact,
                  utilisez une limite légèrement supérieure au débit, ou passez
                  en <strong>TOKEN_BUCKET</strong> qui n&apos;a pas ce problème.
                </p>
              </div>
            )}
        </div>
      )}

      {/* ── Config Panel ──────────────────────────────────────────────────── */}
      <div className="rounded-xl border border-[var(--border)] bg-[var(--card)] p-5">
        <div className="flex items-center justify-between mb-4">
          <h3 className="text-sm font-medium text-[var(--muted-foreground)] flex items-center gap-2">
            <Flame className="w-4 h-4 text-orange-500" />
            Load Test Configuration
          </h3>
          <div className="flex items-center gap-2">
            {status === "idle" && (
              <button
                onClick={startTest}
                className="flex items-center gap-2 px-4 py-2 rounded-lg bg-[var(--accent)] text-white text-sm font-medium hover:bg-[var(--accent-light)] transition-colors"
              >
                <Play className="w-4 h-4" />
                Start Load Test
              </button>
            )}
            {status === "running" && (
              <button
                onClick={stopTest}
                className="flex items-center gap-2 px-4 py-2 rounded-lg bg-[var(--danger)] text-white text-sm font-medium hover:opacity-80 transition-colors"
              >
                <Square className="w-4 h-4" />
                Stop
              </button>
            )}
            {(status === "finished" || status === "stopped") && (
              <div className="flex gap-2">
                <button
                  onClick={resetTest}
                  className="flex items-center gap-2 px-4 py-2 rounded-lg border border-[var(--border)] text-sm font-medium hover:bg-[var(--muted)] transition-colors"
                >
                  <RotateCcw className="w-4 h-4" />
                  Reset
                </button>
                <button
                  onClick={startTest}
                  className="flex items-center gap-2 px-4 py-2 rounded-lg bg-[var(--accent)] text-white text-sm font-medium hover:bg-[var(--accent-light)] transition-colors"
                >
                  <Play className="w-4 h-4" />
                  Re-run
                </button>
              </div>
            )}
          </div>
        </div>

        {/* Presets */}
        <div className="flex flex-wrap gap-2 mb-4">
          {PRESETS.map((p) => {
            const isActive = activePreset === p.name;
            return (
              <button
                key={p.name}
                onClick={() => applyPreset(p)}
                disabled={status === "running"}
                className={`flex items-center gap-1.5 px-3 py-1.5 rounded-lg border text-xs font-medium transition-all disabled:opacity-40 ${
                  isActive
                    ? "border-[var(--accent)] bg-[var(--accent)]/15 text-[var(--accent-light)] ring-1 ring-[var(--accent)]/30"
                    : "border-[var(--border)] hover:border-[var(--accent)]/50 hover:bg-[var(--accent)]/5"
                }`}
              >
                <span>{p.icon}</span>
                <span>{p.name}</span>
                <span
                  className={
                    isActive
                      ? "text-[var(--accent-light)]/70"
                      : "text-[var(--muted-foreground)]"
                  }
                >
                  ({p.desc})
                </span>
              </button>
            );
          })}
        </div>

        {/* Main fields */}
        <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
          <div>
            <label className="block text-xs text-[var(--muted-foreground)] mb-1.5">
              Tenant ID
            </label>
            <input
              type="text"
              value={config.tenantId}
              disabled={status === "running"}
              onChange={(e) =>
                setConfig({ ...config, tenantId: e.target.value })
              }
              className="w-full px-3 py-2 rounded-lg bg-[var(--background)] border border-[var(--border)] text-sm focus:outline-none focus:border-[var(--accent)] disabled:opacity-50"
            />
          </div>
          <div>
            <label className="block text-xs text-[var(--muted-foreground)] mb-1.5">
              Route
            </label>
            <input
              type="text"
              value={config.route}
              disabled={status === "running"}
              onChange={(e) => setConfig({ ...config, route: e.target.value })}
              className="w-full px-3 py-2 rounded-lg bg-[var(--background)] border border-[var(--border)] text-sm focus:outline-none focus:border-[var(--accent)] disabled:opacity-50"
            />
          </div>
          <div>
            <label className="block text-xs text-[var(--muted-foreground)] mb-1.5">
              API Key
            </label>
            <input
              type="text"
              value={config.apiKey}
              disabled={status === "running"}
              onChange={(e) => setConfig({ ...config, apiKey: e.target.value })}
              className="w-full px-3 py-2 rounded-lg bg-[var(--background)] border border-[var(--border)] text-sm focus:outline-none focus:border-[var(--accent)] disabled:opacity-50 font-mono text-xs"
            />
          </div>
        </div>

        {/* Advanced toggle */}
        <button
          onClick={() => setShowAdvanced(!showAdvanced)}
          className="flex items-center gap-1 mt-4 text-xs text-[var(--muted-foreground)] hover:text-[var(--foreground)] transition-colors"
        >
          {showAdvanced ? (
            <ChevronUp className="w-3 h-3" />
          ) : (
            <ChevronDown className="w-3 h-3" />
          )}
          Advanced Settings
        </button>

        {showAdvanced && (
          <div className="grid grid-cols-1 md:grid-cols-3 gap-4 mt-3 pt-3 border-t border-[var(--border)]">
            <div>
              <label className="block text-xs text-[var(--muted-foreground)] mb-1.5">
                Requests / second
              </label>
              <input
                type="number"
                min={1}
                max={500}
                value={config.requestsPerSecond}
                disabled={status === "running"}
                onChange={(e) => {
                  setActivePreset(null);
                  setConfig({
                    ...config,
                    requestsPerSecond: parseInt(e.target.value) || 1,
                  });
                }}
                className="w-full px-3 py-2 rounded-lg bg-[var(--background)] border border-[var(--border)] text-sm focus:outline-none focus:border-[var(--accent)] disabled:opacity-50"
              />
            </div>
            <div>
              <label className="block text-xs text-[var(--muted-foreground)] mb-1.5">
                Duration (seconds)
              </label>
              <input
                type="number"
                min={1}
                max={120}
                value={config.durationSeconds}
                disabled={status === "running"}
                onChange={(e) => {
                  setActivePreset(null);
                  setConfig({
                    ...config,
                    durationSeconds: parseInt(e.target.value) || 1,
                  });
                }}
                className="w-full px-3 py-2 rounded-lg bg-[var(--background)] border border-[var(--border)] text-sm focus:outline-none focus:border-[var(--accent)] disabled:opacity-50"
              />
            </div>
            <div>
              <label className="block text-xs text-[var(--muted-foreground)] mb-1.5">
                Concurrency (parallel requests)
              </label>
              <input
                type="number"
                min={1}
                max={50}
                value={config.concurrency}
                disabled={status === "running"}
                onChange={(e) => {
                  setActivePreset(null);
                  setConfig({
                    ...config,
                    concurrency: parseInt(e.target.value) || 1,
                  });
                }}
                className="w-full px-3 py-2 rounded-lg bg-[var(--background)] border border-[var(--border)] text-sm focus:outline-none focus:border-[var(--accent)] disabled:opacity-50"
              />
            </div>
          </div>
        )}
      </div>

      {/* ── Progress Bar ──────────────────────────────────────────────────── */}
      {status !== "idle" && (
        <div className="rounded-xl border border-[var(--border)] bg-[var(--card)] p-5">
          <div className="flex items-center justify-between mb-2">
            <div className="flex items-center gap-2">
              {status === "running" && (
                <div className="w-2 h-2 rounded-full bg-[var(--accent)] animate-pulse" />
              )}
              <span className="text-sm font-medium">
                {status === "running"
                  ? "Test in progress..."
                  : status === "finished"
                    ? "✅ Test completed"
                    : "⏹ Test stopped"}
              </span>
            </div>
            <span className="text-xs text-[var(--muted-foreground)]">
              {liveCount} requests · {elapsed.toFixed(1)}s elapsed
            </span>
          </div>
          <div className="w-full h-2 rounded-full bg-[var(--background)] overflow-hidden">
            <div
              className="h-full rounded-full transition-all duration-300"
              style={{
                width: `${progress}%`,
                background:
                  status === "running"
                    ? "linear-gradient(90deg, var(--accent), var(--accent-light))"
                    : status === "finished"
                      ? "var(--success)"
                      : "var(--warning)",
              }}
            />
          </div>
        </div>
      )}

      {/* ── Live Summary Cards ────────────────────────────────────────────── */}
      {summary && (
        <div className="grid grid-cols-2 md:grid-cols-4 lg:grid-cols-6 gap-3">
          <SummaryCard
            icon={<Zap className="w-4 h-4 text-[var(--accent-light)]" />}
            label="Total"
            value={summary.totalRequests.toLocaleString()}
          />
          <SummaryCard
            icon={<TrendingUp className="w-4 h-4 text-[var(--success)]" />}
            label="Allowed"
            value={summary.totalAllowed.toLocaleString()}
            color="success"
          />
          <SummaryCard
            icon={<ShieldAlert className="w-4 h-4 text-[var(--danger)]" />}
            label="Blocked"
            value={`${summary.totalBlocked} (${summary.blockRate.toFixed(1)}%)`}
            color="danger"
          />
          <SummaryCard
            icon={<Timer className="w-4 h-4 text-[var(--warning)]" />}
            label="Avg Latency"
            value={`${summary.avgLatency.toFixed(1)}ms`}
            color="warning"
          />
          <SummaryCard
            icon={<Timer className="w-4 h-4 text-[var(--accent-light)]" />}
            label="p95 Latency"
            value={`${summary.p95Latency.toFixed(1)}ms`}
          />
          <SummaryCard
            icon={<Flame className="w-4 h-4 text-orange-500" />}
            label="Throughput"
            value={`${summary.throughput.toFixed(1)} req/s`}
          />
        </div>
      )}

      {/* ── Charts ────────────────────────────────────────────────────────── */}
      {buckets.length > 0 && (
        <>
          {/* Throughput over time */}
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
            <div className="rounded-xl border border-[var(--border)] bg-[var(--card)] p-5">
              <h3 className="text-sm font-medium text-[var(--muted-foreground)] mb-4">
                📈 Throughput Over Time (req/s)
              </h3>
              <div className="h-64">
                <Line
                  data={{
                    labels: buckets.map((b) => b.label),
                    datasets: [
                      {
                        label: "Allowed",
                        data: buckets.map((b) => b.allowed),
                        borderColor: "#22c55e",
                        backgroundColor: "rgba(34,197,94,0.1)",
                        fill: true,
                        tension: 0.3,
                        pointRadius: 2,
                      },
                      {
                        label: "Blocked (429)",
                        data: buckets.map((b) => b.blocked),
                        borderColor: "#ef4444",
                        backgroundColor: "rgba(239,68,68,0.1)",
                        fill: true,
                        tension: 0.3,
                        pointRadius: 2,
                      },
                      {
                        label: "Errors",
                        data: buckets.map((b) => b.errors),
                        borderColor: "#f59e0b",
                        backgroundColor: "rgba(245,158,11,0.1)",
                        fill: true,
                        tension: 0.3,
                        pointRadius: 2,
                      },
                    ],
                  }}
                  options={darkChartOpts}
                />
              </div>
            </div>

            {/* Latency over time */}
            <div className="rounded-xl border border-[var(--border)] bg-[var(--card)] p-5">
              <h3 className="text-sm font-medium text-[var(--muted-foreground)] mb-4">
                ⏱ Latency Over Time (ms)
              </h3>
              <div className="h-64">
                <Line
                  data={{
                    labels: buckets.map((b) => b.label),
                    datasets: [
                      {
                        label: "Avg",
                        data: buckets.map((b) =>
                          parseFloat(b.avgLatency.toFixed(1)),
                        ),
                        borderColor: "#8b5cf6",
                        backgroundColor: "rgba(139,92,246,0.1)",
                        fill: true,
                        tension: 0.3,
                        pointRadius: 2,
                      },
                      {
                        label: "p99",
                        data: buckets.map((b) =>
                          parseFloat(b.p99Latency.toFixed(1)),
                        ),
                        borderColor: "#f59e0b",
                        tension: 0.3,
                        pointRadius: 2,
                        borderDash: [5, 5],
                      },
                      {
                        label: "Max",
                        data: buckets.map((b) =>
                          parseFloat(b.maxLatency.toFixed(1)),
                        ),
                        borderColor: "#ef4444",
                        tension: 0.3,
                        pointRadius: 2,
                        borderDash: [2, 2],
                      },
                    ],
                  }}
                  options={darkChartOpts}
                />
              </div>
            </div>
          </div>

          {/* Cumulative & Donut */}
          <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
            {/* Cumulative stacked */}
            <div className="lg:col-span-2 rounded-xl border border-[var(--border)] bg-[var(--card)] p-5">
              <h3 className="text-sm font-medium text-[var(--muted-foreground)] mb-4">
                📊 Cumulative Requests
              </h3>
              <div className="h-64">
                <Bar
                  data={{
                    labels: buckets.map((b) => b.label),
                    datasets: [
                      {
                        label: "Allowed",
                        data: buckets.map((b) => b.allowed),
                        backgroundColor: "#22c55e",
                        borderRadius: 2,
                      },
                      {
                        label: "Blocked",
                        data: buckets.map((b) => b.blocked),
                        backgroundColor: "#ef4444",
                        borderRadius: 2,
                      },
                      {
                        label: "Errors",
                        data: buckets.map((b) => b.errors),
                        backgroundColor: "#f59e0b",
                        borderRadius: 2,
                      },
                    ],
                  }}
                  options={{
                    ...darkChartOpts,
                    plugins: {
                      ...darkChartOpts.plugins,
                      legend: {
                        ...darkChartOpts.plugins.legend,
                        position: "top" as const,
                      },
                    },
                    scales: {
                      ...darkChartOpts.scales,
                      x: { ...darkChartOpts.scales.x, stacked: true },
                      y: { ...darkChartOpts.scales.y, stacked: true },
                    },
                  }}
                />
              </div>
            </div>

            {/* Donut distribution */}
            {summary && (
              <div className="rounded-xl border border-[var(--border)] bg-[var(--card)] p-5">
                <h3 className="text-sm font-medium text-[var(--muted-foreground)] mb-4">
                  🍩 Result Distribution
                </h3>
                <div className="h-64 flex items-center justify-center">
                  <Doughnut
                    data={{
                      labels: ["Allowed", "Blocked", "Errors"],
                      datasets: [
                        {
                          data: [
                            summary.totalAllowed,
                            summary.totalBlocked,
                            summary.totalErrors,
                          ],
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
                          labels: {
                            color: "#a1a1aa",
                            font: { size: 11 },
                            padding: 16,
                          },
                        },
                      },
                    }}
                  />
                </div>
              </div>
            )}
          </div>
        </>
      )}

      {/* ── Boundary explanation ─────────────────────────────────────────── */}
      {summary &&
        (status === "finished" || status === "stopped") &&
        currentPolicy?.algorithm === "FIXED_WINDOW" &&
        summary.totalBlocked > 0 &&
        summary.blockRate < 5 && (
          <div className="rounded-xl border border-[var(--accent)]/20 bg-[var(--accent)]/5 p-4">
            <div className="flex items-start gap-3">
              <Info className="w-5 h-5 text-[var(--accent-light)] mt-0.5 shrink-0" />
              <div className="space-y-1">
                <h3 className="text-sm font-medium text-[var(--accent-light)]">
                  ~{summary.totalBlocked} requêtes bloquées aux frontières de
                  fenêtre
                </h3>
                <p className="text-xs text-[var(--muted-foreground)] leading-relaxed">
                  Avec{" "}
                  <strong className="text-[var(--foreground)]">
                    FIXED_WINDOW
                  </strong>
                  , le serveur découpe le temps en fenêtres de{" "}
                  {currentPolicy.windowSeconds}s alignées sur l&apos;horloge
                  UNIX. Quand le client envoie une requête à la milliseconde
                  999, le serveur peut la recevoir à la milliseconde 1001 → elle
                  tombe dans la fenêtre suivante. Ce décalage de quelques ms aux
                  frontières cause ~0.5-1 blocked par seconde. Avec{" "}
                  {summary.elapsedSeconds.toFixed(0)}s de test → ~
                  {Math.round(summary.elapsedSeconds * 0.5)}-
                  {Math.round(summary.elapsedSeconds)} blocked attendus.
                  <br />
                  <strong className="text-[var(--foreground)]">
                    Solutions :
                  </strong>{" "}
                  augmenter la window (&gt;10s), accepter la marge de ~1%, ou
                  passer en <strong>TOKEN_BUCKET</strong> (pas de frontières
                  fixes).
                </p>
              </div>
            </div>
          </div>
        )}

      {/* ── Detailed Latency Table ────────────────────────────────────────── */}
      {summary && (status === "finished" || status === "stopped") && (
        <div className="rounded-xl border border-[var(--border)] bg-[var(--card)] overflow-hidden">
          <div className="px-5 py-3 border-b border-[var(--border)]">
            <h3 className="text-sm font-medium text-[var(--muted-foreground)]">
              📋 Detailed Results
            </h3>
          </div>
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead className="bg-[var(--background)]">
                <tr className="text-left text-xs text-[var(--muted-foreground)]">
                  <th className="px-5 py-2 font-medium">Metric</th>
                  <th className="px-5 py-2 font-medium">Value</th>
                </tr>
              </thead>
              <tbody>
                {[
                  ["Total Requests", summary.totalRequests.toLocaleString()],
                  ["Allowed (2xx)", summary.totalAllowed.toLocaleString()],
                  ["Blocked (429)", summary.totalBlocked.toLocaleString()],
                  ["Errors", summary.totalErrors.toLocaleString()],
                  ["Block Rate", `${summary.blockRate.toFixed(2)}%`],
                  ["Throughput", `${summary.throughput.toFixed(2)} req/s`],
                  ["Duration", `${summary.elapsedSeconds.toFixed(2)}s`],
                  ["Min Latency", `${summary.minLatency.toFixed(2)}ms`],
                  ["Avg Latency", `${summary.avgLatency.toFixed(2)}ms`],
                  ["p50 Latency", `${summary.p50Latency.toFixed(2)}ms`],
                  ["p95 Latency", `${summary.p95Latency.toFixed(2)}ms`],
                  ["p99 Latency", `${summary.p99Latency.toFixed(2)}ms`],
                  ["Max Latency", `${summary.maxLatency.toFixed(2)}ms`],
                ].map(([metric, value]) => (
                  <tr
                    key={metric}
                    className="border-t border-[var(--border)] hover:bg-[var(--muted)]/30"
                  >
                    <td className="px-5 py-2.5 text-[var(--muted-foreground)]">
                      {metric}
                    </td>
                    <td className="px-5 py-2.5 font-mono font-medium">
                      {value}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}
    </div>
  );
}

// ── Sub-components ─────────────────────────────────────────────────────────────

function SummaryCard({
  icon,
  label,
  value,
  color,
}: {
  icon: React.ReactNode;
  label: string;
  value: string;
  color?: string;
}) {
  return (
    <div className="rounded-xl border border-[var(--border)] bg-[var(--card)] p-4 transition-colors hover:border-[var(--accent)]/50">
      <div className="flex items-center gap-2 mb-1">
        {icon}
        <span className="text-xs text-[var(--muted-foreground)]">{label}</span>
      </div>
      <p
        className={`text-lg font-bold tracking-tight ${
          color === "success"
            ? "text-[var(--success)]"
            : color === "danger"
              ? "text-[var(--danger)]"
              : color === "warning"
                ? "text-[var(--warning)]"
                : ""
        }`}
      >
        {value}
      </p>
    </div>
  );
}
