import { Card } from "@heroui/react";
import {
  CartesianGrid,
  Legend,
  Line,
  LineChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import { format, parseISO } from "date-fns";
import { ErrorState, LoadingState } from "./states";

interface Series {
  key: string;
  label: string;
  color: string;
}

interface Props {
  title: string;
  hint?: string;
  data: Record<string, unknown>[] | undefined;
  xKey: string;
  series: Series[];
  isLoading?: boolean;
  error?: unknown;
}

// Line chart with a text alternative: the same series rendered as a table
// for screen readers / users who prefer data over visuals (§8.3, §13).
export function TrendChart({ title, hint, data, xKey, series, isLoading, error }: Props) {
  return (
    <Card>
      <Card.Header className="p-4 pb-0">
        <Card.Title>{title}</Card.Title>
        {hint && <Card.Description>{hint}</Card.Description>}
      </Card.Header>
      <Card.Content className="p-4">
        {isLoading ? (
          <LoadingState />
        ) : error ? (
          <ErrorState error={error} />
        ) : !data?.length ? (
          <p className="py-8 text-center text-sm text-default-500">No data in range</p>
        ) : (
          <>
            <div className="h-64" aria-hidden>
              <ResponsiveContainer width="100%" height="100%">
                <LineChart data={data} margin={{ top: 8, right: 8, bottom: 0, left: -16 }}>
                  <CartesianGrid strokeDasharray="3 3" stroke="var(--border)" />
                  <XAxis
                    dataKey={xKey}
                    tickFormatter={(v: string) => {
                      try {
                        return format(parseISO(v), "d MMM");
                      } catch {
                        return v;
                      }
                    }}
                    fontSize={12}
                  />
                  <YAxis allowDecimals={false} fontSize={12} />
                  <Tooltip
                    labelFormatter={(v) => {
                      try {
                        return format(parseISO(String(v)), "PP");
                      } catch {
                        return String(v);
                      }
                    }}
                  />
                  <Legend />
                  {series.map((s) => (
                    <Line
                      key={s.key}
                      type="monotone"
                      dataKey={s.key}
                      name={s.label}
                      stroke={s.color}
                      strokeWidth={2}
                      dot={false}
                    />
                  ))}
                </LineChart>
              </ResponsiveContainer>
            </div>
            <details className="mt-2">
              <summary className="cursor-pointer text-xs text-default-500">
                View as table
              </summary>
              <table className="mt-2 w-full text-xs">
                <thead>
                  <tr className="border-b border-default-200 text-left">
                    <th scope="col" className="py-1 pr-2">Date</th>
                    {series.map((s) => (
                      <th key={s.key} scope="col" className="py-1 pr-2">
                        {s.label}
                      </th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {data.map((row, i) => (
                    <tr key={i} className="border-b border-default-100">
                      <td className="py-1 pr-2">
                        {(() => {
                          try {
                            return format(parseISO(String(row[xKey])), "PP");
                          } catch {
                            return String(row[xKey]);
                          }
                        })()}
                      </td>
                      {series.map((s) => (
                        <td key={s.key} className="py-1 pr-2 tabular-nums">
                          {String(row[s.key] ?? "")}
                        </td>
                      ))}
                    </tr>
                  ))}
                </tbody>
              </table>
            </details>
          </>
        )}
      </Card.Content>
    </Card>
  );
}
