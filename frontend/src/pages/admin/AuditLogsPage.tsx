import { useState } from "react";
import { format, parseISO } from "date-fns";
import { Input, PageHeader } from "../../components/ui";
import { DataTable } from "../../components/DataTable";
import { useAuditLogs } from "../../hooks/queries";
import type { AuditLogRow } from "../../lib/types";
import type { ColumnDef } from "@tanstack/react-table";

const cols: ColumnDef<AuditLogRow, any>[] = [
  { accessorKey: "id", header: "ID", cell: (c) => <span className="font-mono text-xs">{String(c.getValue()).slice(0, 8)}</span> },
  {
    accessorKey: "created_at",
    header: "When",
    cell: (c) => <span className="font-mono text-xs">{format(parseISO(c.getValue()), "d MMM HH:mm:ss")}</span>,
  },
  { accessorKey: "actor_email", header: "Actor", cell: (c) => c.getValue() ?? "system" },
  { accessorKey: "action", header: "Action", cell: (c) => <span className="font-mono text-xs text-fg">{String(c.getValue())}</span> },
  { accessorKey: "resource_type", header: "Resource", cell: (c) => c.getValue() ?? "—" },
  { accessorKey: "resource_id", header: "Resource ID", cell: (c) => <span className="font-mono text-xs">{String(c.getValue() || "—").slice(0, 12)}</span> },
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
      <PageHeader
        title="Audit logs"
        description="Every mutation, attributed — who, what, when"
        actions={
          <div className="flex items-end gap-3">
            <label className="flex flex-col gap-1 text-xs text-fg-3">
              Actor
              <Input
                value={actor}
                onChange={(e) => { setActor(e.target.value); setPage(1); }}
                placeholder="email"
                className="w-44"
              />
            </label>
            <label className="flex flex-col gap-1 text-xs text-fg-3">
              Action
              <Input
                value={action}
                onChange={(e) => { setAction(e.target.value); setPage(1); }}
                placeholder="e.g. auth.login"
                className="w-44"
              />
            </label>
          </div>
        }
      />
      <DataTable
        data={logs.data?.data}
        columns={cols}
        isLoading={logs.isLoading}
        error={logs.error}
        page={logs.data?.meta?.page}
        onPageChange={setPage}
        emptyTitle="No audit events"
      />
    </div>
  );
}
