import { Button } from "../../atoms/Button/Button";
import s from "./Pagination.module.css";

export type PaginationProps = {
  /** Current page, starting at 1. */
  page: number;
  /** Total number of pages. Nothing is shown when 1 or fewer. */
  pageCount: number;
  onPageChange: (page: number) => void;
  /** Texts resolved by the app, e.g. status "Page 2 of 5". */
  labels: { nav: string; previous: string; next: string; status: string };
};

/** Previous and Next buttons with a status text between them. */
export function Pagination({ page, pageCount, onPageChange, labels }: PaginationProps) {
  if (pageCount <= 1) return null;
  return (
    <nav className={s.pagination} aria-label={labels.nav}>
      <Button variant="secondary" disabled={page <= 1} onClick={() => onPageChange(page - 1)}>
        {labels.previous}
      </Button>
      <span className={s.status} aria-live="polite">
        {labels.status}
      </span>
      <Button variant="secondary" disabled={page >= pageCount} onClick={() => onPageChange(page + 1)}>
        {labels.next}
      </Button>
    </nav>
  );
}
