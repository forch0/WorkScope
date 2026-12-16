import { useState } from "react";
import { MetricCard } from "../../components/MetricCard";
import { RangePicker, defaultRange } from "../../components/RangePicker";
import { TrendChart } from "../../components/TrendChart";
import { DataTable } from "../../components/DataTable";
import { ErrorState, LoadingState } from "../../components/states";
import { useEngOverview, useIssueTrends, useReviewMetrics } from "../../hooks/queries";
import type { ReviewMetric } from "../../lib/types";
import type { ColumnDef } from "@tanstack/react-table";

const reviewCols: ColumnDef<ReviewMetric, any>[] = [
  { accessorKey: "repository", header: "Repository" },
  { accessorKey: "prs_merged", header: "Merged" },
  { accessorKey: "prs_closed_unmerged", header: "Closed unmerged" },
  { accessorKey: "avg_merge_days", header: "Avg merge (d)" },
  { accessorKey: "median_merge_days", header: "Median merge (d)" },
];

export function EngOverviewPage() {
  const [range, setRange] = useState(() => ({
    ...defaultRange(30),
    granularity: "week",
  }));
  const overview = useEngOverview(range);
  const trends = useIssueTrends(range);
  const reviews = useReviewMetrics(range);

  if (overview.isLoading) return <LoadingState />;
  if (overview.error) return <ErrorState error={overview.error} />;

  const c = overview.data?.data.current;
  const age = overview.data?.data.open_issues_age ?? {};

  return (
    <div className="space-y-6">
      <header className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="text-2xl font-semibold">Engineering</h1>
        <RangePicker
          {...range}
          onChange={(r) =>
            setRange({ from: r.from, to: r.to, granularity: r.granularity ?? "week" })
          }
        />
      </header>

      <div className="grid grid-cols-2 gap-4 sm:grid-cols-4">
        <MetricCard label="Issues opened" value={c?.issues_opened ?? "—"} hint="In period" />
        <MetricCard label="Issues closed" value={c?.issues_closed ?? "—"} hint="In period" />
        <MetricCard label="PRs opened" value={c?.prs_opened ?? "—"} hint="In period" />
        <MetricCard label="PRs merged" value={c?.prs_merged ?? "—"} hint="In period" />
        <MetricCard label="Avg resolution" value={c?.avg_resolution_days ?? "—"} unit="days" />
        <MetricCard label="Median resolution" value={c?.median_resolution_days ?? "—"} unit="days" />
        <MetricCard label="Avg merge time" value={c?.avg_merge_days ?? "—"} unit="days" />
        <MetricCard label="Repositories" value={c?.repositories ?? "—"} />
      </div>

      <div className="grid gap-4 lg:grid-cols-2">
        <TrendChart
          title="Issue trends"
          hint="Opened vs closed per bucket"
          data={trends.data?.data as Record<string, unknown>[] | undefined}
          xKey="bucket"
          isLoading={trends.isLoading}
          error={trends.error}
          series={[
            { key: "opened", label: "Opened", color: "var(--accent)" },
            { key: "closed", label: "Closed", color: "var(--success)" },
          ]}
        />
        <div className="rounded-lg border border-default-200 p-4">
          <h2 className="mb-3 text-sm font-medium">Open issue age</h2>
          <ul className="space-y-2">
            {Object.entries(age).map(([bucket, n]) => (
              <li key={bucket} className="flex items-center justify-between text-sm">
                <span className="text-default-600">{bucket}</span>
                <span className="tabular-nums font-medium">{n}</span>
              </li>
            ))}
          </ul>
        </div>
      </div>

      <section aria-label="Review metrics by repository">
        <h2 className="mb-2 text-sm font-medium">Merge stats by repository</h2>
        <DataTable
          data={reviews.data?.data}
          columns={reviewCols}
          isLoading={reviews.isLoading}
          error={reviews.error}
          empty="No pull requests in range"
        />
      </section>
    </div>
  );
}
