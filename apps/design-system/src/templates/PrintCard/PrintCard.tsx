import type { CSSProperties } from "react";
import { QrCode } from "../../atoms/QrCode/QrCode";
import s from "./PrintCard.module.css";

export type PrintCardProps = {
  /** The text the QR code encodes, usually the guest link. */
  qrValue: string;
  /** Accessible name of the QR code. */
  qrLabel: string;
  headline: string;
  /** Event name and date. */
  eventLine: string;
  instruction: string;
  /** The link guests can type if they cannot scan. */
  shortUrl: string;
  /** Colours the card frame only. The QR stays black on white (QR-2). */
  accentColor?: string;
};

/** Table card (P1): one A6 sheet, 105 x 148 mm, with a QR of at least 50 mm. */
export function PrintCard({ qrValue, qrLabel, headline, eventLine, instruction, shortUrl, accentColor }: PrintCardProps) {
  return (
    <div
      className={s.root}
      data-print-sheet
      style={accentColor ? ({ "--es-print-card-accent": accentColor } as CSSProperties) : undefined}
    >
      <div className={s.qr}>
        <QrCode value={qrValue} label={qrLabel} />
      </div>
      <span className={s.headline}>{headline}</span>
      <span className={s.eventLine}>{eventLine}</span>
      <span className={s.instruction}>{instruction}</span>
      <span className={s.url}>{shortUrl}</span>
    </div>
  );
}
