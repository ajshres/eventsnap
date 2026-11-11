import { ProgressBar } from "../../atoms/ProgressBar/ProgressBar";
import s from "./UsageMeter.module.css";

export type UsageMeterProps = {
  used: number;
  limit: number;
  /** What is being counted, plural, such as "events" or "photos". */
  unit: string;
};

/** "1 of 2 events used" with a bar. Use it for any plan limit. */
export function UsageMeter({ used, limit, unit }: UsageMeterProps) {
  const text = `${used} of ${limit} ${unit} used`;
  return (
    <div className={s.meter}>
      <span className={s.text}>{text}</span>
      <ProgressBar value={used} max={limit} label={text} />
    </div>
  );
}
