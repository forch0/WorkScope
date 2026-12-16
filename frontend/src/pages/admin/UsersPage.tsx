import { DataTable } from "../../components/DataTable";
import { useUsers } from "../../hooks/queries";
import type { User } from "../../lib/types";
import type { ColumnDef } from "@tanstack/react-table";

const cols: ColumnDef<User, any>[] = [
  { accessorKey: "display_name", header: "Name" },
  { accessorKey: "email", header: "Email" },
  { accessorKey: "status", header: "Status" },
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
      <h1 className="text-2xl font-semibold">Users & Roles</h1>
      <DataTable
        data={users.data?.data}
        columns={cols}
        isLoading={users.isLoading}
        error={users.error}
        empty="No users"
      />
    </div>
  );
}
