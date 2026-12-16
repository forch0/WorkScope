import { useState } from "react";
import { Button } from "@heroui/react";
import { format, parseISO } from "date-fns";
import { toast } from "sonner";
import { Check, X } from "lucide-react";
import { DataTable } from "../../components/DataTable";
import { ApiError } from "../../lib/api";
import { useIdentityCandidates, useResolveIdentity } from "../../hooks/queries";
import type { IdentityCandidate } from "../../lib/types";
import type { ColumnDef } from "@tanstack/react-table";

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
    { accessorKey: "provider", header: "Provider" },
    { accessorKey: "external_id", header: "External ID" },
    {
      accessorKey: "member_name",
      header: "Suggested member",
      cell: (c) => c.getValue() ?? "—",
    },
    {
      accessorKey: "confidence",
      header: "Confidence",
      cell: (c) => `${Math.round((c.getValue() as number) * 100)}%`,
    },
    { accessorKey: "status", header: "Status" },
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
              isDisabled={!r.member_id}
              aria-label="Approve suggested member"
              onPress={() => act(r.id, "approve")}
            >
              <Check className="size-4" aria-hidden />
              Approve
            </Button>
            <Button size="sm" variant="ghost" onPress={() => act(r.id, "reject")}>
              <X className="size-4" aria-hidden />
              Reject
            </Button>
          </div>
        );
      },
    },
  ];

  return (
    <div className="space-y-6">
      <header className="flex items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold">Identity review</h1>
          <p className="text-sm text-default-500">
            Uncertain matches across sources — nothing merges automatically.
          </p>
        </div>
        <label className="flex flex-col gap-1 text-xs text-default-500">
          Status
          <select
            value={status}
            onChange={(e) => { setStatus(e.target.value); setPage(1); }}
            className="rounded-md border border-default-300 bg-transparent px-2 py-1 text-sm"
          >
            <option value="">Needs review</option>
            <option value="verified">Verified</option>
            <option value="rejected">Rejected</option>
            <option value="unmapped">Unmapped</option>
            <option value="suggested">Suggested</option>
          </select>
        </label>
      </header>
      <DataTable
        data={list.data?.data}
        columns={cols}
        isLoading={list.isLoading}
        error={list.error}
        page={list.data?.meta?.page}
        onPageChange={setPage}
        empty="Nothing needs review"
      />
    </div>
  );
}
