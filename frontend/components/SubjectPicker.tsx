"use client";

import { useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api";

type Row = { id: number; label: string };

export function SubjectPicker({
  value,
  onChange,
  disabled,
}: {
  value: number[];
  onChange: (ids: number[]) => void;
  disabled?: boolean;
}) {
  const query = useQuery({
    queryKey: ["lookup", "/api/lookups/subjects"],
    queryFn: () => api<Row[]>("/api/lookups/subjects"),
  });
  const selected = new Set(value);
  return (
    <div className="max-h-52 space-y-1 overflow-auto rounded border border-slate-200 bg-white p-2">
      {(query.data ?? []).length === 0 ? <p className="text-sm text-slate-500">No subjects yet</p> : null}
      {(query.data ?? []).map((row) => (
        <label key={row.id} className="flex items-center gap-2 text-sm">
          <input
            type="checkbox"
            className="h-4 w-4"
            checked={selected.has(row.id)}
            disabled={disabled}
            onChange={(event) => {
              if (event.target.checked) onChange([...value, row.id]);
              else onChange(value.filter((id) => id !== row.id));
            }}
          />
          {row.label}
        </label>
      ))}
    </div>
  );
}
