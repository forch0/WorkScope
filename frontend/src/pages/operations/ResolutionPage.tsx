import { useState } from "react";
import { DataTable } from "../../components/DataTable";
import { RangePicker, defaultRange } from "../../components/RangePicker";
import { ErrorState, LoadingState } from "../../components/states";
import { useOpsResolutionTimes } from "../../hooks/queries";
import type { ResolutionGroup } from "../../lib/types";
import type { ColumnDef } from "@tanstack/react-table";

const num = (v: number | null) => (v == null ? "—" : v.toFixed(1));

const cols: ColumnDef<ResolutionGroup, any>[] = [
  { accessorKey: "group", header: "Group" },
  { accessorKey: "resolved", header: "Resolved" },
  { accessorKey: "avg_hours", header: "Avg (hrs)", cell: (c) => num(c.getValue()) },
  { accessorKey: "median_hours", header: "Median (hrs)", cell: (c) => num(c.getValue()) },
  { accessorKey: "p90_hours", header: "P90 (hrs)", cell: (c) => num(c.getValue()) },
];

export function OpsResolutionPage() {
  const [range, setRange] = useState(defaultRange(30));
  const res = useOpsResolutionTimes(range);

  if (res.isLoading) return <LoadingState />;
  if (res.error) return <ErrorState error={res.error} />;

  return (
    <div className="space-y-6">
      <header className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="text-2xl font-semibold">Resolution analytics</h1>
        <RangePicker {...range} onChange={(r) => setRange({ from: r.from, to: r.to })} />
      </header>

      <section aria-label="Resolution time by category">
        <h2 className="mb-2 text-sm font-medium">By category</h2>
        <DataTable
          data={res.data?.data.by_category}
          columns={cols}
          empty="Nothing resolved in range"
        />
      </section>

      <section aria-label="Resolution time by department">
        <h2 className="mb-2 text-sm font-medium">By department</h2>
        <DataTable
          data={res.data?.data.by_department}
          columns={cols}
          empty="Nothing resolved in range"
        />
      </section>
    </div>
  );
}
