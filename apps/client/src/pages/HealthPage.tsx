import { useEffect, useState } from "react";
import { Avatar, DesktopLayout, Heading, Text } from "@eventsnap/design-system";
import { fetchHealth, type Health } from "../api/health";
import { HealthChecks } from "../organisms/HealthChecks";

// Placeholder page: proves the React app, the design system, the Vite proxy and the Go API are wired together.
export function HealthPage() {
  const [health, setHealth] = useState<Health | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    fetchHealth().then(setHealth).catch((e) => setError(String(e)));
  }, []);

  return (
    <DesktopLayout headerEnd={<><span>Local dev</span><Avatar name="Dev" /></>}>
      <div style={{ display: "flex", flexDirection: "column", gap: 6 }}>
        <Heading level={1}>EventSnap client (local)</Heading>
        <Text tone="muted">This is a placeholder. Real screens come from the PRD and the mockups.</Text>
      </div>
      {error && <Text tone="danger">{error}</Text>}
      {health ? <HealthChecks health={health} /> : !error && <Text tone="muted">Checking...</Text>}
      <Text size="sm" tone="muted">
        Emails sent by the app appear in <a href="http://localhost:8025">Mailpit</a>.
      </Text>
    </DesktopLayout>
  );
}
