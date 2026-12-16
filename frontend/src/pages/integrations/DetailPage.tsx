import { Button, Card } from "@heroui/react";
import { format, formatDistanceToNow, parseISO } from "date-fns";
import { useParams } from "react-router-dom";
import { RefreshCw } from "lucide-react";
import { toast } from "sonner";
import { DataTable } from "../../components/DataTable";
import { ErrorState, LoadingState } from "../../components/states";
import { ApiError } from "../../lib/api";
import { useIntegration, useSyncRuns, useTriggerSync } from "../../hooks/queries";
import type { SyncRun } from "../../lib/types";
import type { ColumnDef } from "@tanstack/react-table";

const fmt = (iso: string | null) => (iso ? format(parseISO(iso), "PPp") : "—");

const cols: ColumnDef<SyncRun, any>[] = [
  { accessorKey: "id", header: "Run" },
  {
    accessorKey: "status",
    header: "Status",
    cell: (c) => {
      const s: string = c.getValue();
      const bad = s === "FAILED";
      const warn = s === "PARTIALLY_COMPLETED" || s === "RETRYING";
      return (
        <span
          className={`rounded-full px-2 py-0.5 text-xs font-medium ${
            bad
              ? "bg-danger/10 text-danger"
              : warn
                ? "bg-warning/10 text-warning"
                : "bg-success/10 text-success"
          }`}
        >
          {s}
        </span>
      );
    },
  },
  {
    accessorKey: "started_at",
    header: "Started",
    cell: (c) => fmt(c.getValue()),
  },
  {
    id: "duration",
    header: "Duration",
    cell: (c) => {
      const r = c.row.original;
      if (!r.completed_at) return "—";
      const ms = parseISO(r.completed_at).getTime() - parseISO(r.started_at).getTime();
      return ms < 1000 ? `${ms}ms` : `${(ms / 1000).toFixed(1)}s`;
    },
  },
  { accessorKey: "records_processed", header: "Processed" },
  { accessorKey: "records_failed", header: "Failed" },
  {
    accessorKey: "error_summary",
    header: "Error",
    cell: (c) => c.getValue() ?? "—",
  },
];

export function IntegrationDetailPage() {
  const { id = "" } = useParams();
  const source = useIntegration(id);
  const runs = useSyncRuns(id);
  const trigger = useTriggerSync(id);

  if (source.isLoading) return <LoadingState />;
  if (source.error) return <ErrorState error={source.error} />;
  const s = source.data?.data;
  if (!s) return <ErrorState error={new Error("Source not found")} />;

  return (
    <div className="space-y-6">
      <header className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold">{s.name}</h1>
          <p className="text-sm text-default-500">
            {s.provider} · {s.status} ·{" "}
            {s.last_synced_at
              ? `last synced ${formatDistanceToNow(parseISO(s.last_synced_at), { addSuffix: true })}`
              : "never synced"}
            {" "}· every {s.sync_interval_minutes}m
          </p>
        </div>
        <Button
          onPress={() =>
            trigger.mutate(undefined, {
              onSuccess: () => toast.success("Sync queued"),
              onError: (e) =>
                toast.error(e instanceof ApiError ? e.message : "Trigger failed"),
            })
          }
          isDisabled={trigger.isPending}
        >
          <RefreshCw className="size-4" aria-hidden />
          {trigger.isPending ? "Queueing…" : "Sync now"}
        </Button>
      </header>

      <Card>
        <Card.Header className="p-4 pb-0">
          <Card.Title>Synchronisation history</Card.Title>
          <Card.Description>Newest first · refreshes every 15s</Card.Description>
        </Card.Header>
        <Card.Content className="p-4">
          <DataTable
            data={runs.data?.data}
            columns={cols}
            isLoading={runs.isLoading}
            error={runs.error}
            empty="No runs yet"
          />
        </Card.Content>
      </Card>
    </div>
  );
}
