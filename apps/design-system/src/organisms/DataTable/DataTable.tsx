import type { ReactNode } from "react";
import s from "./DataTable.module.css";

export type DataTableColumn = {
  key: string;
  header: ReactNode;
  /** Numbers read best end-aligned. Defaults to "start". */
  align?: "start" | "end";
};

export type DataTableRow = {
  id: string;
  cells: Record<string, ReactNode>;
};

export type DataTableProps = {
  /** Names the table for assistive technology and is shown above it. */
  caption: string;
  columns: DataTableColumn[];
  rows: DataTableRow[];
  /** Shown instead of rows when there are none. */
  emptyText: string;
};

/** A plain data table that scrolls sideways inside its own box on narrow screens. */
export function DataTable({ caption, columns, rows, emptyText }: DataTableProps) {
  const alignOf = (a?: "start" | "end") => (a === "end" ? "end" : undefined);
  return (
    <div className={s.wrap}>
      <table className={s.table}>
        <caption className={s.caption}>{caption}</caption>
        <thead>
          <tr>
            {columns.map((c) => (
              <th key={c.key} scope="col" className={s.th} data-align={alignOf(c.align)}>
                {c.header}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((r) => (
            <tr key={r.id} className={s.row}>
              {columns.map((c) => (
                <td key={c.key} className={s.td} data-align={alignOf(c.align)}>
                  {r.cells[c.key]}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
      {rows.length === 0 ? <p className={s.empty}>{emptyText}</p> : null}
    </div>
  );
}
