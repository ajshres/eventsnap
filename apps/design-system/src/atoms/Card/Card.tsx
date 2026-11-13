import type { HTMLAttributes } from "react";
import { cx } from "../../internal/cx";
import s from "./Card.module.css";

export type CardProps = Omit<HTMLAttributes<HTMLDivElement>, "className" | "style"> & {
  /** solid: white surface. dashed: an empty slot or call to action. Default solid. */
  variant?: "solid" | "dashed";
};

export function Card({ variant = "solid", ...rest }: CardProps) {
  return <div className={cx(s.card, s[variant])} {...rest} />;
}
