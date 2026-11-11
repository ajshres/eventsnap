import { ProgressBar } from "../../atoms/ProgressBar/ProgressBar";
import { Text } from "../../atoms/Text/Text";
import s from "./AllowanceCounter.module.css";

export type AllowanceItem = {
  /** What is counted, already translated, such as "photos". */
  label: string;
  used: number;
  total: number;
};

export type AllowanceCounterProps = {
  items: AllowanceItem[];
  /** Builds the visible text and accessible name, already translated. */
  format: (used: number, total: number, label: string) => string;
};

/** Remaining-allowance counters such as "12 of 20 photos left", each with a bar. */
export function AllowanceCounter({ items, format }: AllowanceCounterProps) {
  return (
    <div className={s.counter}>
      {items.map((item) => {
        const text = format(item.used, item.total, item.label);
        return (
          <div key={item.label} className={s.item} data-state={item.used >= item.total ? "full" : "open"}>
            <Text as="span" size="sm" weight="semibold">
              {text}
            </Text>
            <ProgressBar value={item.used} max={item.total} label={text} />
          </div>
        );
      })}
    </div>
  );
}
