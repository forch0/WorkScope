import { AlertCircle, Inbox, Loader2 } from "lucide-react";
import type { ReactNode } from "react";

export function LoadingState({ label = "Loading" }: { label?: string }) {
  return (
    <div className="flex items-center gap-2 py-12 justify-center text-sm text-default-500" role="status">
      <Loader2 className="size-4 animate-spin" aria-hidden />
      {label}…
    </div>
  );
}

export function ErrorState({ error }: { error: unknown }) {
  const message =
    error instanceof Error ? error.message : "Something went wrong";
  return (
    <div className="flex items-center gap-2 py-12 justify-center text-sm text-danger" role="alert">
      <AlertCircle className="size-4" aria-hidden />
      {message}
    </div>
  );
}

export function EmptyState({ children }: { children: ReactNode }) {
  return (
    <div className="flex flex-col items-center gap-2 py-12 text-sm text-default-500">
      <Inbox className="size-6" aria-hidden />
      {children}
    </div>
  );
}
