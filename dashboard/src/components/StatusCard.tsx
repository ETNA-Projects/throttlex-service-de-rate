import { ReactNode } from "react";

interface StatusCardProps {
  title: string;
  value: string | number;
  subtitle?: string;
  icon: ReactNode;
  trend?: "up" | "down" | "neutral";
  color?: "default" | "success" | "danger" | "warning";
}

const colorMap = {
  default: "bg-[var(--accent)]",
  success: "bg-[var(--success)]",
  danger: "bg-[var(--danger)]",
  warning: "bg-[var(--warning)]",
};

export function StatusCard({
  title,
  value,
  subtitle,
  icon,
  color = "default",
}: StatusCardProps) {
  return (
    <div className="rounded-xl border border-[var(--border)] bg-[var(--card)] p-5 transition-colors hover:border-[var(--accent)]/50">
      <div className="flex items-start justify-between">
        <div>
          <p className="text-sm text-[var(--muted-foreground)]">{title}</p>
          <p className="mt-2 text-3xl font-bold tracking-tight">{value}</p>
          {subtitle && (
            <p className="mt-1 text-xs text-[var(--muted-foreground)]">
              {subtitle}
            </p>
          )}
        </div>
        <div
          className={`flex items-center justify-center w-10 h-10 rounded-lg ${colorMap[color]} bg-opacity-15`}
        >
          {icon}
        </div>
      </div>
    </div>
  );
}
