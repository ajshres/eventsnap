import { useParams } from "react-router";
import { PhoneLayout, Text } from "@eventsnap/design-system";
import { useTranslation } from "react-i18next";
import { usePublicEvent } from "../api/publicEvent";
import { StatusScreen, type StatusVariant } from "../organisms/StatusScreen";

const VARIANTS: readonly StatusVariant[] = ["closed", "expired", "disabled", "replaced"];

export function ClosedPage() {
  const { t } = useTranslation();
  const { slug = "" } = useParams();
  const event = usePublicEvent(slug);
  if (event.isError) {
    return (
      <PhoneLayout>
        <Text>{t("landing.loadError")}</Text>
      </PhoneLayout>
    );
  }
  const status = event.data?.status;
  const variant = VARIANTS.find((v) => v === status) ?? "closed";
  return <StatusScreen variant={variant} eventName={event.data?.name} />;
}
