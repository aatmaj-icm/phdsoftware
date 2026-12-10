"use client";

import { useQuery, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { FormEvent, useState } from "react";
import { api, type Page } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import type { MasterConfig } from "@/lib/masters";
import { ConfirmDeleteDialog } from "./ConfirmDeleteDialog";
import { ExportButton } from "./ExportButton";
import { MasterTable } from "./MasterTable";

export function MasterList({ config }: { config: MasterConfig }) {
  const { user } = useAuth();
  const canWrite = user?.role === "admin" || user?.role === "data_entry";
  const canDelete = user?.role === "admin";
  const client = useQueryClient();
  const [q, setQ] = useState("");
  const [search, setSearch] = useState("");
  const [page, setPage] = useState(1);
  const [pending, setPending] = useState<Record<string, unknown> | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const query = useQuery({
    queryKey: [config.key, "list", search, page],
    queryFn: () => {
      const params = new URLSearchParams({ page: String(page), page_size: "20" });
      if (search) params.set("q", search);
      return api<Page<Record<string, unknown>>>(`/api/${config.key}?${params.toString()}`);
    },
  });

  function onSearch(event: FormEvent) {
    event.preventDefault();
    setPage(1);
    setSearch(q);
  }

  async function confirmDelete() {
    if (!pending || !canDelete) return;
    setBusy(true);
    setError("");
    try {
      await api(`/api/${config.key}/${String(pending.id)}`, { method: "DELETE" });
      setPending(null);
      await client.invalidateQueries({ queryKey: [config.key, "list"] });
    } catch (err) {
      setError(err instanceof Error ? err.message : "Delete failed");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="text-2xl font-semibold">{config.plural}</h1>
        <div className="flex flex-wrap items-center gap-2">
          <ExportButton path={config.key} q={search} />
          {canWrite ? (
            <Link href={`/masters/${config.key}/new`} className="rounded bg-indigo-700 px-3 py-2 text-sm text-white">
              New
            </Link>
          ) : null}
        </div>
      </div>
      <form onSubmit={onSearch} className="flex gap-2">
        <input value={q} onChange={(event) => setQ(event.target.value)} placeholder="Search" className="max-w-sm" />
        <button type="submit" className="rounded border bg-white px-3 py-2 text-sm">
          Search
        </button>
      </form>
      {query.isError ? <p className="text-sm text-red-700">{(query.error as Error).message}</p> : null}
      {query.isLoading ? <p className="text-sm text-slate-500">Loading…</p> : null}
      {query.data ? (
        <MasterTable
          resource={config.key}
          columns={config.columns}
          rows={query.data.data}
          page={query.data.page}
          pageSize={query.data.page_size}
          total={query.data.total}
          onPage={setPage}
          canDelete={canDelete}
          onDelete={(row) => {
            setError("");
            setPending(row);
          }}
        />
      ) : null}
      {canDelete ? (
        <ConfirmDeleteDialog
          open={pending != null}
          title={config.title}
          busy={busy}
          error={error}
          onCancel={() => setPending(null)}
          onConfirm={confirmDelete}
        />
      ) : null}
    </div>
  );
}
