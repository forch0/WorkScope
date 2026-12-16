import { useState } from "react";
import { Button } from "@heroui/react";
import { Download } from "lucide-react";
import { format, parseISO } from "date-fns";
import { DataTable } from "../../components/DataTable";
import { RangePicker, defaultRange } from "../../components/RangePicker";
import { downloadCsv } from "../../lib/csv";
import { usePullRequests, useReviewMetrics } from "../../hooks/queries";
import type { PullRequestRow } from "../../lib/types";
import type { ColumnDef } from "@tanstack/react-table";

const fmt = (iso: string | null) =>
  iso ? format(parseISO(iso), "d MMM yyyy") : "—";

const cols: ColumnDef<PullRequestRow, any>[] = [
  { accessorKey: "external_id", header: "#" },
  { accessorKey: "state", header: "State" },
  { accessorKey: "repository", header: "Repository" },
  { accessorKey: "created_at", header: "Created", cell: (c) => fmt(c.getValue()) },
  { accessorKey: "merged_at", header: "Merged", cell: (c) => fmt(c.getValue()) },
  { accessorKey: "closed_at", header: "Closed", cell: (c) => fmt(c.getValue()) },
];

export function EngPrsPage() {
  const [range, setRange] = useState(defaultRange(30));
  const [state, setState] = useState("");
  const [repo, setRepo] = useState("");
  const [page, setPage] = useState(1);
  const prs = usePullRequests({
    ...range,
    state: state || undefined,
    repo: repo || undefined,
    page,
    page_size: 50,
  });
  const repos = useReviewMetrics(range);

  const repoNames = [
    ...new Set((repos.data?.data ?? []).map((r) => r.repository)),
  ].sort();

  return (
    <div className="space-y-6">
      <header className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="text-2xl font-semibold">Pull Requests</h1>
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
              <option value="merged">Merged</option>
              <option value="closed">Closed</option>
            </select>
          </label>
          <label className="flex flex-col gap-1 text-xs text-default-500">
            Repository
            <select
              value={repo}
              onChange={(e) => { setRepo(e.target.value); setPage(1); }}
              className="rounded-md border border-default-300 bg-transparent px-2 py-1 text-sm"
            >
              <option value="">All</option>
              {repoNames.map((r) => (
                <option key={r} value={r}>{r}</option>
              ))}
            </select>
          </label>
          <RangePicker {...range} onChange={(r) => { setRange({ from: r.from, to: r.to }); setPage(1); }} />
          <Button
            variant="ghost"
            size="sm"
            isDisabled={!prs.data?.data.length}
            onPress={() =>
              downloadCsv(
                "pull-requests.csv",
                ["id", "state", "repository", "created_at", "merged_at", "closed_at"],
                (prs.data?.data ?? []).map((p) => [
                  p.external_id, p.state, p.repository, p.created_at, p.merged_at, p.closed_at,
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
        data={prs.data?.data}
        columns={cols}
        isLoading={prs.isLoading}
        error={prs.error}
        page={prs.data?.meta?.page}
        onPageChange={setPage}
        empty="No pull requests in range — connect a GitHub source to populate"
      />
    </div>
  );
}
