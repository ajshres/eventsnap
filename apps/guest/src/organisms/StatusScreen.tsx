import { useTranslation } from "react-i18next";
import { Eyebrow, Heading, PhoneLayout, Stack, Text } from "@eventsnap/design-system";

export type StatusVariant = "closed" | "expired" | "not_open" | "disabled" | "replaced" | "full" | "offline";

/** Composition only: a guest-facing status message inside the phone layout. */
export function StatusScreen({
  variant,
  eventName,
  date,
}: {
  variant: StatusVariant;
  eventName?: string;
  /** Opening date, already formatted for the active locale (not_open only). */
  date?: string;
}) {
  const { t } = useTranslation();
  return (
    <PhoneLayout>
      <Stack gap="4">
        {eventName ? <Eyebrow>{eventName}</Eyebrow> : null}
        <Heading level={1} size="h1">
          {t(`status.${variant}.title`)}
        </Heading>
        <Text tone="body">{t(`status.${variant}.body`, { date })}</Text>
      </Stack>
    </PhoneLayout>
  );
}
