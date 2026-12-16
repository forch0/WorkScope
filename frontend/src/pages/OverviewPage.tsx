import { useMemo, useState } from "react";
import { Card } from "@heroui/react";
import { formatDistanceToNow, parseISO } from "date-fns";
import { MetricCard } from "../components/MetricCard";
import { RangePicker, defaultRange } from "../components/RangePicker";
import { TrendChart } from "../components/TrendChart";
import { ErrorState, LoadingState } from "../components/states";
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
    <p className="text-xs text-default-400">
      {at
        ? `Data synced ${formatDistanceToNow(parseISO(at), { addSuffix: true })}`
        : "No sync data yet"}
    </p>
  );
}

// "How is the organisation operating?" — §8.2. Every panel shows the metric,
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

  if (eng.isLoading || ops.isLoading) return <LoadingState />;
  if (eng.error) return <ErrorState error={eng.error} />;
  if (ops.error) return <ErrorState error={ops.error} />;

  const e = eng.data?.data.current;
  const o = ops.data?.data.totals;
  const period = `${range.from} → ${range.to}`;

  return (
    <div className="space-y-6">
      <header className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold">Overview</h1>
          <Freshness meta={eng.data?.meta ?? ops.data?.meta} />
        </div>
        <RangePicker
          {...range}
          onChange={(r) =>
            setRange({ from: r.from, to: r.to, granularity: r.granularity ?? "week" })
          }
        />
      </header>

      <section aria-label="Organisation at a glance">
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-6">
          <MetricCard
            label="Issues open"
            value={e?.issues_open ?? "—"}
            hint="Open right now"
          />
          <MetricCard
            label="PRs open"
            value={e?.prs_open ?? "—"}
            hint="Awaiting merge"
          />
          <MetricCard
            label="Requests open"
            value={o?.open_now ?? "—"}
            hint="Internal backlog"
          />
          <MetricCard
            label="Median resolution"
            value={o?.median_resolution_hours ?? "—"}
            unit="hrs"
            hint={defOf("operations.resolution_time")}
          />
          <MetricCard
            label="Median issue age"
            value={e?.median_resolution_days ?? "—"}
            unit="days"
            hint={defOf("engineering.issue_resolution")}
          />
          <MetricCard
            label="Reopened rate"
            value={
              o?.reopened_rate != null
                ? `${Math.round(o.reopened_rate * 100)}%`
                : "—"
            }
            hint={defOf("operations.reopened_rate")}
          />
        </div>
        <p className="mt-2 text-xs text-default-400">Period: {period}</p>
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
            { key: "opened", label: "Opened", color: "var(--accent)" },
            { key: "closed", label: "Closed", color: "var(--success)" },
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
            { key: "created", label: "Created", color: "var(--accent)" },
            { key: "resolved", label: "Resolved", color: "var(--success)" },
            { key: "backlog", label: "Backlog", color: "var(--warning)" },
          ]}
        />
      </div>

      <section aria-label="Data sources">
        <Card>
          <Card.Header className="p-4 pb-0">
            <Card.Title>Data sources</Card.Title>
            <Card.Description>
              Connector health across the organisation
            </Card.Description>
          </Card.Header>
          <Card.Content className="p-4">
            {sources.isLoading ? (
              <LoadingState />
            ) : !sources.data?.data.length ? (
              <p className="text-sm text-default-500">
                No sources yet — connect one under Integrations.
              </p>
            ) : (
              <ul className="divide-y divide-default-100">
                {sources.data.data.map((s) => (
                  <li key={s.id} className="flex items-center justify-between py-2 text-sm">
                    <span className="font-medium">{s.name}</span>
                    <span className="text-default-500">
                      {s.provider} · {s.status} ·{" "}
                      {s.last_synced_at
                        ? `synced ${formatDistanceToNow(parseISO(s.last_synced_at), { addSuffix: true })}`
                        : "never synced"}
                    </span>
                  </li>
                ))}
              </ul>
            )}
          </Card.Content>
        </Card>
      </section>
    </div>
  );
}
