import { useState } from "react";
import { MetricCard } from "../../components/MetricCard";
import { RangePicker, defaultRange } from "../../components/RangePicker";
import { TrendChart } from "../../components/TrendChart";
import { ErrorState, LoadingState } from "../../components/states";
import { useOpsOverview, useOpsTrends } from "../../hooks/queries";

function Breakdown({ title, data }: { title: string; data: Record<string, number> }) {
  const entries = Object.entries(data).sort((a, b) => b[1] - a[1]);
  const max = Math.max(1, ...entries.map(([, n]) => n));
  return (
    <div className="rounded-lg border border-default-200 p-4">
      <h2 className="mb-3 text-sm font-medium">{title}</h2>
      {entries.length === 0 ? (
        <p className="text-sm text-default-500">No data</p>
      ) : (
        <ul className="space-y-2">
          {entries.map(([k, n]) => (
            <li key={k}>
              <div className="flex justify-between text-sm">
                <span className="text-default-600">{k}</span>
                <span className="tabular-nums font-medium">{n}</span>
              </div>
              <div
                className="mt-0.5 h-1.5 rounded-full bg-accent/80"
                style={{ width: `${(n / max) * 100}%` }}
                aria-hidden
              />
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

export function OpsOverviewPage() {
  const [range, setRange] = useState(() => ({
    ...defaultRange(30),
    granularity: "week",
  }));
  const overview = useOpsOverview(range);
  const trends = useOpsTrends(range);

  if (overview.isLoading) return <LoadingState />;
  if (overview.error) return <ErrorState error={overview.error} />;

  const t = overview.data?.data.totals;

  return (
    <div className="space-y-6">
      <header className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="text-2xl font-semibold">Operations</h1>
        <RangePicker
          {...range}
          onChange={(r) =>
            setRange({ from: r.from, to: r.to, granularity: r.granularity ?? "week" })
          }
        />
      </header>

      <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-6">
        <MetricCard label="Created" value={t?.created_in_range ?? "—"} hint="In period" />
        <MetricCard label="Resolved" value={t?.resolved_in_range ?? "—"} hint="In period" />
        <MetricCard label="Open now" value={t?.open_now ?? "—"} hint="Current backlog" />
        <MetricCard label="Reopened" value={t?.reopened ?? "—"} hint="In period" />
        <MetricCard
          label="Reopened rate"
          value={t?.reopened_rate != null ? `${Math.round(t.reopened_rate * 100)}%` : "—"}
        />
        <MetricCard label="Median resolution" value={t?.median_resolution_hours ?? "—"} unit="hrs" />
      </div>

      <div className="grid gap-4 lg:grid-cols-3">
        <div className="lg:col-span-2">
          <TrendChart
            title="Request volume & backlog"
            hint="Created/resolved per bucket, cumulative backlog"
            data={trends.data?.data as Record<string, unknown>[] | undefined}
            xKey="bucket"
            isLoading={trends.isLoading}
            error={trends.error}
            series={[
              { key: "created", label: "Created", color: "var(--accent)" },
              { key: "resolved", label: "Resolved", color: "var(--success)" },
              { key: "backlog", label: "Backlog", color: "var(--warning)" },
            ]}
          />
        </div>
        <Breakdown title="By category" data={overview.data?.data.by_category ?? {}} />
      </div>

      <Breakdown title="By department" data={overview.data?.data.by_department ?? {}} />
    </div>
  );
}
