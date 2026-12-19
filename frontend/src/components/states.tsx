import { AlertCircle, Inbox } from "lucide-react";
import type { ReactNode } from "react";

// Content-shaped shimmer — never a bare spinner (design rule).
export function LoadingState({ label = "Loading" }: { label?: string }) {
  return (
    <div className="space-y-3 py-8" role="status" aria-label={label}>
      <span className="sr-only">{label}…</span>
      <div className="skeleton h-4 w-1/3" />
      <div className="skeleton h-4 w-2/3" />
      <div className="skeleton h-4 w-1/2" />
    </div>
  );
}

export function TableSkeleton({ rows = 5 }: { rows?: number }) {
  return (
    <div className="space-y-2 py-4" role="status" aria-label="Loading">
      <div className="skeleton h-8 w-full" />
      {Array.from({ length: rows }).map((_, i) => (
        <div key={i} className="skeleton h-10 w-full" />
      ))}
    </div>
  );
}

export function MetricSkeleton({ count = 6 }: { count?: number }) {
  return (
    <div
      className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-6"
      role="status"
      aria-label="Loading"
    >
      {Array.from({ length: count }).map((_, i) => (
        <div key={i} className="skeleton h-24 rounded-[10px]" />
      ))}
    </div>
  );
}

export function ErrorState({ error }: { error: unknown }) {
  const message =
    error instanceof Error ? error.message : "Something went wrong";
  return (
    <div
      className="flex items-center gap-2 py-12 justify-center text-sm text-danger"
      role="alert"
    >
      <AlertCircle className="size-4" aria-hidden />
      {message}
    </div>
  );
}

export function EmptyState({
  title,
  body,
  action,
  children,
}: {
  title?: ReactNode;
  body?: ReactNode;
  action?: ReactNode;
  children?: ReactNode;
}) {
  return (
    <div className="flex flex-col items-center gap-2 py-12 text-center">
      <Inbox className="size-6 text-fg-3" aria-hidden />
      {title && <p className="font-medium text-fg">{title}</p>}
      <div className="text-sm text-fg-3">{body ?? children}</div>
      {action && <div className="mt-2">{action}</div>}
    </div>
  );
}
