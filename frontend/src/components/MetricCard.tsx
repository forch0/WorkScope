import { Card } from "./ui";
import type { ReactNode } from "react";

interface Props {
  label: string;
  value: ReactNode;
  hint?: string;
  unit?: string;
  tone?: "people" | "systems" | "insight" | "warn" | "danger";
}

// Every dashboard panel shows a defined metric, units, and a hint
// (usually the definition or the reporting window). Metrics are hero
// content — large mono, never buried in prose.
export function MetricCard({ label, value, hint, unit, tone }: Props) {
  return (
    <Card className="min-w-40 p-4">
      <p className="text-xs font-medium uppercase tracking-wide text-fg-3">
        {label}
      </p>
      <p
        className="mt-1 font-mono text-2xl font-semibold tabular-nums"
        style={tone ? { color: `var(--${tone})` } : undefined}
      >
        {value}
        {unit && (
          <span className="ml-1 font-sans text-sm font-normal text-fg-3">
            {unit}
          </span>
        )}
      </p>
      {hint && <p className="mt-0.5 text-xs text-fg-3">{hint}</p>}
    </Card>
  );
}
