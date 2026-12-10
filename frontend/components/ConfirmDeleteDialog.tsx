"use client";

export function ConfirmDeleteDialog({
  open,
  title,
  busy,
  error,
  onCancel,
  onConfirm,
}: {
  open: boolean;
  title: string;
  busy?: boolean;
  error?: string;
  onCancel: () => void;
  onConfirm: () => void;
}) {
  if (!open) return null;
  return (
    <div className="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/40 p-4">
      <div className="w-full max-w-md rounded-lg bg-white p-5 shadow-lg">
        <h2 className="text-lg font-semibold">Delete {title}?</h2>
        <p className="mt-2 text-sm text-slate-600">This soft-deletes the record. It stays in the database and drops out of lists.</p>
        {error ? <p className="mt-3 text-sm text-red-700">{error}</p> : null}
        <div className="mt-4 flex justify-end gap-2">
          <button type="button" className="rounded border px-3 py-2 text-sm" onClick={onCancel} disabled={busy}>
            Cancel
          </button>
          <button type="button" className="rounded bg-red-700 px-3 py-2 text-sm text-white disabled:opacity-50" onClick={onConfirm} disabled={busy}>
            Delete
          </button>
        </div>
      </div>
    </div>
  );
}
