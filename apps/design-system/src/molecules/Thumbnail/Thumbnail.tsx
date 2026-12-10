import s from "./Thumbnail.module.css";

export type ThumbnailProps = {
  src: string;
  alt: string;
  kind: "photo" | "video";
  /** Shown on the video badge, e.g. "0:42". */
  durationLabel?: string;
  selected: boolean;
  onSelectedChange: (selected: boolean) => void;
  /** Accessible name of the select checkbox. */
  selectLabel: string;
  /** Dims the image and shows the hidden badge. */
  hidden?: boolean;
  /** Text of the hidden badge, e.g. "Hidden". */
  hiddenLabel?: string;
};

/** A square media tile with a select checkbox (44px target, ring and check mark when selected), a video badge and a dimmed hidden state. */
export function Thumbnail({
  src,
  alt,
  kind,
  durationLabel,
  selected,
  onSelectedChange,
  selectLabel,
  hidden,
  hiddenLabel,
}: ThumbnailProps) {
  return (
    <div className={s.tile} data-selected={selected || undefined} data-hidden={hidden || undefined}>
      {kind === "video" ? (
        <span className={s.placeholder} aria-hidden="true">
          <svg className={s.placeholderMark} viewBox="0 0 24 24">
            <path d="M6 4l14 8-14 8z" fill="currentColor" />
          </svg>
        </span>
      ) : (
        <img className={s.image} src={src} alt={alt} loading="lazy" decoding="async" />
      )}
      {kind === "video" ? (
        <span className={s.badge}>
          <svg className={s.play} width="12" height="12" viewBox="0 0 24 24" aria-hidden="true">
            <path d="M6 4l14 8-14 8z" fill="currentColor" />
          </svg>
          {durationLabel ? <span>{durationLabel}</span> : null}
        </span>
      ) : null}
      {hidden ? <span className={`${s.badge} ${s.hiddenBadge}`}>{hiddenLabel}</span> : null}
      <span className={s.check} aria-hidden="true" onClick={(_) => onSelectedChange(!selected)}>
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="3" strokeLinecap="round" strokeLinejoin="round">
          <path d="M5 12l5 5 9-10" />
        </svg>
      </span>
      <input
        className={s.checkbox}
        type="checkbox"
        aria-label={selectLabel}
        checked={selected}
        onChange={(e) => onSelectedChange(e.target.checked)}
      />
    </div>
  );
}
