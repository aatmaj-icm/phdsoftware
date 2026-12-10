"use client";

import Link from "next/link";
import { MASTER_ORDER, MASTERS } from "@/lib/masters";

export default function DashboardPage() {
  return (
    <div>
      <h1 className="text-2xl font-semibold">Dashboard</h1>
      <p className="mt-1 text-sm text-slate-600">Open a master to search, export, or edit records.</p>
      <div className="mt-6 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        {MASTER_ORDER.map((key) => {
          const master = MASTERS[key];
          return (
            <Link
              key={key}
              href={`/masters/${key}`}
              className="rounded-lg border border-slate-200 bg-white p-4 shadow-sm hover:border-indigo-400"
            >
              <div className="text-lg font-semibold">{master.plural}</div>
              <div className="mt-1 text-sm text-slate-500">Manage {master.title.toLowerCase()} records</div>
            </Link>
          );
        })}
      </div>
    </div>
  );
}
