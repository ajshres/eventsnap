import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Navigate, useNavigate, useParams } from "react-router";
import { ApiError } from "@eventsnap/api-client";
import {
  AllowanceCounter,
  Button,
  FilePicker,
  Heading,
  NoticePanel,
  PhoneLayout,
  Stack,
  Text,
  UploadRow,
} from "@eventsnap/design-system";
import { usePublicEvent } from "../api/publicEvent";
import { useGuestSession } from "../api/session";
import { useUploadQueue } from "../api/queueAdapter";
import { StatusScreen } from "../organisms/StatusScreen";
import { isLimitFailure, type Kind } from "../api/uploadQueue";

const MIB = 1024 * 1024;

export function UploadPage() {
  const { t, i18n } = useTranslation();
  const { slug = "" } = useParams();
  const navigate = useNavigate();
  const event = usePublicEvent(slug);
  const session = useGuestSession(slug);
  const { queue, items } = useUploadQueue(slug);
  const [refusals, setRefusals] = useState<string[]>([]);

  const [online, setOnline] = useState(() => navigator.onLine);
  useEffect(() => {
    const on = () => setOnline(true);
    const off = () => setOnline(false);
    window.addEventListener("online", on);
    window.addEventListener("offline", off);
    return () => {
      window.removeEventListener("online", on);
      window.removeEventListener("offline", off);
    };
  }, []);

  const doneCount = items.filter((i) => i.status === "done").length;

  if (session.isError && session.error instanceof ApiError && session.error.status === 403) {
    return <Navigate to={`/e/${slug}`} replace />;
  }
  const refusedCode = (code: string) => items.some((i) => i.status === "failed" && i.error?.code === code);
  if (["window_closed", "event_expired", "event_disabled"].some(refusedCode)) {
    return <Navigate to={`/e/${slug}/closed`} replace />;
  }
  if (refusedCode("event_full")) {
    return <StatusScreen variant="full" eventName={event.data?.name} />;
  }
  if (session.isPending || event.isPending) {
    return (
      <PhoneLayout align="top">
        <Text tone="muted">{t("landing.loading")}</Text>
      </PhoneLayout>
    );
  }
  if (session.isError || event.isError) {
    return (
      <PhoneLayout align="top">
        <Text>{t("landing.loadError")}</Text>
      </PhoneLayout>
    );
  }

  const { limits } = event.data;
  if (!limits) {
    // replaced slugs carry no limits and never reach the upload flow
    return <StatusScreen variant="replaced" eventName={event.data.name} />;
  }
  const pending = (kind: Kind) => items.filter((i) => i.kind === kind && (i.status === "queued" || i.status === "uploading")).length;
  const base = queue.allowance ?? session.data.allowance;
  const left = {
    photo: Math.max(0, base.photosLeft - pending("photo")),
    video: Math.max(0, base.videosLeft - pending("video")),
  };
  const idle = !items.some((i) => i.status === "queued" || i.status === "uploading");

  const onFiles = (files: File[]) => {
    const remaining = { ...left };
    const accepted: File[] = [];
    const refused: string[] = [];
    for (const file of files) {
      const kind: Kind | null = file.type.startsWith("image/") ? "photo" : file.type.startsWith("video/") ? "video" : null;
      if (!kind) {
        refused.push(t("upload.refusedType", { name: file.name }));
        continue;
      }
      const limit = kind === "photo" ? limits.photoMaxMb : limits.videoMaxMb;
      if (file.size > limit * MIB) {
        refused.push(t("upload.refusedSize", { name: file.name, limit }));
        continue;
      }
      if (remaining[kind] <= 0) {
        refused.push(t("upload.refusedCount", { name: file.name }));
        continue;
      }
      remaining[kind] -= 1;
      accepted.push(file);
    }
    setRefusals(refused);
    if (accepted.length > 0) void queue.add(accepted);
  };

  const errorText = (code: string) => {
    return i18n.exists(`upload.error.${code}`) ? t(`upload.error.${code}`) : t("upload.error.generic");
  };

  return (
    <PhoneLayout align="top">
      <Stack gap="5">
        <Heading level={1} size="h1">
          {t("upload.title")}
        </Heading>
        {online ? null : (
          <NoticePanel tone="warning" title={t("status.offline.title")}>
            {t("status.offline.body")}
          </NoticePanel>
        )}
        <AllowanceCounter
          items={[
            {
              id: "photos",
              primary: t("upload.left", { count: left.photo }),
              secondary: t("upload.ofPhotos", { total: limits.photosPerGuest }),
              used: limits.photosPerGuest - left.photo,
              total: limits.photosPerGuest,
            },
            {
              id: "videos",
              primary: t("upload.left", { count: left.video }),
              secondary: t("upload.ofVideos", { total: limits.videosPerGuest }),
              used: limits.videosPerGuest - left.video,
              total: limits.videosPerGuest,
            },
          ]}
        />
        <FilePicker
          label={t("upload.pick")}
          hint={t("upload.hint", { photoMb: limits.photoMaxMb, videoMb: limits.videoMaxMb })}
          accept="image/*,video/*"
          onFiles={onFiles}
        />
        {refusals.length > 0 ? (
          <NoticePanel tone="warning" title={t("upload.refusedTitle")}>
            <Stack as="ul" gap="1">
              {refusals.map((r, n) => (
                <li key={n}>{r}</li>
              ))}
            </Stack>
          </NoticePanel>
        ) : null}
        <Stack gap="3">
          {items.map((item) => {
            const failed = item.status === "failed";
            const code = item.error?.code ?? "upload_failed";
            const limitFailure = failed && isLimitFailure(code);
            return (
              <UploadRow
                key={item.id}
                name={item.name}
                status={item.status}
                statusLabel={t(`upload.status.${item.status}`)}
                progress={item.progress}
                errorMessage={failed ? errorText(code) : undefined}
                retryLabel={t("upload.retry")}
                onRetry={failed && !limitFailure ? () => queue.retry(item.id) : undefined}
                removeLabel={t("upload.remove")}
                onRemove={limitFailure ? () => queue.remove(item.id) : undefined}
              />
            );
          })}
        </Stack>
        {doneCount > 0 && idle ? (
          <Button size="touch" block onClick={() => navigate(`/e/${slug}/thanks`)}>
            {t("upload.finish")}
          </Button>
        ) : null}
      </Stack>
    </PhoneLayout>
  );
}
