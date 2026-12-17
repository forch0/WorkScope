import { useMemo, useState } from "react";
import type { ColumnDef } from "@tanstack/react-table";
import { Chip } from "@heroui/react";
import { MetricCard } from "../../components/MetricCard";
import { RangePicker, defaultRange } from "../../components/RangePicker";
import { DataTable } from "../../components/DataTable";
import { ErrorState, LoadingState } from "../../components/states";
import { downloadCsv } from "../../lib/csv";
import {
  useDeliveryCycleTime,
  useDeliveryLeadTime,
  useDeliveryOverview,
  useDeliveryWIP,
  useDeliveryWorkItems,
} from "../../hooks/queries";
import type { ProjectDuration, ProjectWIP, WorkItemRow } from "../../lib/types";

const bucketColor: Record<string, "default" | "accent" | "warning" | "success" | "danger"> = {
  open: "default",
  in_progress: "accent",
  blocked: "danger",
  done: "success",
};

const fmtDate = (s: string | null) => (s ? new Date(s).toLocaleDateString() : "—");

const itemColumns: ColumnDef<WorkItemRow, any>[] = [
  { accessorKey: "external_id", header: "Key" },
  { accessorKey: "title", header: "Title" },
  { accessorKey: "project", header: "Project" },
  {
    accessorKey: "bucket",
    header: "Stage",
    cell: ({ getValue }) => (
      <Chip size="sm" color={bucketColor[getValue() as string] ?? "default"} variant="soft">
        {String(getValue()).replace("_", " ")}
      </Chip>
    ),
  },
  { accessorKey: "status", header: "Status" },
  {
    accessorKey: "item_type",
    header: "Type",
    cell: ({ getValue }) => (getValue() as string) ?? "—",
  },
  {
    accessorKey: "blocked",
    header: "Blocked",
    cell: ({ getValue }) => (getValue() ? "⚑" : "—"),
  },
  {
    accessorKey: "created_at",
    header: "Created",
    cell: ({ getValue }) => fmtDate(getValue() as string | null),
  },
  {
    accessorKey: "completed_at",
    header: "Completed",
    cell: ({ getValue }) => fmtDate(getValue() as string | null),
  },
];

const durationColumns: ColumnDef<ProjectDuration, any>[] = [
  { accessorKey: "project", header: "Project" },
  { accessorKey: "count", header: "Completed" },
  {
    accessorKey: "avg_days",
    header: "Avg days",
    cell: ({ getValue }) => ((getValue() as number | null)?.toFixed(1) ?? "—"),
  },
  {
    accessorKey: "p50_days",
    header: "P50",
    cell: ({ getValue }) => ((getValue() as number | null)?.toFixed(1) ?? "—"),
  },
  {
    accessorKey: "p95_days",
    header: "P95",
    cell: ({ getValue }) => ((getValue() as number | null)?.toFixed(1) ?? "—"),
  },
];

const wipColumns: ColumnDef<ProjectWIP, any>[] = [
  { accessorKey: "project", header: "Project" },
  { accessorKey: "wip", header: "In progress" },
  { accessorKey: "blocked", header: "Blocked" },
  {
    accessorKey: "oldest_days",
    header: "Oldest (days)",
    cell: ({ getValue }) => (getValue() as number | null) ?? "—",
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

  const columns = useMemo(() => itemColumns, []);

  if (overview.isLoading) return <LoadingState />;
  if (overview.error) return <ErrorState error={overview.error} />;

  return (
    <div className="space-y-6">
      <header className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="text-2xl font-semibold">Delivery</h1>
        <RangePicker
          {...range}
          onChange={(r) =>
            setRange({ from: r.from, to: r.to, granularity: r.granularity ?? "week" })
          }
        />
      </header>

      <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-6">
        <MetricCard label="Open items" value={o?.open_work_items ?? "—"} />
        <MetricCard label="In progress" value={o?.work_in_progress ?? "—"} />
        <MetricCard label="Blocked" value={o?.blocked_items ?? "—"} hint="Flagged or blocked status" />
        <MetricCard label="Completed" value={o?.completed_in_period ?? "—"} hint="In period" />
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

      <div className="grid gap-4 lg:grid-cols-2">
        <div className="rounded-lg border border-default-200 p-4">
          <h2 className="mb-3 text-sm font-medium">Cycle time by project</h2>
          <DataTable data={cycle.data?.data} columns={durationColumns}
            isLoading={cycle.isLoading} error={cycle.error}
            empty="No completed items in period" />
        </div>
        <div className="rounded-lg border border-default-200 p-4">
          <h2 className="mb-3 text-sm font-medium">Lead time by project</h2>
          <DataTable data={lead.data?.data} columns={durationColumns}
            isLoading={lead.isLoading} error={lead.error}
            empty="No completed items in period" />
        </div>
      </div>

      <div className="rounded-lg border border-default-200 p-4">
        <h2 className="mb-3 text-sm font-medium">Work in progress by project</h2>
        <DataTable data={wip.data?.data} columns={wipColumns}
          isLoading={wip.isLoading} error={wip.error}
          empty="No work in progress" />
      </div>

      <div className="rounded-lg border border-default-200 p-4">
        <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
          <h2 className="text-sm font-medium">Work items</h2>
          <div className="flex items-center gap-2">
            <select
              className="rounded-md border border-default-200 bg-transparent px-2 py-1 text-sm"
              value={filters.status}
              onChange={(e) => { setFilters({ ...filters, status: e.target.value }); setPage(1); }}
              aria-label="Filter by status"
            >
              <option value="">All statuses</option>
              <option value="to do">To do</option>
              <option value="in progress">In progress</option>
              <option value="done">Done</option>
            </select>
            <label className="flex items-center gap-1 text-sm">
              <input
                type="checkbox"
                checked={filters.blocked}
                onChange={(e) => { setFilters({ ...filters, blocked: e.target.checked }); setPage(1); }}
              />
              Blocked only
            </label>
            <button
              className="rounded-md border border-default-200 px-2 py-1 text-sm hover:bg-default-100"
              onClick={() =>
                downloadCsv("work-items.csv",
                  ["key", "title", "project", "bucket", "status", "type", "blocked", "created", "completed"],
                  (items.data?.data ?? []).map((r) => [
                    r.external_id, r.title, r.project, r.bucket, r.status,
                    r.item_type ?? "", String(r.blocked),
                    r.created_at ?? "", r.completed_at ?? ""]))}
            >
              Export CSV
            </button>
          </div>
        </div>
        <DataTable
          data={items.data?.data}
          columns={columns}
          isLoading={items.isLoading}
          error={items.error}
          page={pageMeta}
          onPageChange={setPage}
          empty="No work items — connect a Jira source and sync"
        />
      </div>
    </div>
  );
}
