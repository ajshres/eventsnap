import { Button } from "../../atoms/Button/Button";
import { ProgressBar } from "../../atoms/ProgressBar/ProgressBar";
import { Text } from "../../atoms/Text/Text";
import s from "./UploadRow.module.css";

export type UploadStatus = "queued" | "uploading" | "done" | "failed";

export type UploadRowProps = {
  name: string;
  status: UploadStatus;
  /** Translated status text. */
  statusLabel: string;
  /** 0..1. Used while uploading. */
  progress: number;
  /** Small preview image. */
  thumbnailSrc?: string;
  /** Shown when status is failed. */
  errorMessage?: string;
  /** Translated Retry button text. */
  retryLabel: string;
  onRetry?: () => void;
};

/** One file in the upload list: thumbnail, name, progress, status and Retry. */
export function UploadRow({ name, status, statusLabel, progress, thumbnailSrc, errorMessage, retryLabel, onRetry }: UploadRowProps) {
  return (
    <div className={s.row} data-status={status}>
      <div className={s.thumb}>{thumbnailSrc ? <img className={s.image} src={thumbnailSrc} alt="" /> : null}</div>
      <div className={s.body}>
        <Text as="span" size="sm" weight="medium">
          {name}
        </Text>
        {status === "uploading" ? <ProgressBar value={Math.round(progress * 100)} max={100} label={name} /> : null}
        <Text as="span" size="xs" tone={status === "failed" ? "danger" : "muted"}>
          {statusLabel}
        </Text>
        {status === "failed" && errorMessage ? (
          <Text as="span" size="xs" tone="danger">
            {errorMessage}
          </Text>
        ) : null}
      </div>
      {status === "failed" ? (
        <Button variant="outline" size="md" onClick={onRetry}>
          {retryLabel}
        </Button>
      ) : null}
    </div>
  );
}
