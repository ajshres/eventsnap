import { Badge, Card, Heading, Text } from "@eventsnap/design-system";
import type { Health } from "../api/health";

/** Client-only organism: one row per dependency the API checks. */
export function HealthChecks({ health }: { health: Health }) {
  return (
    <Card>
      <Heading level={2} size="h3">
        API health ({health.env})
      </Heading>
      {Object.entries(health.checks).map(([name, status]) => (
        <div key={name} style={{ display: "flex", justifyContent: "space-between", gap: 12, alignItems: "center" }}>
          <Text weight="semibold">{name}</Text>
          <Badge tone={status === "ok" ? "success" : "danger"} title={status}>
            {status === "ok" ? "ok" : "down"}
          </Badge>
        </div>
      ))}
    </Card>
  );
}
