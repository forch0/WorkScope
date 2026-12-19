import { useState } from "react";
import { format, parseISO } from "date-fns";
import { toast } from "sonner";
import { Check, X } from "lucide-react";
import { Button, PageHeader, StatusPill, statusTone } from "../../components/ui";
import { DataTable } from "../../components/DataTable";
import { ApiError } from "../../lib/api";
import { useIdentityCandidates, useResolveIdentity } from "../../hooks/queries";
import type { IdentityCandidate } from "../../lib/types";
import type { ColumnDef } from "@tanstack/react-table";

const SELECT =
  "rounded-md border border-line bg-surface-2 px-2 py-1 text-sm text-fg transition-colors hover:border-line-strong focus:border-line-strong focus:outline-none";

// Review queue for uncertain identity matches — approve attaches the
// suggested member (or a supplied one), reject stops future suggestions.
export function AdminIdentitiesPage() {
  const [status, setStatus] = useState("");
  const [, setPage] = useState(1);
  const list = useIdentityCandidates(status || undefined);
  const decide = useResolveIdentity();

  const act = (id: string, action: "approve" | "reject") =>
    decide.mutate(
      { id, action },
      {
        onSuccess: () => toast.success(`Identity ${action}d`),
        onError: (e) =>
          toast.error(e instanceof ApiError ? e.message : "Failed"),
      },
    );

  const cols: ColumnDef<IdentityCandidate, any>[] = [
    { accessorKey: "provider", header: "Provider", cell: (c) => <span className="font-mono text-xs">{String(c.getValue())}</span> },
    { accessorKey: "external_id", header: "External ID", cell: (c) => <span className="font-mono text-xs">{String(c.getValue())}</span> },
    {
      accessorKey: "member_name",
      header: "Suggested member",
      cell: (c) => <span className="text-fg">{String(c.getValue() ?? "—")}</span>,
    },
    {
      accessorKey: "confidence",
      header: "Confidence",
      cell: (c) => <span className="font-mono tabular-nums">{Math.round((c.getValue() as number) * 100)}%</span>,
    },
    {
      accessorKey: "status",
      header: "Status",
      cell: (c) => <StatusPill tone={statusTone(String(c.getValue()))} label={String(c.getValue())} />,
    },
    {
      accessorKey: "created_at",
      header: "Detected",
      cell: (c) => format(parseISO(c.getValue()), "d MMM HH:mm"),
    },
    {
      id: "actions",
      header: "",
      cell: (c) => {
        const r = c.row.original;
        if (r.status !== "unmapped" && r.status !== "suggested") return null;
        return (
          <div className="flex gap-1">
            <Button
              size="sm"
              variant="ghost"
              disabled={!r.member_id}
              aria-label="Approve suggested member"
              onClick={() => act(r.id, "approve")}
            >
              <Check className="size-4 text-insight" aria-hidden />
              Approve
            </Button>
            <Button size="sm" variant="ghost" onClick={() => act(r.id, "reject")}>
              <X className="size-4 text-danger" aria-hidden />
              Reject
            </Button>
          </div>
        );
      },
    },
  ];

  return (
    <div className="space-y-6">
      <PageHeader
        title="Identity review"
        description="Uncertain matches across sources — nothing merges automatically"
        actions={
          <label className="flex flex-col gap-1 text-xs text-fg-3">
            Status
            <select
              value={status}
              onChange={(e) => { setStatus(e.target.value); setPage(1); }}
              className={SELECT}
            >
              <option value="">Needs review</option>
              <option value="verified">Verified</option>
              <option value="rejected">Rejected</option>
              <option value="unmapped">Unmapped</option>
              <option value="suggested">Suggested</option>
            </select>
          </label>
        }
      />
      <DataTable
        data={list.data?.data}
        columns={cols}
        isLoading={list.isLoading}
        error={list.error}
        page={list.data?.meta?.page}
        onPageChange={setPage}
        emptyTitle="Nothing needs review"
      />
    </div>
  );
}
