import s from "./AllowanceCounter.module.css";

export type AllowanceItem = {
  id: string;
  /** Big line, already translated, such as "8 left". */
  primary: string;
  /** Small line, already translated, such as "of 20 photos". */
  secondary: string;
  used: number;
  total: number;
};

export type AllowanceCounterProps = {
  items: AllowanceItem[];
};

/** Remaining-allowance cards such as "8 left / of 20 photos". */
export function AllowanceCounter({ items }: AllowanceCounterProps) {
  return (
    <ul className={s.counter}>
      {items.map((item) => (
        <li key={item.id} aria-label={`${item.primary} ${item.secondary}`} className={s.item} data-state={item.used >= item.total ? "full" : undefined}>
          <span className={s.primary}>{item.primary}</span>{" "}
          <span className={s.secondary}>{item.secondary}</span>
        </li>
      ))}
    </ul>
  );
}
