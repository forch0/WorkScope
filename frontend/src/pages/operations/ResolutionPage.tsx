import { useState } from "react";
import { Card, CardBody, CardHeader, PageHeader } from "../../components/ui";
import { DataTable } from "../../components/DataTable";
import { RangePicker, defaultRange } from "../../components/RangePicker";
import { ErrorState } from "../../components/states";
import { useOpsResolutionTimes } from "../../hooks/queries";
import type { ResolutionGroup } from "../../lib/types";
import type { ColumnDef } from "@tanstack/react-table";

const num = (v: number | null) =>
  v == null ? "—" : <span className="font-mono tabular-nums">{v.toFixed(1)}</span>;

const cols: ColumnDef<ResolutionGroup, any>[] = [
  { accessorKey: "group", header: "Group", cell: (c) => <span className="text-fg">{String(c.getValue())}</span> },
  { accessorKey: "resolved", header: "Resolved", cell: (c) => <span className="font-mono tabular-nums">{String(c.getValue())}</span> },
  { accessorKey: "avg_hours", header: "Avg (hrs)", cell: (c) => num(c.getValue()) },
  { accessorKey: "median_hours", header: "Median (hrs)", cell: (c) => num(c.getValue()) },
  { accessorKey: "p90_hours", header: "P90 (hrs)", cell: (c) => num(c.getValue()) },
];

export function OpsResolutionPage() {
  const [range, setRange] = useState(defaultRange(30));
  const res = useOpsResolutionTimes(range);

  if (res.error) return <ErrorState error={res.error} />;

  return (
    <div className="space-y-6">
      <PageHeader
        title="Resolution analytics"
        description="How long requests take to resolve, grouped by category and department"
        actions={<RangePicker {...range} onChange={(r) => setRange({ from: r.from, to: r.to })} />}
      />

      <Card>
        <CardHeader title="By category" />
        <CardBody>
          <DataTable
            data={res.data?.data.by_category}
            columns={cols}
            isLoading={res.isLoading}
            emptyTitle="Nothing resolved in range"
          />
        </CardBody>
      </Card>

      <Card>
        <CardHeader title="By department" />
        <CardBody>
          <DataTable
            data={res.data?.data.by_department}
            columns={cols}
            isLoading={res.isLoading}
            emptyTitle="Nothing resolved in range"
          />
        </CardBody>
      </Card>
    </div>
  );
}
