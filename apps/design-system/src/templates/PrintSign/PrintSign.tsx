import type { CSSProperties } from "react";
import { QrCode } from "../../atoms/QrCode/QrCode";
import type { PrintCardProps } from "../PrintCard/PrintCard";
import s from "./PrintSign.module.css";

export type PrintSignProps = Omit<PrintCardProps, "paper"> & {
  /** Sheet paper: A4 (default), US Letter, A3 or Tabloid (11 x 17 in). */
  paper?: "a4" | "letter" | "a3" | "tabloid";
};

/** Welcome sign (P2): one A4 sheet, 210 x 297 mm, with a QR of at least 100 mm. */
export function PrintSign({ qrValue, qrLabel, headline, eventLine, instruction, shortUrl, accentColor, paper = "a4" }: PrintSignProps) {
  return (
    <div
      className={s.root}
      data-print-sheet
      data-paper={paper}
      style={accentColor ? ({ "--es-print-sign-accent": accentColor } as CSSProperties) : undefined}
    >
      <div className={s.qr}>
        <QrCode value={qrValue} label={qrLabel} />
      </div>
      <span className={s.eventLine}>{eventLine}</span>
      <span className={s.headline}>{headline}</span>
      <span className={s.instruction}>{instruction}</span>
      <span className={s.url}>{shortUrl}</span>
    </div>
  );
}
