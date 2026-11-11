export type Health = { env: string; checks: Record<string, string> };

export async function fetchHealth(): Promise<Health> {
  const r = await fetch("/api/healthz");
  return r.json();
}
