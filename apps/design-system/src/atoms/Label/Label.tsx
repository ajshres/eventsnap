import type { LabelHTMLAttributes } from "react";
import { cx } from "../../internal/cx";
import s from "./Label.module.css";

export type LabelProps = LabelHTMLAttributes<HTMLLabelElement>;

export function Label({ className, ...rest }: LabelProps) {
  return <label className={cx(s.label, className)} {...rest} />;
}
