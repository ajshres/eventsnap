import type { LabelHTMLAttributes } from "react";
import s from "./Label.module.css";

export type LabelProps = Omit<LabelHTMLAttributes<HTMLLabelElement>, "className" | "style">;

export function Label({ ...rest }: LabelProps) {
  return <label className={s.label} {...rest} />;
}
