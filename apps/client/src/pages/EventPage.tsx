import { useTranslation } from "react-i18next";
import { Heading } from "@eventsnap/design-system";

// Placeholder until T-063 builds the event page.
export function EventPage() {
  const { t } = useTranslation();
  return <Heading level={1}>{t("event.title")}</Heading>;
}
