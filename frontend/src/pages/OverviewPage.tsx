import { useMemo, useState } from "react";
import { formatDistanceToNow, parseISO } from "date-fns";
import { Link } from "react-router-dom";
import { Card, CardBody, CardHeader, PageHeader, StatusPill, statusTone } from "../components/ui";
import { MetricCard } from "../components/MetricCard";
import { RangePicker, defaultRange } from "../components/RangePicker";
import { TrendChart } from "../components/TrendChart";
import { ErrorState, LoadingState, MetricSkeleton } from "../components/states";
import {
  useEngOverview,
  useIssueTrends,
  useMetricDefinitions,
  useOpsOverview,
  useOpsTrends,
  useIntegrations,
} from "../hooks/queries";
import type { Meta } from "../lib/types";

function Freshness({ meta }: { meta?: Meta }) {
  const at = meta?.freshness?.last_synced_at;
  return (
    <span className="text-sm text-fg-3">
      {at
        ? `Data synced ${formatDistanceToNow(parseISO(at), { addSuffix: true })}`
        : "No sync data yet"}
    </span>
  );
}

// "How is the organisation operating?" — every panel shows the metric,
// period, units and freshness; definitions come from /analytics/metrics.
export function OverviewPage() {
  const [range, setRange] = useState(() => ({
    ...defaultRange(30),
    granularity: "week",
  }));

  const eng = useEngOverview(range);
  const ops = useOpsOverview(range);
  const engTrends = useIssueTrends(range);
  const opsTrends = useOpsTrends(range);
  const sources = useIntegrations();
  const defs = useMetricDefinitions();

  const defOf = useMemo(() => {
    const m = new Map(defs.data?.data.map((d) => [d.key, d]) ?? []);
    return (key: string) => m.get(key)?.definition;
  }, [defs.data]);

  if (eng.error) return <ErrorState error={eng.error} />;
  if (ops.error) return <ErrorState error={ops.error} />;

  const e = eng.data?.data.current;
  const o = ops.data?.data.totals;
  const period = `${range.from} → ${range.to}`;

  return (
    <div className="space-y-6">
      <PageHeader
        title="Overview"
        description={<Freshness meta={eng.data?.meta ?? ops.data?.meta} />}
        actions={
          <RangePicker
            {...range}
            onChange={(r) =>
              setRange({ from: r.from, to: r.to, granularity: r.granularity ?? "week" })
            }
          />
        }
      />

      <section aria-label="Organisation at a glance">
        {eng.isLoading || ops.isLoading ? (
          <MetricSkeleton />
        ) : (
          <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-6">
            <MetricCard
              label="Issues open"
              value={e?.issues_open ?? "—"}
              hint="Open right now"
              tone="systems"
            />
            <MetricCard
              label="PRs open"
              value={e?.prs_open ?? "—"}
              hint="Awaiting merge"
              tone="systems"
            />
            <MetricCard
              label="Requests open"
              value={o?.open_now ?? "—"}
              hint="Internal backlog"
              tone="people"
            />
            <MetricCard
              label="Median resolution"
              value={o?.median_resolution_hours ?? "—"}
              unit="hrs"
              hint={defOf("operations.resolution_time")}
              tone="people"
            />
            <MetricCard
              label="Median issue age"
              value={e?.median_resolution_days ?? "—"}
              unit="days"
              hint={defOf("engineering.issue_resolution")}
              tone="warn"
            />
            <MetricCard
              label="Reopened rate"
              value={
                o?.reopened_rate != null
                  ? `${Math.round(o.reopened_rate * 100)}%`
                  : "—"
              }
              hint={defOf("operations.reopened_rate")}
              tone="insight"
            />
          </div>
        )}
        <p className="mt-2 font-mono text-xs text-fg-3">Period: {period}</p>
      </section>

      <div className="grid gap-4 lg:grid-cols-2">
        <TrendChart
          title="Issue activity"
          hint={`Opened vs closed · ${period}`}
          data={engTrends.data?.data as Record<string, unknown>[] | undefined}
          xKey="bucket"
          isLoading={engTrends.isLoading}
          error={engTrends.error}
          series={[
            { key: "opened", label: "Opened", color: "var(--systems)" },
            { key: "closed", label: "Closed", color: "var(--insight)" },
          ]}
        />
        <TrendChart
          title="Request backlog"
          hint={`Created vs resolved, cumulative backlog · ${period}`}
          data={opsTrends.data?.data as Record<string, unknown>[] | undefined}
          xKey="bucket"
          isLoading={opsTrends.isLoading}
          error={opsTrends.error}
          series={[
            { key: "created", label: "Created", color: "var(--people)" },
            { key: "resolved", label: "Resolved", color: "var(--insight)" },
            { key: "backlog", label: "Backlog", color: "var(--warn)" },
          ]}
        />
      </div>

      <section aria-label="Data sources">
        <Card>
          <CardHeader
            title="Data sources"
            description="Connector health across the organisation"
            actions={
              <Link
                to="/app/integrations"
                className="text-sm text-accent transition-colors hover:brightness-110"
              >
                Manage →
              </Link>
            }
          />
          <CardBody>
            {sources.isLoading ? (
              <LoadingState />
            ) : !sources.data?.data.length ? (
              <p className="text-sm text-fg-3">
                No sources yet — connect one under Integrations.
              </p>
            ) : (
              <ul className="divide-y divide-line">
                {sources.data.data.map((s) => (
                  <li key={s.id} className="flex items-center justify-between py-2.5 text-sm">
                    <span className="font-medium text-fg">{s.name}</span>
                    <span className="flex items-center gap-3 text-fg-3">
                      <span className="font-mono text-xs">{s.provider}</span>
                      <StatusPill tone={statusTone(s.status)} label={s.status} />
                      <span className="text-xs">
                        {s.last_synced_at
                          ? `synced ${formatDistanceToNow(parseISO(s.last_synced_at), { addSuffix: true })}`
                          : "never synced"}
                      </span>
                    </span>
                  </li>
                ))}
              </ul>
            )}
          </CardBody>
        </Card>
      </section>
    </div>
  );
}
