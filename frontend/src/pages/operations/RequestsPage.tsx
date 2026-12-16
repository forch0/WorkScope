import { useState } from "react";
import { Button } from "@heroui/react";
import { Download } from "lucide-react";
import { format, parseISO } from "date-fns";
import { DataTable } from "../../components/DataTable";
import { RangePicker, defaultRange } from "../../components/RangePicker";
import { downloadCsv } from "../../lib/csv";
import { useOpsRequests } from "../../hooks/queries";
import type { OpsRequestRow } from "../../lib/types";
import type { ColumnDef } from "@tanstack/react-table";

const fmt = (iso: string | null) =>
  iso ? format(parseISO(iso), "d MMM yyyy") : "—";

const cols: ColumnDef<OpsRequestRow, any>[] = [
  { accessorKey: "external_id", header: "ID" },
  { accessorKey: "category", header: "Category" },
  { accessorKey: "status", header: "Status" },
  { accessorKey: "priority", header: "Priority", cell: (c) => c.getValue() ?? "—" },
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
    <label className="flex flex-col gap-1 text-xs text-default-500">
      {label}
      <select
        value={value}
        onChange={(e) => { set(e.target.value); setPage(1); }}
        className="rounded-md border border-default-300 bg-transparent px-2 py-1 text-sm"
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
      <header className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="text-2xl font-semibold">Requests</h1>
        <div className="flex flex-wrap items-end gap-3">
          {select("Status", status, setStatus, ["open", "resolved", "reopened", "closed"])}
          {select("Category", category, setCategory, ["access", "hardware", "software", "facilities"])}
          <RangePicker {...range} onChange={(r) => { setRange({ from: r.from, to: r.to }); setPage(1); }} />
          <Button
            variant="ghost"
            size="sm"
            isDisabled={!reqs.data?.data.length}
            onPress={() =>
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
      </header>
      <DataTable
        data={reqs.data?.data}
        columns={cols}
        isLoading={reqs.isLoading}
        error={reqs.error}
        page={reqs.data?.meta?.page}
        onPageChange={setPage}
        empty="No requests in range — sync an ops CSV to populate"
      />
    </div>
  );
}
