import { useTranslation } from "react-i18next";
import { EmptySlotCard, EventCard, Heading, Stack, Text, UsageMeter } from "@eventsnap/design-system";
import { useEvents } from "../api/events";
import { useMe } from "../api/me";
import { formatBytes } from "../lib/formatBytes";
import s from "./DashboardPage.module.css";

export function DashboardPage() {
  const { t, i18n } = useTranslation();
  const me = useMe();
  const events = useEvents();
  const lang = i18n.language;
  const dateFmt = new Intl.DateTimeFormat(lang, { dateStyle: "long", timeZone: "UTC" });
  const maxEvents = me.data?.entitlements.maxEvents ?? 0;
  const eventsUsed = me.data?.eventsUsed ?? 0;
  const freeSlots = !me.data ? 0 : maxEvents > 0 ? Math.max(0, maxEvents - eventsUsed) : 1;

  return (
    <div className={s.page}>
      <Stack gap="6">
        <Stack gap="2">
          <Heading level={1}>{t("dashboard.title")}</Heading>
          {me.data && maxEvents > 0 && (
            <div className={s.meter}>
              <UsageMeter used={eventsUsed} limit={maxEvents} label={t("dashboard.eventsUsed", { count: eventsUsed, limit: maxEvents })} />
            </div>
          )}
        </Stack>
        {events.isError && <Text tone="danger">{t("dashboard.loadError")}</Text>}
        {events.isPending && <Text tone="muted">{t("dashboard.loading")}</Text>}
        {events.data && (
          <div className={s.grid}>
            {events.data.map((e) => (
              <EventCard
                key={e.id}
                name={e.name}
                dateLabel={dateFmt.format(new Date(e.eventDate))}
                status={e.status}
                statusLabel={t(`event.status.${e.status}`)}
                accentColor={e.accentColor}
                stats={[
                  { label: t("dashboard.stat.uploads"), value: e.uploadCount },
                  { label: t("dashboard.stat.storage"), value: formatBytes(e.storageBytes, lang) },
                ]}
                href={`/events/${e.id}`}
              />
            ))}
            {Array.from({ length: freeSlots }, (_, i) => (
              <EmptySlotCard
                key={`slot-${i}`}
                title={t("dashboard.emptySlot.title")}
                description={t("dashboard.emptySlot.description")}
                actionLabel={t("dashboard.emptySlot.action")}
                href="/events/new"
              />
            ))}
          </div>
        )}
      </Stack>
    </div>
  );
}
