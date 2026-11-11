import { useRef, useState, type FormEvent } from "react";
import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router";
import { ApiError, type Schemas } from "@eventsnap/api-client";
import { Button, ColorSwatchPicker, FormField, Heading, Select, Stack, Switch, Text, Textarea, ButtonLink } from "@eventsnap/design-system";
import { useCreateEvent } from "../api/events";
import { useMe } from "../api/me";
import s from "./NewEventPage.module.css";

const EVENT_TYPES: Schemas["EventType"][] = ["wedding", "birthday", "graduation", "baby_shower", "corporate", "celebration", "other"];
const ACCENTS = [
  { value: "#0E6B5E", key: "accentTeal" },
  { value: "#9A3412", key: "accentRust" },
  { value: "#3F4F9E", key: "accentIndigo" },
] as const;
const WELCOME_MAX = 280;

type Errors = { name?: string; date?: string; pin?: string };

export function NewEventPage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const me = useMe();
  const create = useCreateEvent();
  const [name, setName] = useState("");
  const [type, setType] = useState<Schemas["EventType"]>("wedding");
  const [date, setDate] = useState("");
  const [welcome, setWelcome] = useState("");
  const [accent, setAccent] = useState<string>(ACCENTS[0].value);
  const [pin, setPin] = useState("");
  const [gallery, setGallery] = useState(false);
  const [errors, setErrors] = useState<Errors>({});
  const [failed, setFailed] = useState(false);
  const nameRef = useRef<HTMLInputElement>(null);
  const dateRef = useRef<HTMLInputElement>(null);
  const pinRef = useRef<HTMLInputElement>(null);

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    const next: Errors = {};
    if (!name.trim()) next.name = t("newEvent.error.nameRequired");
    if (!date) next.date = t("newEvent.error.dateRequired");
    if (pin && !/^[0-9]{4,6}$/.test(pin)) next.pin = t("newEvent.error.pinInvalid");
    setErrors(next);
    setFailed(false);
    if (Object.keys(next).length > 0) {
      (next.name ? nameRef : next.date ? dateRef : pinRef).current?.focus();
      return;
    }
    const body: Schemas["EventInput"] = { name: name.trim(), type, eventDate: date, accentColor: accent, guestGalleryVisible: gallery };
    if (welcome) body.welcomeMessage = welcome;
    if (pin) body.pin = pin;
    create.mutate(body, {
      onSuccess: (event) => void navigate(`/events/${event.id}`),
      onError: (err) => {
        if (err instanceof ApiError && err.code === "event_limit_reached") void navigate("/limit-reached");
        else setFailed(true);
      },
    });
  }

  return (
    <div className={s.page}>
      <form className={s.form} onSubmit={onSubmit} noValidate>
        <Stack gap="6">
          <Heading level={1}>{t("newEvent.title")}</Heading>
          <FormField ref={nameRef} label={t("newEvent.name")} value={name} onChange={(e) => setName(e.target.value)} error={errors.name} />
          <Select
            label={t("newEvent.type")}
            value={type}
            onChange={(v) => setType(v as Schemas["EventType"])}
            options={EVENT_TYPES.map((v) => ({ value: v, label: t(`eventType.${v}`) }))}
          />
          <FormField ref={dateRef} label={t("newEvent.date")} type="date" value={date} onChange={(e) => setDate(e.target.value)} error={errors.date} />
          <FormField
            ref={pinRef}
            label={t("newEvent.pin")}
            type="password"
            inputMode="numeric"
            autoComplete="off"
            value={pin}
            onChange={(e) => setPin(e.target.value)}
            error={errors.pin}
          />
          <Textarea
            label={t("newEvent.welcome")}
            value={welcome}
            maxLength={WELCOME_MAX}
            onChange={(e) => setWelcome(e.target.value)}
          />
          <ColorSwatchPicker
            label={t("newEvent.accent")}
            value={accent}
            onChange={setAccent}
            options={ACCENTS.map((a) => ({ value: a.value, label: t(`newEvent.${a.key}`) }))}
          />
          <Switch label={t("newEvent.gallery")} description={t("newEvent.galleryHint")} checked={gallery} onChange={setGallery} />
          <Text tone="muted" size="sm">
            {t("newEvent.windowNote", { days: me.data?.entitlements.windowDays ?? 0 })}
          </Text>
          {failed && <Text tone="danger">{t("newEvent.failed")}</Text>}
          <div className={s.actions}>
            <Button type="submit" loading={create.isPending}>
              {t("newEvent.submit")}
            </Button>
            <ButtonLink to="/" variant="secondary">{t("newEvent.cancel")}</ButtonLink>
          </div>
        </Stack>
      </form>
    </div>
  );
}
