import type { HTMLAttributes } from "react";
import { cx } from "../../internal/cx";
import s from "./Badge.module.css";

export type BadgeProps = Omit<HTMLAttributes<HTMLSpanElement>, "className" | "style"> & {
  /** success: open, ok. neutral: draft, closed. warning: nearing a limit. danger: failed. Default neutral. */
  tone?: "success" | "neutral" | "warning" | "danger";
};

export function Badge({ tone = "neutral", ...rest }: BadgeProps) {
  return <span className={cx(s.badge, s[tone])} {...rest} />;
}
