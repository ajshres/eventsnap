import { cx } from "../../internal/cx";
import s from "./ProgressBar.module.css";

export type ProgressBarProps = {
  /** Current amount. Clamped to 0..max. */
  value: number;
  /** Default 100. */
  max?: number;
  /** Accessible name. Give this or `labelledBy`, because the bar has no visible text of its own. */
  label?: string;
  /** Id of an element that names the bar, used when the name is already visible. */
  labelledBy?: string;
  /** sm: 6px, md: 8px. Default md. */
  size?: "sm" | "md";
  className?: string;
};

export function ProgressBar({ value, max = 100, label, labelledBy, size = "md", className }: ProgressBarProps) {
  const safeMax = max > 0 ? max : 1;
  const clamped = Math.min(Math.max(value, 0), safeMax);
  return (
    <div
      role="progressbar"
      aria-label={label}
      aria-labelledby={labelledBy}
      aria-valuemin={0}
      aria-valuemax={safeMax}
      data-size={size}
      aria-valuenow={clamped}
      className={cx(s.track, s[size], className)}
    >
      <div className={s.fill} style={{ width: `${(clamped / safeMax) * 100}%` }} />
    </div>
  );
}
