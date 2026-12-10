"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useMemo, useState } from "react";
import { Controller, useForm } from "react-hook-form";
import { api, ApiError } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import {
  buildSchema,
  defaultValues,
  lookupURL,
  sectionsOf,
  toForm,
  toPayload,
  type FormValues,
  type MasterConfig,
} from "@/lib/masters";
import { LookupSelect } from "./LookupSelect";
import { ScholarExtras } from "./ScholarExtras";
import { SubjectPicker } from "./SubjectPicker";

export function MasterForm({ config, id }: { config: MasterConfig; id?: string }) {
  const router = useRouter();
  const { user } = useAuth();
  const canWrite = user?.role === "admin" || user?.role === "data_entry";
  const canDelete = user?.role === "admin";
  const schema = useMemo(() => buildSchema(config.fields), [config.fields]);
  const form = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: defaultValues(config.fields),
  });
  const [error, setError] = useState("");
  const [subjectIds, setSubjectIds] = useState<number[]>([]);
  const values = form.watch();

  const record = useQuery({
    queryKey: [config.key, id],
    enabled: Boolean(id),
    queryFn: () => api<Record<string, unknown>>(`/api/${config.key}/${id}`),
  });
  const linked = useQuery({
    queryKey: [config.key, id, "subjects"],
    enabled: Boolean(id && config.subjects),
    queryFn: () => api<{ subject_ids: number[] }>(`/api/${config.key}/${id}/subjects`),
  });

  useEffect(() => {
    if (record.data) form.reset(toForm(record.data, config.fields));
  }, [record.data, config.fields, form]);

  useEffect(() => {
    if (linked.data) setSubjectIds(linked.data.subject_ids ?? []);
  }, [linked.data]);

  async function onSubmit(input: FormValues) {
    if (!canWrite) return;
    setError("");
    const payload = toPayload(input, config.fields);
    try {
      if (id) {
        await api(`/api/${config.key}/${id}`, { method: "PUT", body: JSON.stringify(payload) });
        if (config.subjects) {
          await api(`/api/${config.key}/${id}/subjects`, {
            method: "PUT",
            body: JSON.stringify({ subject_ids: subjectIds }),
          });
        }
        router.push(`/masters/${config.key}`);
        return;
      }
      const created = await api<{ id: number }>(`/api/${config.key}`, { method: "POST", body: JSON.stringify(payload) });
      if (config.subjects) {
        await api(`/api/${config.key}/${created.id}/subjects`, {
          method: "PUT",
          body: JSON.stringify({ subject_ids: subjectIds }),
        });
      }
      router.push(`/masters/${config.key}`);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : err instanceof Error ? err.message : "Save failed");
    }
  }

  const sections = sectionsOf(config.fields);
  return (
    <div>
      <div className="mb-4 flex items-center justify-between">
        <div>
          <Link href={`/masters/${config.key}`} className="text-sm text-indigo-700 hover:underline">
            Back to {config.plural.toLowerCase()}
          </Link>
          <h1 className="text-2xl font-semibold">{id ? `Edit ${config.title}` : `New ${config.title}`}</h1>
        </div>
      </div>
      {record.isError ? <p className="mb-3 text-sm text-red-700">{(record.error as Error).message}</p> : null}
      <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-4">
        {sections.map((section) => (
          <section key={section} className="rounded border border-slate-200 bg-white p-4">
            <h2 className="mb-3 font-semibold">{section}</h2>
            <div className="grid gap-3 md:grid-cols-2">
              {config.fields
                .filter((field) => (field.section || "Details") === section)
                .map((field) => (
                  <label key={field.name} className={`field ${field.type === "textarea" ? "md:col-span-2" : ""}`}>
                    <span>
                      {field.label}
                      {field.required ? " *" : ""}
                    </span>
                    {field.type === "checkbox" ? (
                      <Controller
                        name={field.name}
                        control={form.control}
                        render={({ field: rhf }) => (
                          <input
                            type="checkbox"
                            className="h-4 w-4"
                            checked={Boolean(rhf.value)}
                            disabled={!canWrite}
                            onChange={(event) => rhf.onChange(event.target.checked)}
                          />
                        )}
                      />
                    ) : field.type === "lookup" || field.type === "static" ? (
                      <Controller
                        name={field.name}
                        control={form.control}
                        render={({ field: rhf }) => (
                          <LookupSelect
                            url={lookupURL(field, values)}
                            value={String(rhf.value ?? "")}
                            onChange={rhf.onChange}
                            disabled={!canWrite}
                          />
                        )}
                      />
                    ) : field.type === "textarea" ? (
                      <textarea rows={3} disabled={!canWrite} maxLength={field.max} {...form.register(field.name)} />
                    ) : (
                      <input
                        type={field.type === "date" ? "date" : field.type === "number" ? "number" : "text"}
                        step={field.type === "number" ? "any" : undefined}
                        disabled={!canWrite}
                        maxLength={field.type === "text" ? field.max : undefined}
                        {...form.register(field.name)}
                      />
                    )}
                    {form.formState.errors[field.name] ? (
                      <em className="mt-1 block text-xs not-italic text-red-700">
                        {String(form.formState.errors[field.name]?.message || "Invalid")}
                      </em>
                    ) : null}
                  </label>
                ))}
            </div>
          </section>
        ))}
        {config.subjects ? (
          <section className="rounded border border-slate-200 bg-white p-4">
            <h2 className="mb-3 font-semibold">Subjects</h2>
            <SubjectPicker value={subjectIds} onChange={setSubjectIds} disabled={!canWrite} />
          </section>
        ) : null}
        {error ? <p className="text-sm text-red-700">{error}</p> : null}
        {canWrite ? (
          <button type="submit" className="rounded bg-indigo-700 px-4 py-2 text-sm text-white" disabled={form.formState.isSubmitting}>
            Save
          </button>
        ) : (
          <p className="text-sm text-slate-500">Your role can view this record. Saving is hidden.</p>
        )}
      </form>
      {config.key === "scholars" && id ? <ScholarExtras scholarId={id} canWrite={canWrite} canDelete={canDelete} /> : null}
    </div>
  );
}
