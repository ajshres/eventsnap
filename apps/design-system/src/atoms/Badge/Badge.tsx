import type { HTMLAttributes } from "react";
import { cx } from "../../internal/cx";
import s from "./Badge.module.css";

export type BadgeProps = HTMLAttributes<HTMLSpanElement> & {
  /** success: open, ok. neutral: draft, closed. warning: nearing a limit. danger: failed. Default neutral. */
  tone?: "success" | "neutral" | "warning" | "danger";
};

export function Badge({ tone = "neutral", className, ...rest }: BadgeProps) {
  return <span className={cx(s.badge, s[tone], className)} {...rest} />;
}
