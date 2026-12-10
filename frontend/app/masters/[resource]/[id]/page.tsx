"use client";

import { useParams } from "next/navigation";
import { MasterForm } from "@/components/MasterForm";
import { MASTERS } from "@/lib/masters";

export default function EditMasterPage() {
  const params = useParams<{ resource: string; id: string }>();
  const config = MASTERS[params.resource];
  if (!config) return <p>Unknown master.</p>;
  return <MasterForm config={config} id={params.id} />;
}
