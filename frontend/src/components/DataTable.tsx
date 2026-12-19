import {
  flexRender,
  getCoreRowModel,
  useReactTable,
  type ColumnDef,
} from "@tanstack/react-table";
import { ChevronLeft, ChevronRight } from "lucide-react";
import { EmptyState, ErrorState, TableSkeleton } from "./states";
import type { PageMeta } from "../lib/types";

interface Props<T> {
  data: T[] | undefined;
  columns: ColumnDef<T, any>[];
  isLoading?: boolean;
  error?: unknown;
  page?: PageMeta;
  onPageChange?: (page: number) => void;
  empty?: string;
  emptyTitle?: string;
}

// Generic server-paginated table over TanStack Table — rendering only,
// sorting/filtering happen server-side via query params. Mono uppercase
// headers, hairline rows, surface-2 hover, IDs/money in mono.
export function DataTable<T>({
  data,
  columns,
  isLoading,
  error,
  page,
  onPageChange,
  empty = "No rows",
  emptyTitle,
}: Props<T>) {
  const table = useReactTable({
    data: data ?? [],
    columns,
    getCoreRowModel: getCoreRowModel(),
    manualPagination: true,
  });

  if (isLoading) return <TableSkeleton />;
  if (error) return <ErrorState error={error} />;
  if (!data?.length) return <EmptyState title={emptyTitle} body={empty} />;

  return (
    <div className="overflow-x-auto">
      <table className="w-full text-sm">
        <thead>
          {table.getHeaderGroups().map((hg) => (
            <tr key={hg.id} className="border-b border-line text-left">
              {hg.headers.map((h) => (
                <th
                  key={h.id}
                  scope="col"
                  className="px-3 py-2 font-mono text-[10px] font-medium uppercase tracking-[0.14em] text-fg-3"
                >
                  {flexRender(h.column.columnDef.header, h.getContext())}
                </th>
              ))}
            </tr>
          ))}
        </thead>
        <tbody>
          {table.getRowModel().rows.map((row) => (
            <tr
              key={row.id}
              className="border-b border-line text-fg-2 transition-colors last:border-0 hover:bg-surface-2"
            >
              {row.getVisibleCells().map((cell) => (
                <td key={cell.id} className="px-3 py-2.5">
                  {flexRender(cell.column.columnDef.cell, cell.getContext())}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
      {page && onPageChange && page.total > page.page_size && (
        <nav
          className="mt-3 flex items-center justify-end gap-3 text-sm"
          aria-label="Pagination"
        >
          <span className="font-mono text-xs text-fg-3">
            page {page.page} · {page.total} rows
          </span>
          <button
            type="button"
            disabled={page.page <= 1}
            onClick={() => onPageChange(page.page - 1)}
            aria-label="Previous page"
            className="rounded-md p-1.5 text-fg-2 transition-colors hover:bg-surface-2 hover:text-fg disabled:opacity-40"
          >
            <ChevronLeft className="size-4" />
          </button>
          <button
            type="button"
            disabled={page.page * page.page_size >= page.total}
            onClick={() => onPageChange(page.page + 1)}
            aria-label="Next page"
            className="rounded-md p-1.5 text-fg-2 transition-colors hover:bg-surface-2 hover:text-fg disabled:opacity-40"
          >
            <ChevronRight className="size-4" />
          </button>
        </nav>
      )}
    </div>
  );
}
