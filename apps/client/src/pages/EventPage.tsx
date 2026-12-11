import { useState } from "react";
import { useTranslation } from "react-i18next";
import { useNavigate, useParams } from "react-router";
import { ApiError } from "@eventsnap/api-client";
import {
  Button,
  ButtonLink,
  ConfirmDialog,
  CopyField,
  Heading,
  PageActionBar,
  QrCode,
  Stack,
  Stat,
  Text,
  TextLink,
  UsageMeter,
} from "@eventsnap/design-system";
import { EventGallery } from "../organisms/EventGallery";
import { useCloseEvent, useDeleteEvent, useEvent, useRegenerateLink, useReopenEvent } from "../api/events";
import { useMe } from "../api/me";
import { formatBytes } from "../lib/formatBytes";
import s from "./EventPage.module.css";

export function EventPage() {
  const { t, i18n } = useTranslation();
  const { id = "" } = useParams();
  const navigate = useNavigate();
  const event = useEvent(id);
  const me = useMe();
  const close = useCloseEvent(id);
  const reopen = useReopenEvent(id);
  const regenerate = useRegenerateLink(id);
  const del = useDeleteEvent(id);
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [dialog, setDialog] = useState<"regenerate" | "delete" | null>(null);

  const back = <TextLink href="/">{t("event.back")}</TextLink>;

  if (event.isPending) {
    return (
      <div className={s.page}>
        <Text tone="muted">{t("event.loading")}</Text>
      </div>
    );
  }
  if (event.isError) {
    const notFound = event.error instanceof ApiError && event.error.status === 404;
    return (
      <div className={s.page}>
        <Stack gap="3">
          <Text tone="danger">{notFound ? t("event.notFound") : t("event.loadError")}</Text>
          {back}
        </Stack>
      </div>
    );
  }

  const e = event.data;
  const lang = i18n.language;
  const dateFmt = new Intl.DateTimeFormat(lang, { dateStyle: "medium" });
  const eventDateFmt = new Intl.DateTimeFormat(lang, { dateStyle: "medium", timeZone: "UTC" });
  const closed = e.status === "closed";
  const mutation = closed ? reopen : close;
  const failed = close.isError || reopen.isError || regenerate.isError || del.isError;
  const limitGb = me.data?.entitlements.eventCapGb ?? 0;
  const typeLabel = t(`eventType.${e.type}`);
  const eventDate = eventDateFmt.format(new Date(e.eventDate));
  const meta = closed
    ? t("event.closedNote", { type: typeLabel, date: eventDate })
    : t("event.meta", { type: typeLabel, date: eventDate, until: dateFmt.format(new Date(e.windowEnd)) });

  return (
    <div className={s.page}>
      <Stack gap="5">
        <div className={s.top}>
          {back}
          <PageActionBar
            title={<Heading level={1}>{e.name}</Heading>}
            actions={
              <>
                <Button
                  variant="secondary"
                  aria-expanded={settingsOpen}
                  aria-controls="event-settings"
                  onClick={() => setSettingsOpen((o) => !o)}
                >
                  {t("event.settings")}
                </Button>
                <Button variant="secondary" loading={mutation.isPending} onClick={() => mutation.mutate()}>
                  {closed ? t("event.reopen") : t("event.close")}
                </Button>
              </>
            }
          />
          <Text tone="muted" size="sm">
            {meta}
          </Text>
          {failed && <Text tone="danger">{t("event.actionFailed")}</Text>}
          {settingsOpen && (
            <div id="event-settings" className={s.actions}>
              <Button variant="outline" onClick={() => setDialog("regenerate")}>
                {t("event.regenerate")}
              </Button>
              <Button variant="danger" onClick={() => setDialog("delete")}>
                {t("event.delete")}
              </Button>
            </div>
          )}
          <div className={s.body}>
            <div className={s.linkCard}>
              <div className={s.qr}>
                <QrCode value={e.guestUrl} label={t("event.qrAlt", { name: e.name })} framed accentColor={e.accentColor} />
              </div>
              <div className={s.fill}>
                <CopyField
                  label={t("event.linkLabel")}
                  value={e.guestUrl}
                  copyLabel={t("event.copyLink")}
                  copiedLabel={t("event.copied")}
                />
              </div>
              <ButtonLink to={`/events/${e.id}/print`} variant="secondary">{t("event.print")}</ButtonLink>
              <Text size="sm" tone="muted">
                {t("event.regenerateHint")}
              </Text>
            </div>
            <div className={s.details}>
              <Stack gap="4">
                <div className={s.stats}>
                  <Stat value={e.photoCount} label={t("event.photos")} />
                  <Stat value={e.videoCount} label={t("event.videos")} />
                  <Stat value={e.guestCount} label={t("event.guests", { count: e.guestCount })} />
                </div>
                {limitGb > 0 && (
                  <UsageMeter
                    used={e.storageBytes}
                    limit={limitGb * 1024 ** 3}
                    label={t("event.storage", { used: formatBytes(e.storageBytes, lang), limit: limitGb })}
                  />
                )}
                <Text size="sm" tone="muted">
                  {t("event.expiryNote", { date: dateFmt.format(new Date(e.expiresAt)) })}
                </Text>
              </Stack>
            </div>
          </div>
        </div>
        <EventGallery eventId={e.id} />
      </Stack>
      <ConfirmDialog
        open={dialog === "regenerate"}
        title={t("event.regenerateTitle")}
        body={t("event.regenerateBody")}
        confirmLabel={t("event.regenerateConfirm")}
        cancelLabel={t("event.dialogCancel")}
        onCancel={() => setDialog(null)}
        onConfirm={() => {
          setDialog(null);
          regenerate.mutate();
        }}
      />
      <ConfirmDialog
        open={dialog === "delete"}
        tone="danger"
        title={t("event.deleteTitle")}
        body={t("event.deleteBody")}
        confirmLabel={t("event.deleteConfirm")}
        cancelLabel={t("event.dialogCancel")}
        confirmText={e.name}
        confirmTextLabel={t("event.deleteTypeLabel", { name: e.name })}
        onCancel={() => setDialog(null)}
        onConfirm={() => {
          setDialog(null);
          del.mutate(undefined, { onSuccess: () => void navigate("/") });
        }}
      />
    </div>
  );
}
