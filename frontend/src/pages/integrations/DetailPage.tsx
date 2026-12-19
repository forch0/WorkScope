import { format, formatDistanceToNow, parseISO } from "date-fns";
import { Link, useParams } from "react-router-dom";
import { RefreshCw } from "lucide-react";
import { toast } from "sonner";
import { Button, Card, CardBody, CardHeader, PageHeader, StatusPill, statusTone } from "../../components/ui";
import { DataTable } from "../../components/DataTable";
import { ErrorState, LoadingState } from "../../components/states";
import { ApiError } from "../../lib/api";
import { useIntegration, useSyncRuns, useTriggerSync } from "../../hooks/queries";
import type { SyncRun } from "../../lib/types";
import type { ColumnDef } from "@tanstack/react-table";

const fmt = (iso: string | null) => (iso ? format(parseISO(iso), "PPp") : "—");

const cols: ColumnDef<SyncRun, any>[] = [
  { accessorKey: "id", header: "Run", cell: (c) => <span className="font-mono text-xs">#{String(c.getValue()).slice(0, 8)}</span> },
  {
    accessorKey: "status",
    header: "Status",
    cell: (c) => <StatusPill tone={statusTone(String(c.getValue()))} label={String(c.getValue())} />,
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
      return (
        <span className="font-mono tabular-nums">
          {ms < 1000 ? `${ms}ms` : `${(ms / 1000).toFixed(1)}s`}
        </span>
      );
    },
  },
  { accessorKey: "records_processed", header: "Processed", cell: (c) => <span className="font-mono tabular-nums">{String(c.getValue())}</span> },
  {
    accessorKey: "records_failed",
    header: "Failed",
    cell: (c) =>
      (c.getValue() as number) > 0 ? (
        <span className="font-mono tabular-nums text-danger">{String(c.getValue())}</span>
      ) : (
        <span className="font-mono tabular-nums">0</span>
      ),
  },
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
      <PageHeader
        title={s.name}
        description={
          <span className="flex items-center gap-3">
            <Link to="/app/integrations" className="text-fg-3 transition-colors hover:text-fg">
              ← Integrations
            </Link>
            <span className="font-mono text-xs">{s.provider}</span>
            <StatusPill tone={statusTone(s.status)} label={s.status} />
            <span>
              {s.last_synced_at
                ? `last synced ${formatDistanceToNow(parseISO(s.last_synced_at), { addSuffix: true })}`
                : "never synced"}{" "}
              · every {s.sync_interval_minutes}m
            </span>
          </span>
        }
        actions={
          <Button
            onClick={() =>
              trigger.mutate(undefined, {
                onSuccess: () => toast.success("Sync queued"),
                onError: (e) =>
                  toast.error(e instanceof ApiError ? e.message : "Trigger failed"),
              })
            }
            disabled={trigger.isPending}
          >
            <RefreshCw className="size-4" aria-hidden />
            {trigger.isPending ? "Queueing…" : "Sync now"}
          </Button>
        }
      />

      <Card>
        <CardHeader title="Synchronisation history" description="Newest first · refreshes every 15s" />
        <CardBody>
          <DataTable
            data={runs.data?.data}
            columns={cols}
            isLoading={runs.isLoading}
            error={runs.error}
            emptyTitle="No runs yet"
          />
        </CardBody>
      </Card>
    </div>
  );
}
