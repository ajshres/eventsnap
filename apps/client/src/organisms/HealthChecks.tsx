import { useTranslation } from "react-i18next";
import { Badge, Card, Heading, Inline, Text } from "@eventsnap/design-system";
import type { Health } from "../api/health";

/** Client-only organism: one row per dependency the API checks. */
export function HealthChecks({ health }: { health: Health }) {
  const { t } = useTranslation();
  return (
    <Card>
      <Heading level={2} size="h3">
        {t("health.checksHeading", { env: health.env })}
      </Heading>
      {Object.entries(health.checks).map(([name, status]) => (
        <Inline key={name} gap="3" justify="between" align="center">
          <Text weight="semibold">{name}</Text>
          <Badge tone={status === "ok" ? "success" : "danger"} title={status}>
            {status === "ok" ? t("health.status.ok") : t("health.status.down")}
          </Badge>
        </Inline>
      ))}
    </Card>
  );
}
