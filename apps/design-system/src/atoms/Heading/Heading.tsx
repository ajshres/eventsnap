import type { HTMLAttributes } from "react";
import { cx } from "../../internal/cx";
import s from "./Heading.module.css";

export type HeadingProps = HTMLAttributes<HTMLHeadingElement> & {
  /** The HTML heading level, for document structure. */
  level: 1 | 2 | 3 | 4 | 5 | 6;
  /** The typography role to look like, if different from the level. Default matches the level. */
  size?: "display" | "h1" | "h2" | "h3" | "h4" | "h5" | "h6";
};

export function Heading({ level, size, className, ...rest }: HeadingProps) {
  const Tag = `h${level}` as const;
  return <Tag className={cx(s.heading, s[size ?? Tag], className)} {...rest} />;
}
