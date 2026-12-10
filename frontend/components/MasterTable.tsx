"use client";

import Link from "next/link";

export function MasterTable({
  resource,
  columns,
  rows,
  page,
  pageSize,
  total,
  onPage,
  canDelete,
  onDelete,
}: {
  resource: string;
  columns: { key: string; label: string }[];
  rows: Record<string, unknown>[];
  page: number;
  pageSize: number;
  total: number;
  onPage: (page: number) => void;
  canDelete: boolean;
  onDelete: (row: Record<string, unknown>) => void;
}) {
  const pages = Math.max(1, Math.ceil(total / pageSize));
  return (
    <div>
      <div className="overflow-x-auto rounded border border-slate-200 bg-white">
        <table className="w-full text-left text-sm">
          <thead className="bg-slate-50 text-slate-600">
            <tr>
              <th className="px-3 py-2 font-medium">ID</th>
              {columns.map((column) => (
                <th key={column.key} className="px-3 py-2 font-medium">
                  {column.label}
                </th>
              ))}
              <th className="px-3 py-2 font-medium">Actions</th>
            </tr>
          </thead>
          <tbody>
            {rows.length === 0 ? (
              <tr>
                <td className="px-3 py-6 text-slate-500" colSpan={columns.length + 2}>
                  No records
                </td>
              </tr>
            ) : (
              rows.map((row) => (
                <tr key={String(row.id)} className="border-t border-slate-100">
                  <td className="px-3 py-2">{String(row.id ?? "")}</td>
                  {columns.map((column) => (
                    <td key={column.key} className="px-3 py-2">
                      {row[column.key] == null || row[column.key] === "" ? "—" : String(row[column.key])}
                    </td>
                  ))}
                  <td className="px-3 py-2">
                    <div className="flex gap-3">
                      <Link className="text-indigo-700 hover:underline" href={`/masters/${resource}/${String(row.id)}`}>
                        Edit
                      </Link>
                      {canDelete ? (
                        <button type="button" className="text-red-700 hover:underline" onClick={() => onDelete(row)}>
                          Delete
                        </button>
                      ) : null}
                    </div>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
      <div className="mt-3 flex items-center justify-between text-sm text-slate-600">
        <span>{total} records</span>
        <div className="flex items-center gap-2">
          <button
            type="button"
            className="rounded border bg-white px-3 py-1 disabled:opacity-40"
            disabled={page <= 1}
            onClick={() => onPage(page - 1)}
          >
            Previous
          </button>
          <span>
            Page {page} of {pages}
          </span>
          <button
            type="button"
            className="rounded border bg-white px-3 py-1 disabled:opacity-40"
            disabled={page >= pages}
            onClick={() => onPage(page + 1)}
          >
            Next
          </button>
        </div>
      </div>
    </div>
  );
}
