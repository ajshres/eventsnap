import { CardFace } from "./CardFace";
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
export function PrintCard(props: PrintCardProps) {
  return (
    <div className={s.sheet} data-print-sheet>
      <CardFace {...props} />
    </div>
  );
}
