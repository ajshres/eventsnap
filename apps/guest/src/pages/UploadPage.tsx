import { useTranslation } from "react-i18next";
import { Heading, PhoneLayout } from "@eventsnap/design-system";

// Placeholder: the real screen arrives in a later task.
export function UploadPage() {
  const { t } = useTranslation();
  return (
    <PhoneLayout>
      <Heading level={1} size="h1">
        {t("upload.title")}
      </Heading>
    </PhoneLayout>
  );
}
