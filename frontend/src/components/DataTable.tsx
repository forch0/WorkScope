import { Button } from "@heroui/react";
import {
  flexRender,
  getCoreRowModel,
  useReactTable,
  type ColumnDef,
} from "@tanstack/react-table";
import { ChevronLeft, ChevronRight } from "lucide-react";
import { EmptyState, ErrorState, LoadingState } from "./states";
import type { PageMeta } from "../lib/types";

interface Props<T> {
  data: T[] | undefined;
  columns: ColumnDef<T, any>[];
  isLoading?: boolean;
  error?: unknown;
  page?: PageMeta;
  onPageChange?: (page: number) => void;
  empty?: string;
}

// Generic server-paginated table over TanStack Table — rendering only,
// sorting/filtering happen server-side via query params.
export function DataTable<T>({
  data,
  columns,
  isLoading,
  error,
  page,
  onPageChange,
  empty = "No rows",
}: Props<T>) {
  const table = useReactTable({
    data: data ?? [],
    columns,
    getCoreRowModel: getCoreRowModel(),
    manualPagination: true,
  });

  if (isLoading) return <LoadingState />;
  if (error) return <ErrorState error={error} />;
  if (!data?.length) return <EmptyState>{empty}</EmptyState>;

  return (
    <div className="overflow-x-auto">
      <table className="w-full text-sm">
        <thead>
          {table.getHeaderGroups().map((hg) => (
            <tr key={hg.id} className="border-b border-default-200 text-left">
              {hg.headers.map((h) => (
                <th
                  key={h.id}
                  scope="col"
                  className="px-3 py-2 font-medium text-default-500"
                >
                  {flexRender(h.column.columnDef.header, h.getContext())}
                </th>
              ))}
            </tr>
          ))}
        </thead>
        <tbody>
          {table.getRowModel().rows.map((row) => (
            <tr key={row.id} className="border-b border-default-100 last:border-0">
              {row.getVisibleCells().map((cell) => (
                <td key={cell.id} className="px-3 py-2">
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
          <span className="text-default-500">
            Page {page.page} · {page.total} rows
          </span>
          <Button
            variant="ghost"
            size="sm"
            isDisabled={page.page <= 1}
            onPress={() => onPageChange(page.page - 1)}
            aria-label="Previous page"
          >
            <ChevronLeft className="size-4" />
          </Button>
          <Button
            variant="ghost"
            size="sm"
            isDisabled={page.page * page.page_size >= page.total}
            onPress={() => onPageChange(page.page + 1)}
            aria-label="Next page"
          >
            <ChevronRight className="size-4" />
          </Button>
        </nav>
      )}
    </div>
  );
}
