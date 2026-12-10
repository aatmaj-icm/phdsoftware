"use client";

import { useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api";

type LookupRow = { id: number; label: string; value_code?: string };

export function LookupSelect({
  url,
  value,
  onChange,
  disabled,
}: {
  url: string;
  value: string;
  onChange: (value: string) => void;
  disabled?: boolean;
}) {
  const query = useQuery({
    queryKey: ["lookup", url],
    queryFn: () => api<LookupRow[]>(url),
  });
  return (
    <select value={value} onChange={(event) => onChange(event.target.value)} disabled={disabled}>
      <option value="">Select</option>
      {(query.data ?? []).map((row) => (
        <option key={`${row.id}-${row.value_code ?? ""}`} value={row.value_code || String(row.id)}>
          {row.label}
        </option>
      ))}
    </select>
  );
}
