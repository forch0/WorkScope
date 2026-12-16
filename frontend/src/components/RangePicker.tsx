import { Button } from "@heroui/react";
import { format, subDays } from "date-fns";
import type { RangeFilter } from "../hooks/queries";

const PRESETS = [
  { label: "7d", days: 7 },
  { label: "30d", days: 30 },
  { label: "90d", days: 90 },
] as const;

export function defaultRange(days = 30): Required<Pick<RangeFilter, "from" | "to">> {
  const to = new Date();
  const from = subDays(to, days);
  return { from: format(from, "yyyy-MM-dd"), to: format(to, "yyyy-MM-dd") };
}

interface Props {
  from: string;
  to: string;
  granularity?: string;
  onChange: (next: { from: string; to: string; granularity?: string }) => void;
}

// Date-range picker: preset windows + explicit from/to inputs + granularity.
export function RangePicker({ from, to, granularity, onChange }: Props) {
  return (
    <div className="flex flex-wrap items-end gap-3">
      <div className="flex gap-1" role="group" aria-label="Range presets">
        {PRESETS.map((p) => (
          <Button
            key={p.days}
            size="sm"
            variant="ghost"
            onPress={() => onChange({ ...defaultRange(p.days), granularity })}
          >
            {p.label}
          </Button>
        ))}
      </div>
      <label className="flex flex-col gap-1 text-xs text-default-500">
        From
        <input
          type="date"
          value={from}
          onChange={(e) => onChange({ from: e.target.value, to, granularity })}
          className="rounded-md border border-default-300 bg-transparent px-2 py-1 text-sm text-foreground"
        />
      </label>
      <label className="flex flex-col gap-1 text-xs text-default-500">
        To
        <input
          type="date"
          value={to}
          onChange={(e) => onChange({ from, to: e.target.value, granularity })}
          className="rounded-md border border-default-300 bg-transparent px-2 py-1 text-sm text-foreground"
        />
      </label>
      {granularity !== undefined && (
        <label className="flex flex-col gap-1 text-xs text-default-500">
          Granularity
          <select
            value={granularity}
            onChange={(e) => onChange({ from, to, granularity: e.target.value })}
            className="rounded-md border border-default-300 bg-transparent px-2 py-1 text-sm text-foreground"
          >
            <option value="day">Day</option>
            <option value="week">Week</option>
            <option value="month">Month</option>
          </select>
        </label>
      )}
    </div>
  );
}
