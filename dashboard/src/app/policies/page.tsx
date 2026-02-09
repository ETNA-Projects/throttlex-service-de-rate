import { PolicyManager } from "@/components/PolicyManager";

export default function PoliciesPage() {
  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">Policies</h1>
        <p className="text-sm text-[var(--muted-foreground)] mt-1">
          Manage rate limiting policies for your tenants
        </p>
      </div>
      <PolicyManager />
    </div>
  );
}
