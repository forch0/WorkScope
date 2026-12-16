import { useState } from "react";
import { format, parseISO } from "date-fns";
import { DataTable } from "../../components/DataTable";
import { useAuditLogs } from "../../hooks/queries";
import type { AuditLogRow } from "../../lib/types";
import type { ColumnDef } from "@tanstack/react-table";

const cols: ColumnDef<AuditLogRow, any>[] = [
  { accessorKey: "id", header: "ID" },
  {
    accessorKey: "created_at",
    header: "When",
    cell: (c) => format(parseISO(c.getValue()), "d MMM HH:mm:ss"),
  },
  { accessorKey: "actor_email", header: "Actor", cell: (c) => c.getValue() ?? "system" },
  { accessorKey: "action", header: "Action" },
  { accessorKey: "resource_type", header: "Resource", cell: (c) => c.getValue() ?? "—" },
  { accessorKey: "resource_id", header: "Resource ID", cell: (c) => c.getValue() || "—" },
];

export function AdminAuditLogsPage() {
  const [action, setAction] = useState("");
  const [actor, setActor] = useState("");
  const [page, setPage] = useState(1);
  const logs = useAuditLogs({
    action: action || undefined,
    actor: actor || undefined,
    page,
    page_size: 50,
  });

  return (
    <div className="space-y-6">
      <header className="flex items-center justify-between gap-4">
        <h1 className="text-2xl font-semibold">Audit logs</h1>
        <div className="flex items-end gap-3">
          <label className="flex flex-col gap-1 text-xs text-default-500">
            Actor
            <input
              value={actor}
              onChange={(e) => { setActor(e.target.value); setPage(1); }}
              placeholder="email"
              className="w-44 rounded-md border border-default-300 bg-transparent px-2 py-1 text-sm"
            />
          </label>
          <label className="flex flex-col gap-1 text-xs text-default-500">
            Action
            <input
              value={action}
              onChange={(e) => { setAction(e.target.value); setPage(1); }}
              placeholder="e.g. auth.login"
              className="w-44 rounded-md border border-default-300 bg-transparent px-2 py-1 text-sm"
            />
          </label>
        </div>
      </header>
      <DataTable
        data={logs.data?.data}
        columns={cols}
        isLoading={logs.isLoading}
        error={logs.error}
        page={logs.data?.meta?.page}
        onPageChange={setPage}
        empty="No audit events"
      />
    </div>
  );
}
