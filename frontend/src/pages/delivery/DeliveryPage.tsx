import { useState } from "react";
import type { ColumnDef } from "@tanstack/react-table";
import { Flag } from "lucide-react";
import { Button, Card, CardBody, CardHeader, PageHeader, StatusPill } from "../../components/ui";
import { MetricCard } from "../../components/MetricCard";
import { RangePicker, defaultRange } from "../../components/RangePicker";
import { DataTable } from "../../components/DataTable";
import { ErrorState, MetricSkeleton } from "../../components/states";
import { downloadCsv } from "../../lib/csv";
import {
  useDeliveryCycleTime,
  useDeliveryLeadTime,
  useDeliveryOverview,
  useDeliveryWIP,
  useDeliveryWorkItems,
} from "../../hooks/queries";
import type { ProjectDuration, ProjectWIP, WorkItemRow } from "../../lib/types";

const bucketTone: Record<string, "neutral" | "people" | "danger" | "insight"> = {
  open: "neutral",
  in_progress: "people",
  blocked: "danger",
  done: "insight",
};

const fmtDate = (s: string | null) => (s ? new Date(s).toLocaleDateString() : "—");

const SELECT =
  "rounded-md border border-line bg-surface-2 px-2 py-1 text-sm text-fg transition-colors hover:border-line-strong focus:border-line-strong focus:outline-none";

const itemColumns: ColumnDef<WorkItemRow, any>[] = [
  {
    accessorKey: "external_id",
    header: "Key",
    cell: (c) => <span className="font-mono text-xs">{String(c.getValue())}</span>,
  },
  { accessorKey: "title", header: "Title", cell: (c) => <span className="text-fg">{String(c.getValue())}</span> },
  { accessorKey: "project", header: "Project", cell: (c) => <span className="font-mono text-xs">{String(c.getValue())}</span> },
  {
    accessorKey: "bucket",
    header: "Stage",
    cell: (c) => (
      <StatusPill
        tone={bucketTone[String(c.getValue())] ?? "neutral"}
        label={String(c.getValue()).replace("_", " ")}
      />
    ),
  },
  { accessorKey: "status", header: "Status" },
  {
    accessorKey: "item_type",
    header: "Type",
    cell: (c) => (c.getValue() as string) ?? "—",
  },
  {
    accessorKey: "blocked",
    header: "Blocked",
    cell: (c) =>
      c.getValue() ? <Flag className="size-3.5 text-danger" aria-label="Blocked" /> : "—",
  },
  {
    accessorKey: "created_at",
    header: "Created",
    cell: (c) => fmtDate(c.getValue() as string | null),
  },
  {
    accessorKey: "completed_at",
    header: "Completed",
    cell: (c) => fmtDate(c.getValue() as string | null),
  },
];

const durationColumns: ColumnDef<ProjectDuration, any>[] = [
  { accessorKey: "project", header: "Project", cell: (c) => <span className="font-mono text-xs">{String(c.getValue())}</span> },
  { accessorKey: "count", header: "Completed", cell: (c) => <span className="font-mono tabular-nums">{String(c.getValue())}</span> },
  {
    accessorKey: "avg_days",
    header: "Avg days",
    cell: (c) => <span className="font-mono tabular-nums">{(c.getValue() as number | null)?.toFixed(1) ?? "—"}</span>,
  },
  {
    accessorKey: "p50_days",
    header: "P50",
    cell: (c) => <span className="font-mono tabular-nums">{(c.getValue() as number | null)?.toFixed(1) ?? "—"}</span>,
  },
  {
    accessorKey: "p95_days",
    header: "P95",
    cell: (c) => <span className="font-mono tabular-nums">{(c.getValue() as number | null)?.toFixed(1) ?? "—"}</span>,
  },
];

const wipColumns: ColumnDef<ProjectWIP, any>[] = [
  { accessorKey: "project", header: "Project", cell: (c) => <span className="font-mono text-xs">{String(c.getValue())}</span> },
  { accessorKey: "wip", header: "In progress", cell: (c) => <span className="font-mono tabular-nums">{String(c.getValue())}</span> },
  {
    accessorKey: "blocked",
    header: "Blocked",
    cell: (c) =>
      (c.getValue() as number) > 0 ? (
        <span className="font-mono tabular-nums text-danger">{String(c.getValue())}</span>
      ) : (
        <span className="font-mono tabular-nums">0</span>
      ),
  },
  {
    accessorKey: "oldest_days",
    header: "Oldest (days)",
    cell: (c) => <span className="font-mono tabular-nums">{String(c.getValue() ?? "—")}</span>,
  },
];

