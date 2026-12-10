"use client";

import { useState } from "react";
import { apiBase } from "@/lib/api";

export function ExportButton({ path, q }: { path: string; q: string }) {
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function run(format: "csv" | "xlsx") {
    setBusy(true);
    setError("");
    try {
      const token = localStorage.getItem("token");
      const params = new URLSearchParams({ format });
      if (q) params.set("q", q);
      const res = await fetch(`${apiBase()}/api/${path}/export?${params.toString()}`, {
        headers: token ? { Authorization: `Bearer ${token}` } : {},
      });
      if (!res.ok) {
        const text = await res.text();
        let message = text || res.statusText;
        try {
          const parsed = JSON.parse(text) as { error?: string };
          if (parsed.error) message = parsed.error;
        } catch {
          /* plain text */
        }
        throw new Error(message);
      }
      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      const link = document.createElement("a");
      link.href = url;
      link.download = `${path}.${format}`;
      link.click();
      URL.revokeObjectURL(url);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Export failed");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="flex flex-wrap items-center gap-2">
      <button type="button" className="rounded border bg-white px-3 py-2 text-sm" disabled={busy} onClick={() => run("csv")}>
        Export CSV
      </button>
      <button type="button" className="rounded border bg-white px-3 py-2 text-sm" disabled={busy} onClick={() => run("xlsx")}>
        Export XLSX
      </button>
      {error ? <span className="text-sm text-red-700">{error}</span> : null}
    </div>
  );
}
