import { APIKeyManager } from "@/components/APIKeyManager";

export default function APIKeysPage() {
  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">API Keys</h1>
        <p className="text-sm text-[var(--muted-foreground)] mt-1">
          Generate and manage API keys for tenant authentication
        </p>
      </div>
      <APIKeyManager />
    </div>
  );
}
