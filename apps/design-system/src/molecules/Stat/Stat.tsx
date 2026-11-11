import type { ReactNode } from "react";
import s from "./Stat.module.css";

export type StatProps = {
  value: ReactNode;
  label: ReactNode;
};

/** A large number with a caption, such as "12 photos". */
export function Stat({ value, label }: StatProps) {
  return (
    <div className={s.stat}>
      <span className={s.value}>{value}</span>
      <span className={s.label}>{label}</span>
    </div>
  );
}
