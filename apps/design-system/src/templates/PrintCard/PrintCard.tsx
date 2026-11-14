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
  /** Card paper: A6 (default), 4 x 6 in, 5 x 7 in or A5. The QR and text scale with it. */
  paper?: "a6" | "4x6" | "5x7" | "a5";
};

/** Table card (P1): one card on A6, 4 x 6 in, 5 x 7 in or A5, with a QR of at least 50 mm. */
export function PrintCard({ paper = "a6", ...props }: PrintCardProps) {
  return (
    <div className={s.sheet} data-print-sheet data-paper={paper}>
      <CardFace {...props} />
    </div>
  );
}
