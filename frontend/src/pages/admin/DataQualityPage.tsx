import { useState } from "react";
import { Button } from "@heroui/react";
import { format, parseISO } from "date-fns";
import { toast } from "sonner";
import { Check } from "lucide-react";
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
    { accessorKey: "issue_type", header: "Type" },
    { accessorKey: "entity_type", header: "Entity", cell: (c) => c.getValue() ?? "—" },
    { accessorKey: "external_id", header: "External ID", cell: (c) => c.getValue() ?? "—" },
    { accessorKey: "source_name", header: "Source", cell: (c) => c.getValue() ?? "—" },
    { accessorKey: "detail", header: "Detail" },
    {
      accessorKey: "detected_at",
      header: "Detected",
      cell: (c) => format(parseISO(c.getValue()), "d MMM HH:mm"),
    },
    {
      accessorKey: "resolved_at",
      header: "Resolved",
      cell: (c) => (c.getValue() ? format(parseISO(c.getValue()), "d MMM HH:mm") : "—"),
    },
    {
      id: "actions",
      header: "",
      cell: (c) =>
        !c.row.original.resolved_at && (
          <Button
            size="sm"
            variant="ghost"
            onPress={() =>
              resolve.mutate(c.row.original.id, {
                onSuccess: () => toast.success("Finding resolved"),
                onError: (e) =>
                  toast.error(e instanceof ApiError ? e.message : "Failed"),
              })
            }
          >
            <Check className="size-4" aria-hidden />
            Resolve
          </Button>
        ),
    },
  ];

  return (
    <div className="space-y-6">
      <header className="flex items-center justify-between gap-4">
        <h1 className="text-2xl font-semibold">Data quality</h1>
        <label className="flex items-center gap-2 text-sm">
          <input
            type="checkbox"
            checked={unresolvedOnly}
            onChange={(e) => { setUnresolvedOnly(e.target.checked); setPage(1); }}
          />
          Unresolved only
        </label>
      </header>
      <DataTable
        data={dq.data?.data}
        columns={cols}
        isLoading={dq.isLoading}
        error={dq.error}
        page={dq.data?.meta?.page}
        onPageChange={setPage}
        empty="No findings — data is clean"
      />
    </div>
  );
}
