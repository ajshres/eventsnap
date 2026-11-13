import type { HTMLAttributes } from "react";
import s from "./Eyebrow.module.css";

/** Small uppercase line above a heading, such as the event name on guest screens. */
export function Eyebrow({ ...rest }: Omit<HTMLAttributes<HTMLSpanElement>, "className" | "style">) {
  return <span className={s.eyebrow} {...rest} />;
}
