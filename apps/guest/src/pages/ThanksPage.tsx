import { useTranslation } from "react-i18next";
import { Heading, PhoneLayout } from "@eventsnap/design-system";

// Placeholder: T-069 builds the real screen.
export function ThanksPage() {
  const { t } = useTranslation();
  return (
    <PhoneLayout>
      <Heading level={1} size="h1">
        {t("thanks.title")}
      </Heading>
    </PhoneLayout>
  );
}
