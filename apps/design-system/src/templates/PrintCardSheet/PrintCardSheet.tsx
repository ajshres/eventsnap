import { CardFace } from "../PrintCard/CardFace";
import type { PrintCardProps } from "../PrintCard/PrintCard";
import s from "./PrintCardSheet.module.css";

export type PrintCardSheetProps = PrintCardProps;

/** Four table cards (P1) on one A4 sheet, 2 x 2, with cut guides on the centre lines. */
export function PrintCardSheet(props: PrintCardSheetProps) {
  return (
    <div className={s.root} data-print-sheet>
      <div className={s.grid}>
        <CardFace {...props} />
        <CardFace {...props} />
        <CardFace {...props} />
        <CardFace {...props} />
      </div>
    </div>
  );
}
