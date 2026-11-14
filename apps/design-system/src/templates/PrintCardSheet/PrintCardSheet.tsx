import { CardFace } from "../PrintCard/CardFace";
import type { PrintCardProps } from "../PrintCard/PrintCard";
import s from "./PrintCardSheet.module.css";

export type PrintCardSheetProps = Omit<PrintCardProps, "paper"> & {
  /** Sheet paper: A4 (default) or US Letter. */
  paper?: "a4" | "letter";
};

/** Four table cards (P1) on one A4 or Letter sheet, 2 x 2, with cut guides on the centre lines. */
export function PrintCardSheet({ paper = "a4", ...props }: PrintCardSheetProps) {
  return (
    <div className={s.root} data-print-sheet data-paper={paper}>
      <div className={s.grid}>
        <CardFace {...props} />
        <CardFace {...props} />
        <CardFace {...props} />
        <CardFace {...props} />
      </div>
    </div>
  );
}
