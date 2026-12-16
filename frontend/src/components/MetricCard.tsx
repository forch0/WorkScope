import { Card } from "@heroui/react";
import type { ReactNode } from "react";

interface Props {
  label: string;
  value: ReactNode;
  hint?: string;
  unit?: string;
}

// Spec §8.2: every dashboard panel shows a defined metric, units, and a hint
// (usually the definition or the reporting window).
export function MetricCard({ label, value, hint, unit }: Props) {
  return (
    <Card className="min-w-40">
      <Card.Content className="gap-1 p-4">
        <span className="text-xs font-medium uppercase tracking-wide text-default-500">
          {label}
        </span>
        <span className="text-2xl font-semibold tabular-nums">
          {value}
          {unit && (
            <span className="ml-1 text-sm font-normal text-default-400">
              {unit}
            </span>
          )}
        </span>
        {hint && <span className="text-xs text-default-400">{hint}</span>}
      </Card.Content>
    </Card>
  );
}
