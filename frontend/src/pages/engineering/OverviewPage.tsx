import { useState } from "react";
import { Card, CardBody, CardHeader, PageHeader } from "../../components/ui";
import { MetricCard } from "../../components/MetricCard";
import { RangePicker, defaultRange } from "../../components/RangePicker";
import { TrendChart } from "../../components/TrendChart";
import { DataTable } from "../../components/DataTable";
import { ErrorState, MetricSkeleton } from "../../components/states";
import { useEngOverview, useIssueTrends, useReviewMetrics } from "../../hooks/queries";
import type { ReviewMetric } from "../../lib/types";
import type { ColumnDef } from "@tanstack/react-table";

const reviewCols: ColumnDef<ReviewMetric, any>[] = [
  { accessorKey: "repository", header: "Repository", cell: (c) => <span className="font-mono text-xs">{String(c.getValue())}</span> },
  { accessorKey: "prs_merged", header: "Merged", cell: (c) => <span className="font-mono tabular-nums">{String(c.getValue())}</span> },
  { accessorKey: "prs_closed_unmerged", header: "Closed unmerged", cell: (c) => <span className="font-mono tabular-nums">{String(c.getValue())}</span> },
  { accessorKey: "avg_merge_days", header: "Avg merge (d)", cell: (c) => <span className="font-mono tabular-nums">{String(c.getValue() ?? "—")}</span> },
  { accessorKey: "median_merge_days", header: "Median merge (d)", cell: (c) => <span className="font-mono tabular-nums">{String(c.getValue() ?? "—")}</span> },
];

export function EngOverviewPage() {
  const [range, setRange] = useState(() => ({
    ...defaultRange(30),
    granularity: "week",
  }));
  const overview = useEngOverview(range);
  const trends = useIssueTrends(range);
  const reviews = useReviewMetrics(range);

  if (overview.error) return <ErrorState error={overview.error} />;

  const c = overview.data?.data.current;
  const age = overview.data?.data.open_issues_age ?? {};

  return (
    <div className="space-y-6">
      <PageHeader
        title="Engineering"
        description="Issues, pull requests and merge health across repositories"
        actions={
          <RangePicker
            {...range}
            onChange={(r) =>
              setRange({ from: r.from, to: r.to, granularity: r.granularity ?? "week" })
            }
          />
        }
      />

      {overview.isLoading ? (
        <MetricSkeleton count={8} />
      ) : (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-4">
          <MetricCard label="Issues opened" value={c?.issues_opened ?? "—"} hint="In period" tone="systems" />
          <MetricCard label="Issues closed" value={c?.issues_closed ?? "—"} hint="In period" tone="insight" />
          <MetricCard label="PRs opened" value={c?.prs_opened ?? "—"} hint="In period" tone="systems" />
          <MetricCard label="PRs merged" value={c?.prs_merged ?? "—"} hint="In period" tone="insight" />
          <MetricCard label="Avg resolution" value={c?.avg_resolution_days ?? "—"} unit="days" />
          <MetricCard label="Median resolution" value={c?.median_resolution_days ?? "—"} unit="days" tone="warn" />
          <MetricCard label="Avg merge time" value={c?.avg_merge_days ?? "—"} unit="days" />
          <MetricCard label="Repositories" value={c?.repositories ?? "—"} tone="people" />
        </div>
      )}

      <div className="grid gap-4 lg:grid-cols-2">
        <TrendChart
          title="Issue trends"
          hint="Opened vs closed per bucket"
          data={trends.data?.data as Record<string, unknown>[] | undefined}
          xKey="bucket"
          isLoading={trends.isLoading}
          error={trends.error}
          series={[
            { key: "opened", label: "Opened", color: "var(--systems)" },
            { key: "closed", label: "Closed", color: "var(--insight)" },
          ]}
        />
        <Card>
          <CardHeader title="Open issue age" description="Current backlog by age bucket" />
          <CardBody>
            {overview.isLoading ? (
              <div className="space-y-2">
                <div className="skeleton h-5 w-full" />
                <div className="skeleton h-5 w-full" />
                <div className="skeleton h-5 w-2/3" />
              </div>
            ) : (
              <ul className="space-y-2">
                {Object.entries(age).map(([bucket, n]) => (
                  <li key={bucket} className="flex items-center justify-between text-sm">
                    <span className="text-fg-2">{bucket}</span>
                    <span className="font-mono font-medium tabular-nums text-fg">{n}</span>
                  </li>
                ))}
              </ul>
            )}
          </CardBody>
        </Card>
      </div>

      <Card>
        <CardHeader title="Merge stats by repository" />
        <CardBody>
          <DataTable
            data={reviews.data?.data}
            columns={reviewCols}
            isLoading={reviews.isLoading}
            error={reviews.error}
            emptyTitle="No pull requests in range"
          />
        </CardBody>
      </Card>
    </div>
  );
}
