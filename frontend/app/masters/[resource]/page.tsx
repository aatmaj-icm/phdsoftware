"use client";

import { useParams } from "next/navigation";
import { MasterList } from "@/components/MasterList";
import { MASTERS } from "@/lib/masters";

export default function MasterListPage() {
  const params = useParams<{ resource: string }>();
  const config = MASTERS[params.resource];
  if (!config) return <p>Unknown master.</p>;
  return <MasterList config={config} />;
}
