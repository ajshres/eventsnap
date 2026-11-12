import { useEffect, useState } from "react";
import { Trans, useTranslation } from "react-i18next";
import { Avatar, DesktopLayout, Heading, Stack, Text } from "@eventsnap/design-system";
import { fetchHealth, type Health } from "../api/health";
import { HealthChecks } from "../organisms/HealthChecks";

// Placeholder page: proves the React app, the design system, the Vite proxy and the Go API are wired together.
export function HealthPage() {
  const { t } = useTranslation();
  const [health, setHealth] = useState<Health | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    fetchHealth().then(setHealth).catch((e) => setError(String(e)));
  }, []);

  return (
    <DesktopLayout headerEnd={<><span>{t("health.localBadge")}</span><Avatar name={t("health.avatarName")} /></>}>
      <Stack gap="2">
        <Heading level={1}>{t("health.title")}</Heading>
        <Text tone="muted">{t("health.subtitle")}</Text>
      </Stack>
      {error && <Text tone="danger">{error}</Text>}
      {health ? <HealthChecks health={health} /> : !error && <Text tone="muted">{t("health.checking")}</Text>}
      <Text size="sm" tone="muted">
        <Trans i18nKey="health.mailpit" components={{ link: <a href="http://localhost:8025" /> }} />
      </Text>
    </DesktopLayout>
  );
}
