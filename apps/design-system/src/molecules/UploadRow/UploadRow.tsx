import { Button } from "../../atoms/Button/Button";
import { Inline } from "../../atoms/Inline/Inline";
import { ProgressBar } from "../../atoms/ProgressBar/ProgressBar";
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
  /** Translated Remove button text. Shown when status is failed and onRemove is given. */
  removeLabel?: string;
  onRemove?: () => void;
};

/** One file in the upload list: thumbnail, name, progress, status, Retry and Remove. */
export function UploadRow({
  name,
  status,
  statusLabel,
  progress,
  thumbnailSrc,
  errorMessage,
  retryLabel,
  onRetry,
  removeLabel,
  onRemove,
}: UploadRowProps) {
  return (
    <div className={s.row} data-status={status}>
      <div className={s.thumb}>{thumbnailSrc ? <img className={s.image} src={thumbnailSrc} alt="" /> : null}</div>
      <div className={s.body}>
        <span className={s.name}>{name}</span>
        {status === "uploading" ? <ProgressBar value={Math.round(progress * 100)} max={100} label={name} size="sm" /> : null}
        <span className={s.status}>{statusLabel}</span>
        {status === "failed" && errorMessage ? <span className={s.status}>{errorMessage}</span> : null}
      </div>
      {status === "failed" ? (
        <Inline gap="2" align="center">
          {onRetry ? (
            <Button variant="danger" size="md" onClick={onRetry}>
              {retryLabel}
            </Button>
          ) : null}
          {onRemove ? (
            <Button variant="secondary" size="md" onClick={onRemove}>
              {removeLabel}
            </Button>
          ) : null}
        </Inline>
      ) : null}
    </div>
  );
}
