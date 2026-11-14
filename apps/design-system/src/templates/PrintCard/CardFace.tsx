import type { CSSProperties } from "react";
import { QrCode } from "../../atoms/QrCode/QrCode";
import type { PrintCardProps } from "./PrintCard";
import s from "./PrintCard.module.css";

type CardFaceProps = PrintCardProps & {
};

/** Internal card body shared by PrintCard and PrintCardSheet. Not exported from the package. */
export function CardFace({ qrValue, qrLabel, headline, eventLine, instruction, shortUrl, accentColor }: CardFaceProps) {
  return (
    <div
      className={s.root}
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
