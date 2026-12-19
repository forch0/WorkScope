import { useState } from "react";
import { Download } from "lucide-react";
import { format, parseISO } from "date-fns";
import { Button, PageHeader, StatusPill, statusTone } from "../../components/ui";
import { DataTable } from "../../components/DataTable";
import { RangePicker, defaultRange } from "../../components/RangePicker";
import { downloadCsv } from "../../lib/csv";
import { useOpsRequests } from "../../hooks/queries";
import type { OpsRequestRow } from "../../lib/types";
import type { ColumnDef } from "@tanstack/react-table";

const fmt = (iso: string | null) =>
  iso ? format(parseISO(iso), "d MMM yyyy") : "—";

const SELECT =
  "rounded-md border border-line bg-surface-2 px-2 py-1 text-sm text-fg transition-colors hover:border-line-strong focus:border-line-strong focus:outline-none";

const PRIORITY_TONE: Record<string, "danger" | "warn" | "neutral" | "people"> = {
  critical: "danger",
  high: "warn",
  medium: "people",
};

const cols: ColumnDef<OpsRequestRow, any>[] = [
  {
    accessorKey: "external_id",
    header: "ID",
    cell: (c) => <span className="font-mono text-xs">{String(c.getValue())}</span>,
  },
  { accessorKey: "category", header: "Category", cell: (c) => <span className="text-fg">{String(c.getValue() ?? "—")}</span> },
  {
    accessorKey: "status",
    header: "Status",
    cell: (c) => <StatusPill tone={statusTone(String(c.getValue()))} label={String(c.getValue())} />,
  },
  {
    accessorKey: "priority",
    header: "Priority",
    cell: (c) => {
      const v = String(c.getValue() ?? "");
      if (!v) return "—";
      return <StatusPill tone={PRIORITY_TONE[v.toLowerCase()] ?? "neutral"} label={v} />;
    },
  },
  { accessorKey: "department", header: "Department", cell: (c) => c.getValue() ?? "—" },
  { accessorKey: "created_at", header: "Created", cell: (c) => fmt(c.getValue()) },
  { accessorKey: "resolved_at", header: "Resolved", cell: (c) => fmt(c.getValue()) },
];

export function OpsRequestsPage() {
  const [range, setRange] = useState(defaultRange(30));
  const [status, setStatus] = useState("");
  const [category, setCategory] = useState("");
  const [page, setPage] = useState(1);
  const reqs = useOpsRequests({
    ...range,
    status: status || undefined,
    category: category || undefined,
    page,
    page_size: 50,
  });

  const select = (
    label: string,
    value: string,
    set: (v: string) => void,
    options: string[],
  ) => (
    <label className="flex flex-col gap-1 text-xs text-fg-3">
      {label}
      <select
        value={value}
        onChange={(e) => { set(e.target.value); setPage(1); }}
        className={SELECT}
      >
        <option value="">All</option>
        {options.map((o) => (
          <option key={o} value={o}>{o}</option>
        ))}
      </select>
    </label>
  );

  return (
    <div className="space-y-6">
      <PageHeader
        title="Requests"
        description="Operational requests by status, category and department"
        actions={
          <div className="flex flex-wrap items-end gap-3">
            {select("Status", status, setStatus, ["open", "resolved", "reopened", "closed"])}
            {select("Category", category, setCategory, ["access", "hardware", "software", "facilities"])}
            <RangePicker {...range} onChange={(r) => { setRange({ from: r.from, to: r.to }); setPage(1); }} />
            <Button
              variant="ghost"
              size="sm"
              disabled={!reqs.data?.data.length}
              onClick={() =>
                downloadCsv(
                  "requests.csv",
                  ["id", "category", "status", "priority", "department", "created_at", "resolved_at"],
                  (reqs.data?.data ?? []).map((r) => [
                    r.external_id, r.category, r.status, r.priority, r.department, r.created_at, r.resolved_at,
                  ]),
                )
              }
            >
              <Download className="size-4" aria-hidden />
              Export
            </Button>
          </div>
        }
      />
      <DataTable
        data={reqs.data?.data}
        columns={cols}
        isLoading={reqs.isLoading}
        error={reqs.error}
        page={reqs.data?.meta?.page}
        onPageChange={setPage}
        emptyTitle="No requests in range"
        empty="Sync an ops CSV to populate"
      />
    </div>
  );
}
