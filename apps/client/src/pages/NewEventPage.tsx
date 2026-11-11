import { useTranslation } from "react-i18next";
import { Heading } from "@eventsnap/design-system";

// Placeholder until T-062 builds the create-event page.
export function NewEventPage() {
  const { t } = useTranslation();
  return <Heading level={1}>{t("newEvent.title")}</Heading>;
}
