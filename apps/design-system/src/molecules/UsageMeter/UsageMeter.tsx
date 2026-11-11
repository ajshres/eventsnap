import { useId, type ReactNode } from "react";
import { ProgressBar } from "../../atoms/ProgressBar/ProgressBar";
import s from "./UsageMeter.module.css";

export type UsageMeterProps = {
  used: number;
  limit: number;
  /** Translated visible text, such as "1 of 2 events used". Also names the bar. */
  label: ReactNode;
};

/** A plan-limit label with a bar. Use it for any plan limit. */
export function UsageMeter({ used, limit, label }: UsageMeterProps) {
  const id = useId();
  return (
    <div className={s.meter}>
      <span id={id} className={s.text}>{label}</span>
      <ProgressBar value={used} max={limit} labelledBy={id} />
    </div>
  );
}
