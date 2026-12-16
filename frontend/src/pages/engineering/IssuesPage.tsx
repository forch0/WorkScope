import { useState } from "react";
import { format, parseISO } from "date-fns";
import { DataTable } from "../../components/DataTable";
import { RangePicker, defaultRange } from "../../components/RangePicker";
import { useIssues } from "../../hooks/queries";
import type { IssueRow } from "../../lib/types";
import type { ColumnDef } from "@tanstack/react-table";

const fmt = (iso: string | null) =>
  iso ? format(parseISO(iso), "d MMM yyyy") : "—";

const cols: ColumnDef<IssueRow, any>[] = [
  { accessorKey: "external_id", header: "#" },
  { accessorKey: "title", header: "Title" },
  { accessorKey: "state", header: "State" },
  { accessorKey: "category", header: "Category", cell: (c) => c.getValue() ?? "—" },
  { accessorKey: "repository", header: "Repository" },
  { accessorKey: "created_at", header: "Created", cell: (c) => fmt(c.getValue()) },
  { accessorKey: "closed_at", header: "Closed", cell: (c) => fmt(c.getValue()) },
];

export function EngIssuesPage() {
  const [range, setRange] = useState(defaultRange(30));
  const [state, setState] = useState("");
  const [page, setPage] = useState(1);
  const issues = useIssues({ ...range, state: state || undefined, page, page_size: 50 });

  return (
    <div className="space-y-6">
      <header className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="text-2xl font-semibold">Issues</h1>
        <div className="flex items-end gap-3">
          <label className="flex flex-col gap-1 text-xs text-default-500">
            State
            <select
              value={state}
              onChange={(e) => { setState(e.target.value); setPage(1); }}
              className="rounded-md border border-default-300 bg-transparent px-2 py-1 text-sm"
            >
              <option value="">All</option>
              <option value="open">Open</option>
              <option value="closed">Closed</option>
            </select>
          </label>
          <RangePicker {...range} onChange={(r) => { setRange({ from: r.from, to: r.to }); setPage(1); }} />
        </div>
      </header>
      <DataTable
        data={issues.data?.data}
        columns={cols}
        isLoading={issues.isLoading}
        error={issues.error}
        page={issues.data?.meta?.page}
        onPageChange={setPage}
        empty="No issues in range — connect a GitHub source to populate"
      />
    </div>
  );
}
