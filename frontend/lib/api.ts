export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

export function apiBase(): string {
  return process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";
}

export async function api<T>(path: string, opts: RequestInit = {}): Promise<T> {
  const headers = new Headers(opts.headers);
  const token = typeof window !== "undefined" ? localStorage.getItem("token") : null;
  if (token) headers.set("Authorization", `Bearer ${token}`);
  if (opts.body && !(opts.body instanceof FormData) && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }
  const res = await fetch(`${apiBase()}${path}`, { ...opts, headers });
  const text = await res.text();
  let payload: { error?: string } | null = null;
  if (text) {
    try {
      payload = JSON.parse(text) as { error?: string };
    } catch {
      payload = null;
    }
  }
  if (!res.ok) {
    throw new ApiError(res.status, payload?.error || text || res.statusText);
  }
  return (payload ?? (undefined as unknown)) as T;
}

export type Page<T> = {
  data: T[];
  total: number;
  page: number;
  page_size: number;
};

export type User = {
  id: number;
  email: string;
  role: string;
  name: string;
};
