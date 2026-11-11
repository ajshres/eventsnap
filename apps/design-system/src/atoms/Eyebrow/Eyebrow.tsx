import type { HTMLAttributes } from "react";
import { cx } from "../../internal/cx";
import s from "./Eyebrow.module.css";

/** Small uppercase line above a heading, such as the event name on guest screens. */
export function Eyebrow({ className, ...rest }: HTMLAttributes<HTMLSpanElement>) {
  return <span className={cx(s.eyebrow, className)} {...rest} />;
}
