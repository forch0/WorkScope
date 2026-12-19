import { useState } from "react";
import { format, parseISO } from "date-fns";
import { toast } from "sonner";
import { Check } from "lucide-react";
import { Button, PageHeader, StatusPill, statusTone } from "../../components/ui";
import { DataTable } from "../../components/DataTable";
import { ApiError } from "../../lib/api";
import { useDataQuality, useResolveDq } from "../../hooks/queries";
import type { DqFinding } from "../../lib/types";
import type { ColumnDef } from "@tanstack/react-table";

export function AdminDataQualityPage() {
  const [unresolvedOnly, setUnresolvedOnly] = useState(true);
  const [page, setPage] = useState(1);
  const dq = useDataQuality({ unresolved: unresolvedOnly, page, page_size: 50 });
  const resolve = useResolveDq();

  const cols: ColumnDef<DqFinding, any>[] = [
    { accessorKey: "issue_type", header: "Type", cell: (c) => <span className="font-mono text-xs">{String(c.getValue())}</span> },
    { accessorKey: "entity_type", header: "Entity", cell: (c) => c.getValue() ?? "—" },
    { accessorKey: "external_id", header: "External ID", cell: (c) => <span className="font-mono text-xs">{String(c.getValue() ?? "—")}</span> },
    { accessorKey: "source_name", header: "Source", cell: (c) => c.getValue() ?? "—" },
    { accessorKey: "detail", header: "Detail", cell: (c) => <span className="text-fg">{String(c.getValue() ?? "")}</span> },
    {
      accessorKey: "detected_at",
      header: "Detected",
      cell: (c) => format(parseISO(c.getValue()), "d MMM HH:mm"),
    },
    {
      accessorKey: "resolved_at",
      header: "Resolved",
      cell: (c) =>
        c.getValue() ? (
          <StatusPill tone="insight" label={format(parseISO(c.getValue()), "d MMM HH:mm")} />
        ) : (
          <StatusPill tone={statusTone("open")} label="open" />
        ),
    },
    {
      id: "actions",
      header: "",
      cell: (c) =>
        !c.row.original.resolved_at && (
          <Button
            size="sm"
            variant="ghost"
            onClick={() =>
              resolve.mutate(c.row.original.id, {
                onSuccess: () => toast.success("Finding resolved"),
                onError: (e) =>
                  toast.error(e instanceof ApiError ? e.message : "Failed"),
              })
            }
          >
            <Check className="size-4 text-insight" aria-hidden />
            Resolve
          </Button>
        ),
    },
  ];

  return (
    <div className="space-y-6">
      <PageHeader
        title="Data quality"
        description="Findings surfaced during normalisation — duplicates, orphans, unparseable rows"
        actions={
          <label className="flex items-center gap-2 text-sm text-fg-2">
            <input
              type="checkbox"
              checked={unresolvedOnly}
              onChange={(e) => { setUnresolvedOnly(e.target.checked); setPage(1); }}
              className="accent-[#3ddc97]"
            />
            Unresolved only
          </label>
        }
      />
      <DataTable
        data={dq.data?.data}
        columns={cols}
        isLoading={dq.isLoading}
        error={dq.error}
        page={dq.data?.meta?.page}
        onPageChange={setPage}
        emptyTitle="No findings"
        empty="Data is clean"
      />
    </div>
  );
}
