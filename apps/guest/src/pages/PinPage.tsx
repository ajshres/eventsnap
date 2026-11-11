import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Navigate, useLocation, useNavigate, useParams } from "react-router";
import { ApiError } from "@eventsnap/api-client";
import { Button, Eyebrow, FormField, Heading, PhoneLayout, Stack, Text } from "@eventsnap/design-system";
import { usePublicEvent, useStartSession } from "../api/publicEvent";

export function PinPage() {
  const { t } = useTranslation();
  const { slug = "" } = useParams();
  const navigate = useNavigate();
  const location = useLocation();
  const event = usePublicEvent(slug);
  const session = useStartSession(slug);
  const [pin, setPin] = useState("");
  const [errorKey, setErrorKey] = useState<string | null>(null);
  const [locked, setLocked] = useState(false);
  const [triesLeft, setTriesLeft] = useState<number | null>(null);

  if (event.data && !event.data.pinRequired) {
    return <Navigate to={`/e/${slug}`} replace />;
  }

  const state = location.state as { displayName?: string } | null;
  const displayName = state?.displayName?.trim();

  const submit = () => {
    setErrorKey(null);
    setTriesLeft(null);
    session.mutate(displayName ? { pin, displayName } : { pin }, {
      onSuccess: () => navigate(`/e/${slug}/upload`),
      onError: (error) => {
        const code = error instanceof ApiError ? error.code : null;
        if (code === "pin_invalid") {
          const attempts = error instanceof ApiError ? error.attemptsLeft : undefined;
          if (attempts === undefined) {
            setErrorKey("pin.wrong");
          } else {
            setErrorKey("pin.triesLeft");
            setTriesLeft(attempts);
          }
          setPin("");
        } else if (code === "pin_locked") {
          setErrorKey("pin.locked");
          setLocked(true);
        } else {
          setErrorKey("pin.failed");
        }
      },
    });
  };

  const valid = /^\d{4,6}$/.test(pin);

  return (
    <PhoneLayout>
      <Stack gap="5">
        <Stack gap="2">
          {event.data ? <Eyebrow>{event.data.name}</Eyebrow> : null}
          <Heading level={1} size="h1">
            {t("pin.title")}
          </Heading>
          <Text tone="muted">{t("pin.help")}</Text>
        </Stack>
        <FormField
          label={t("pin.label")}
          type="password"
          inputMode="numeric"
          autoComplete="off"
          maxLength={6}
          size="touch"
          value={pin}
          disabled={locked}
          onChange={(e) => setPin(e.target.value.replace(/\D/g, ""))}
          error={errorKey === "pin.triesLeft" && triesLeft !== null ? t(errorKey, { count: triesLeft }) : errorKey ? t(errorKey) : undefined}
        />
        <Button size="touch" block loading={session.isPending} disabled={!valid || locked} onClick={submit}>
          {t("pin.continue")}
        </Button>
        <Text size="xs" tone="muted">
          {t("pin.lockNote")}
        </Text>
      </Stack>
    </PhoneLayout>
  );
}