export function DeliveryPage() {
  const [range, setRange] = useState(() => ({
    ...defaultRange(90),
    granularity: "week",
  }));
  const [filters, setFilters] = useState({ status: "", project: "", blocked: false });
  const [page, setPage] = useState(1);

  const overview = useDeliveryOverview(range);
  const wip = useDeliveryWIP(range);
  const cycle = useDeliveryCycleTime(range);
  const lead = useDeliveryLeadTime(range);
  const items = useDeliveryWorkItems({
    ...range, ...filters, page, page_size: 50,
  });

  const o = overview.data?.data;
  const pageMeta = items.data?.meta?.page;

  if (overview.error) return <ErrorState error={overview.error} />;

  return (
    <div className="space-y-6">
      <PageHeader
        title="Delivery"
        description="Work-item flow from source trackers — cycle time, WIP and blocked work"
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
        <MetricSkeleton />
      ) : (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-6">
          <MetricCard label="Open items" value={o?.open_work_items ?? "—"} tone="systems" />
          <MetricCard label="In progress" value={o?.work_in_progress ?? "—"} tone="people" />
          <MetricCard label="Blocked" value={o?.blocked_items ?? "—"} hint="Flagged or blocked status" tone="danger" />
          <MetricCard label="Completed" value={o?.completed_in_period ?? "—"} hint="In period" tone="insight" />
          <MetricCard
            label="Avg cycle time"
            value={o?.avg_cycle_time_days?.toFixed(1) ?? "—"}
            unit="days"
            hint="started → done"
          />
          <MetricCard
            label="Avg lead time"
            value={o?.avg_lead_time_days?.toFixed(1) ?? "—"}
            unit="days"
            hint="created → done"
          />
        </div>
      )}

      <div className="grid gap-4 lg:grid-cols-2">
        <Card>
          <CardHeader title="Cycle time by project" description="started → done" />
          <CardBody>
            <DataTable data={cycle.data?.data} columns={durationColumns}
              isLoading={cycle.isLoading} error={cycle.error}
              emptyTitle="No completed items in period" />
          </CardBody>
        </Card>
        <Card>
          <CardHeader title="Lead time by project" description="created → done" />
          <CardBody>
            <DataTable data={lead.data?.data} columns={durationColumns}
              isLoading={lead.isLoading} error={lead.error}
              emptyTitle="No completed items in period" />
          </CardBody>
        </Card>
      </div>

      <Card>
        <CardHeader title="Work in progress by project" />
        <CardBody>
          <DataTable data={wip.data?.data} columns={wipColumns}
            isLoading={wip.isLoading} error={wip.error}
            emptyTitle="No work in progress" />
        </CardBody>
      </Card>

      <Card>
        <CardHeader
          title="Work items"
          actions={
            <div className="flex items-center gap-2">
              <select
                className={SELECT}
                value={filters.status}
                onChange={(e) => { setFilters({ ...filters, status: e.target.value }); setPage(1); }}
                aria-label="Filter by status"
              >
                <option value="">All statuses</option>
                <option value="to do">To do</option>
                <option value="in progress">In progress</option>
                <option value="done">Done</option>
              </select>
              <label className="flex items-center gap-1.5 text-sm text-fg-2">
                <input
                  type="checkbox"
                  checked={filters.blocked}
                  onChange={(e) => { setFilters({ ...filters, blocked: e.target.checked }); setPage(1); }}
                  className="accent-[#3ddc97]"
                />
                Blocked only
              </label>
              <Button
                variant="ghost"
                size="sm"
                onClick={() =>
                  downloadCsv("work-items.csv",
                    ["key", "title", "project", "bucket", "status", "type", "blocked", "created", "completed"],
                    (items.data?.data ?? []).map((r) => [
                      r.external_id, r.title, r.project, r.bucket, r.status,
                      r.item_type ?? "", String(r.blocked),
                      r.created_at ?? "", r.completed_at ?? ""]))}
              >
                Export CSV
              </Button>
            </div>
          }
        />
        <CardBody>
          <DataTable
            data={items.data?.data}
            columns={itemColumns}
            isLoading={items.isLoading}
            error={items.error}
            page={pageMeta}
            onPageChange={setPage}
            emptyTitle="No work items"
            empty="Connect a Jira source and sync"
          />
        </CardBody>
      </Card>
    </div>
  );
}
