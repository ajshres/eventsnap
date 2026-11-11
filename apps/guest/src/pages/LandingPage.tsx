import { useState } from "react";
import { useTranslation } from "react-i18next";
import { useNavigate, useParams } from "react-router";
import { ApiError } from "@eventsnap/api-client";
import { Button, EventHero, FormField, NoticePanel, PhoneLayout, Stack, Text } from "@eventsnap/design-system";
import { usePublicEvent, useStartSession } from "../api/publicEvent";

const NOTICE_STATUSES = ["not_open", "closed", "expired", "replaced", "disabled"] as const;

export function LandingPage() {
  const { t, i18n } = useTranslation();
  const { slug = "" } = useParams();
  const navigate = useNavigate();
  const event = usePublicEvent(slug);
  const session = useStartSession(slug);
  const [name, setName] = useState("");

  if (event.isPending) {
    return (
      <PhoneLayout>
        <Text tone="muted">{t("landing.loading")}</Text>
      </PhoneLayout>
    );
  }
  if (event.isError) {
    const missing = event.error instanceof ApiError && event.error.status === 404;
    return (
      <PhoneLayout>
        <Text>{t(missing ? "landing.notFound" : "landing.loadError")}</Text>
      </PhoneLayout>
    );
  }

  const data = event.data;
  const notice = NOTICE_STATUSES.find((s) => s === data.status);
  if (notice) {
    return (
      <PhoneLayout>
        <NoticePanel tone={notice === "not_open" ? "info" : "closed"} title={t(`landing.notice.${notice}.title`)}>
          {t(`landing.notice.${notice}.body`)}
        </NoticePanel>
      </PhoneLayout>
    );
  }

  const displayName = name.trim();
  const date = new Intl.DateTimeFormat(i18n.language, { dateStyle: "long", timeZone: "UTC" }).format(
    new Date(`${data.eventDate}T00:00:00Z`),
  );

  const start = () => {
    if (data.pinRequired) {
      navigate(`/e/${slug}/pin`, { state: { displayName } });
      return;
    }
    session.mutate(displayName ? { displayName } : {}, {
      onSuccess: () => navigate(`/e/${slug}/upload`),
    });
  };

  return (
    <PhoneLayout>
      <Stack gap="5">
        <EventHero
          name={data.name}
          dateLabel={date}
          welcome={data.welcomeMessage || undefined}
          coverUrl={data.coverUrl}
          coverAlt={t("landing.coverAlt", { name: data.name })}
          accentColor={data.accentColor}
        />
        <FormField
          label={t("landing.nameLabel")}
          value={name}
          onChange={(e) => setName(e.target.value)}
          error={session.isError ? t("landing.startError") : undefined}
        />
        <Button size="touch" block loading={session.isPending} onClick={start}>
          {t("landing.start")}
        </Button>
      </Stack>
    </PhoneLayout>
  );
}
