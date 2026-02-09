import { EvaluateTester } from "@/components/EvaluateTester";

export default function EvaluatePage() {
  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">Evaluate</h1>
        <p className="text-sm text-[var(--muted-foreground)] mt-1">
          Test rate limiting by sending evaluate requests in real time
        </p>
      </div>
      <EvaluateTester />
    </div>
  );
}
