import { useTranslation } from "react-i18next";
import { useNavigate, useParams } from "react-router";
import { Button, Heading, NoticePanel, PhoneLayout, Stack, Text } from "@eventsnap/design-system";
import { usePublicEvent } from "../api/publicEvent";
import { useGuestSession } from "../api/session";
import { useUploadQueue } from "../api/queueAdapter";

export function ThanksPage() {
  const { t } = useTranslation();
  const { slug = "" } = useParams();
  const navigate = useNavigate();
  const event = usePublicEvent(slug);
  const session = useGuestSession(slug);
  const { queue, items } = useUploadQueue(slug);

  const allowance = queue.allowance ?? session.data?.allowance;
  if (!allowance || !event.data) {
    return (
      <PhoneLayout>
        <Text tone="muted">{t("landing.loading")}</Text>
      </PhoneLayout>
    );
  }

  const sent = items.filter((i) => i.status === "done").length;
  const limits = event.data.limits;

  if (allowance.photosLeft <= 0 && allowance.videosLeft <= 0) {
    return (
      <PhoneLayout>
        <Stack gap="4">
          <Heading level={1} size="h1">
            {t("limit.title", { count: limits?.photosPerGuest })}
          </Heading>
          <Text tone="body">{t("limit.body")}</Text>
        </Stack>
      </PhoneLayout>
    );
  }

  return (
    <PhoneLayout>
      <Stack gap="4">
        <Heading level={1} size="h1">
          {t("thanks.title")}
        </Heading>
        <Text tone="body">{t("thanks.sent", { count: sent })}</Text>
        <Text tone="body">{t("thanks.remaining", { photos: allowance.photosLeft, videos: allowance.videosLeft })}</Text>
        <NoticePanel tone="info" title={t("thanks.screenTitle")}>
          {t("thanks.screen")}
        </NoticePanel>
        <Button size="touch" block onClick={() => navigate(`/e/${slug}/upload`)}>
          {t("thanks.uploadMore")}
        </Button>
      </Stack>
    </PhoneLayout>
  );
}
