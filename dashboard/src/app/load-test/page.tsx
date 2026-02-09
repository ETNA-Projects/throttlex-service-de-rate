import { LoadTester } from "@/components/LoadTester";

export default function LoadTestPage() {
  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">Load Test</h1>
        <p className="text-sm text-[var(--muted-foreground)] mt-1">
          Run load tests against your rate limiter and visualize results in real
          time
        </p>
      </div>
      <LoadTester />
    </div>
  );
}
