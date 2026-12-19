import { Card, CardBody, PageHeader, StatusPill, statusTone } from "../../components/ui";
import { DataTable } from "../../components/DataTable";
import { useUsers } from "../../hooks/queries";
import type { User } from "../../lib/types";
import type { ColumnDef } from "@tanstack/react-table";

const cols: ColumnDef<User, any>[] = [
  { accessorKey: "display_name", header: "Name", cell: (c) => <span className="text-fg">{String(c.getValue())}</span> },
  { accessorKey: "email", header: "Email", cell: (c) => <span className="font-mono text-xs">{String(c.getValue())}</span> },
  {
    accessorKey: "status",
    header: "Status",
    cell: (c) => <StatusPill tone={statusTone(String(c.getValue()))} label={String(c.getValue())} />,
  },
  {
    accessorKey: "roles",
    header: "Roles",
    cell: (c) => (c.getValue() as string[]).join(", "),
  },
];

export function AdminUsersPage() {
  const users = useUsers();
  return (
    <div className="space-y-6">
      <PageHeader
        title="Users & Roles"
        description="Workspace members and their assigned roles"
      />
      <Card>
        <CardBody>
          <DataTable
            data={users.data?.data}
            columns={cols}
            isLoading={users.isLoading}
            error={users.error}
            emptyTitle="No users"
          />
        </CardBody>
      </Card>
    </div>
  );
}
