import { useTranslation } from "react-i18next";
import { Heading, PhoneLayout, Text } from "@eventsnap/design-system";

export function NotFoundPage() {
  const { t } = useTranslation();
  return (
    <PhoneLayout>
      <Heading level={1} size="h1">
        {t("notFound.title")}
      </Heading>
      <Text tone="muted">{t("notFound.body")}</Text>
    </PhoneLayout>
  );
}
