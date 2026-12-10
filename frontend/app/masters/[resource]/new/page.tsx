"use client";

import { useParams } from "next/navigation";
import { MasterForm } from "@/components/MasterForm";
import { MASTERS } from "@/lib/masters";

export default function NewMasterPage() {
  const params = useParams<{ resource: string }>();
  const config = MASTERS[params.resource];
  if (!config) return <p>Unknown master.</p>;
  return <MasterForm config={config} />;
}
