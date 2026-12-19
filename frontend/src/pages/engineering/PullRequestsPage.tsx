import { useState } from "react";
import { Download } from "lucide-react";
import { format, parseISO } from "date-fns";
import { Button, PageHeader, StatusPill, statusTone } from "../../components/ui";
import { DataTable } from "../../components/DataTable";
import { RangePicker, defaultRange } from "../../components/RangePicker";
import { downloadCsv } from "../../lib/csv";
import { usePullRequests, useReviewMetrics } from "../../hooks/queries";
import type { PullRequestRow } from "../../lib/types";
import type { ColumnDef } from "@tanstack/react-table";

const fmt = (iso: string | null) =>
  iso ? format(parseISO(iso), "d MMM yyyy") : "—";

const SELECT =
  "rounded-md border border-line bg-surface-2 px-2 py-1 text-sm text-fg transition-colors hover:border-line-strong focus:border-line-strong focus:outline-none";

const cols: ColumnDef<PullRequestRow, any>[] = [
  {
    accessorKey: "external_id",
    header: "#",
    cell: (c) => <span className="font-mono text-xs">{String(c.getValue())}</span>,
  },
  {
    accessorKey: "state",
    header: "State",
    cell: (c) => <StatusPill tone={statusTone(String(c.getValue()))} label={String(c.getValue())} />,
  },
  { accessorKey: "repository", header: "Repository", cell: (c) => <span className="font-mono text-xs">{String(c.getValue())}</span> },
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
      <PageHeader
        title="Pull Requests"
        description="Merge activity by state and repository"
        actions={
          <div className="flex flex-wrap items-end gap-3">
            <label className="flex flex-col gap-1 text-xs text-fg-3">
              State
              <select
                value={state}
                onChange={(e) => { setState(e.target.value); setPage(1); }}
                className={SELECT}
              >
                <option value="">All</option>
                <option value="open">Open</option>
                <option value="merged">Merged</option>
                <option value="closed">Closed</option>
              </select>
            </label>
            <label className="flex flex-col gap-1 text-xs text-fg-3">
              Repository
              <select
                value={repo}
                onChange={(e) => { setRepo(e.target.value); setPage(1); }}
                className={SELECT}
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
              disabled={!prs.data?.data.length}
              onClick={() =>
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
        }
      />
      <DataTable
        data={prs.data?.data}
        columns={cols}
        isLoading={prs.isLoading}
        error={prs.error}
        page={prs.data?.meta?.page}
        onPageChange={setPage}
        emptyTitle="No pull requests in range"
        empty="Connect a GitHub source to populate"
      />
    </div>
  );
}
