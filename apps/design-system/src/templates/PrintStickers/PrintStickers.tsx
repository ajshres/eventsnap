import type { CSSProperties } from "react";
import { QrCode } from "../../atoms/QrCode/QrCode";
import s from "./PrintStickers.module.css";

export type PrintStickersProps = {
  /** The text each QR code encodes, usually the guest link. */
  qrValue: string;
  /** Accessible name of every QR code. */
  qrLabel: string;
  headline: string;
  shortUrl: string;
  /** Colours the sticker borders only. The QR stays black on white (QR-2). */
  accentColor?: string;
  /** Sheet paper: A4 (default) or US Letter. */
  paper?: "a4" | "letter";
};

const COLUMNS = 4;
const ROWS = 5;

/** Sticker sheet (P3): one A4 sheet of 4 x 5 stickers, each 50 x 50 mm, centred on the page. */
export function PrintStickers({ qrValue, qrLabel, headline, shortUrl, accentColor, paper = "a4" }: PrintStickersProps) {
  return (
    <div
      className={s.root}
      data-print-sheet
      data-paper={paper}
      style={accentColor ? ({ "--es-print-sticker-accent": accentColor } as CSSProperties) : undefined}
    >
      {Array.from({ length: COLUMNS * ROWS }, (_, i) => (
        <div className={s.sticker} key={i}>
          <div className={s.qr}>
            <QrCode value={qrValue} label={qrLabel} />
          </div>
          <span className={s.headline}>{headline}</span>
          <span className={s.url}>{shortUrl}</span>
        </div>
      ))}
    </div>
  );
}
