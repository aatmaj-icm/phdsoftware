"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { FormEvent, useState } from "react";
import { api, apiBase, ApiError } from "@/lib/api";
import { ConfirmDeleteDialog } from "./ConfirmDeleteDialog";

type Doc = {
  id: number;
  category: string;
  file_name: string;
  uploaded_at: string;
};

const TEMPLATES = [
  { code: "admission_letter", title: "Admission letter" },
  { code: "thesis_communication", title: "Thesis communication" },
  { code: "viva_notice", title: "Viva notice" },
  { code: "award_notification", title: "Award notification" },
];

export function ScholarExtras({
  scholarId,
  canWrite,
  canDelete,
}: {
  scholarId: string;
  canWrite: boolean;
  canDelete: boolean;
}) {
  const client = useQueryClient();
  const [template, setTemplate] = useState(TEMPLATES[0].code);
  const [format, setFormat] = useState<"html" | "docx">("html");
  const [category, setCategory] = useState("identity");
  const [file, setFile] = useState<File | null>(null);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");
  const [pendingDelete, setPendingDelete] = useState<Doc | null>(null);

  const docs = useQuery({
    queryKey: ["documents", scholarId],
    queryFn: () => api<{ data: Doc[] }>(`/api/scholars/${scholarId}/documents`),
  });

  const upload = useMutation({
    mutationFn: async () => {
      if (!file) throw new ApiError(400, "Choose a file");
      const body = new FormData();
      body.set("category", category);
      body.set("file", file);
      return api<Doc>(`/api/scholars/${scholarId}/documents`, { method: "POST", body });
    },
    onSuccess: async () => {
      setFile(null);
      setMessage("Document uploaded");
      setError("");
      await client.invalidateQueries({ queryKey: ["documents", scholarId] });
    },
    onError: (err) => setError(err instanceof Error ? err.message : "Upload failed"),
  });

  const remove = useMutation({
    mutationFn: (docId: number) => api(`/api/scholars/${scholarId}/documents/${docId}`, { method: "DELETE" }),
    onSuccess: async () => {
      setPendingDelete(null);
      setError("");
      await client.invalidateQueries({ queryKey: ["documents", scholarId] });
    },
    onError: (err) => setError(err instanceof Error ? err.message : "Delete failed"),
  });

  async function generate(event: FormEvent) {
    event.preventDefault();
    setError("");
    setMessage("");
    try {
      const token = localStorage.getItem("token");
      const res = await fetch(`${apiBase()}/api/reports/generate`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          ...(token ? { Authorization: `Bearer ${token}` } : {}),
        },
        body: JSON.stringify({ template, scholar_id: Number(scholarId), format }),
      });
      if (!res.ok) {
        const text = await res.text();
        let messageText = text;
        try {
          const parsed = JSON.parse(text) as { error?: string };
          if (parsed.error) messageText = parsed.error;
        } catch {
          /* keep text */
        }
        throw new Error(messageText || res.statusText);
      }
      if (format === "html") {
        const html = await res.text();
        const blob = new Blob([html], { type: "text/html" });
        window.open(URL.createObjectURL(blob), "_blank", "noopener");
        return;
      }
      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      const link = document.createElement("a");
      link.href = url;
      link.download = `${template}.docx`;
      link.click();
      URL.revokeObjectURL(url);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not generate the report");
    }
  }

  async function download(doc: Doc) {
    setError("");
    const token = localStorage.getItem("token");
    const res = await fetch(`${apiBase()}/api/scholars/${scholarId}/documents/${doc.id}/download`, {
      headers: token ? { Authorization: `Bearer ${token}` } : {},
    });
    if (!res.ok) {
      setError("Download failed");
      return;
    }
    const blob = await res.blob();
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = doc.file_name;
    link.click();
    URL.revokeObjectURL(url);
  }

  return (
    <div className="mt-6 grid gap-4 lg:grid-cols-2">
      <section className="rounded border border-slate-200 bg-white p-4">
        <h2 className="font-semibold">Reports</h2>
        <form className="mt-3 space-y-3" onSubmit={generate}>
          <label className="field">
            <span>Template</span>
            <select value={template} onChange={(event) => setTemplate(event.target.value)}>
              {TEMPLATES.map((item) => (
                <option key={item.code} value={item.code}>
                  {item.title}
                </option>
              ))}
            </select>
          </label>
          <label className="field">
            <span>Format</span>
            <select value={format} onChange={(event) => setFormat(event.target.value as "html" | "docx")}>
              <option value="html">HTML</option>
              <option value="docx">DOCX</option>
            </select>
          </label>
          {canWrite ? (
            <button type="submit" className="rounded bg-indigo-700 px-3 py-2 text-sm text-white">
              Generate
            </button>
          ) : (
            <p className="text-sm text-slate-500">Viewers cannot generate reports.</p>
          )}
        </form>
      </section>
      <section className="rounded border border-slate-200 bg-white p-4">
        <h2 className="font-semibold">Documents</h2>
        {canWrite ? (
          <form
            className="mt-3 space-y-3"
            onSubmit={(event) => {
              event.preventDefault();
              setMessage("");
              upload.mutate();
            }}
          >
            <label className="field">
              <span>Category</span>
              <input value={category} onChange={(event) => setCategory(event.target.value)} maxLength={100} required />
            </label>
            <label className="field">
              <span>File (pdf, png, jpeg, docx, max 10MB)</span>
              <input
                type="file"
                accept=".pdf,.png,.jpg,.jpeg,.docx,application/pdf,image/png,image/jpeg"
                onChange={(event) => setFile(event.target.files?.[0] ?? null)}
              />
            </label>
            <button type="submit" className="rounded bg-indigo-700 px-3 py-2 text-sm text-white" disabled={upload.isPending}>
              Upload
            </button>
          </form>
        ) : null}
        <ul className="mt-4 divide-y text-sm">
          {(docs.data?.data ?? []).map((doc) => (
            <li key={doc.id} className="flex items-center justify-between gap-2 py-2">
              <div>
                <div className="font-medium">{doc.file_name}</div>
                <div className="text-slate-500">{doc.category}</div>
              </div>
              <div className="flex gap-3">
                <button type="button" className="text-indigo-700 hover:underline" onClick={() => download(doc)}>
                  Download
                </button>
                {canDelete ? (
                  <button type="button" className="text-red-700 hover:underline" onClick={() => setPendingDelete(doc)}>
                    Delete
                  </button>
                ) : null}
              </div>
            </li>
          ))}
          {(docs.data?.data ?? []).length === 0 ? <li className="py-2 text-slate-500">No documents</li> : null}
        </ul>
      </section>
      {message ? <p className="text-sm text-emerald-700 lg:col-span-2">{message}</p> : null}
      {error ? <p className="text-sm text-red-700 lg:col-span-2">{error}</p> : null}
      <ConfirmDeleteDialog
        open={pendingDelete != null}
        title={pendingDelete?.file_name || "document"}
        busy={remove.isPending}
        error={error}
        onCancel={() => setPendingDelete(null)}
        onConfirm={() => pendingDelete && remove.mutate(pendingDelete.id)}
      />
    </div>
  );
}
