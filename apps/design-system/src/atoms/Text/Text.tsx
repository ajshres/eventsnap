import type { HTMLAttributes } from "react";
import { cx } from "../../internal/cx";
import s from "./Text.module.css";

export type TextProps = HTMLAttributes<HTMLElement> & {
  /** Default p. */
  as?: "p" | "span" | "div" | "small";
  /** Typography role. display: display type for brand panels. lg: body-lg, base: body, sm: body-sm, xs: caption. Default base. */
  size?: "display" | "lg" | "base" | "sm" | "xs";
  /** default: main text. body: long-form copy. muted: secondary. danger: errors. onBrand: on the brand colour. Default default. */
  tone?: "default" | "body" | "muted" | "danger" | "onBrand";
  /** Overrides the weight. Default regular. */
  weight?: "regular" | "medium" | "semibold";
};

export function Text({ as: Tag = "p", size = "base", tone = "default", weight = "regular", className, ...rest }: TextProps) {
  return <Tag className={cx(s.text, s[size], s[tone], s[weight], className)} {...rest} />;
}
