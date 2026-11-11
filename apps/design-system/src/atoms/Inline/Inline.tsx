import type { ElementType, HTMLAttributes } from "react";
import { gapStyle, type SpaceStep } from "../../internal/space";
import s from "./Inline.module.css";

export type InlineProps = Omit<HTMLAttributes<HTMLElement>, "align" | "className" | "style"> & {
  /** Element to render. Default div. */
  as?: ElementType;
  /** Space between items, from the spacing scale. Default none. */
  gap?: SpaceStep;
  /** Cross-axis alignment. Default stretch. */
  align?: "start" | "center" | "end" | "stretch";
  /** Main-axis distribution. Default start. */
  justify?: "start" | "center" | "end" | "between";
};

/** Horizontal row that wraps when it runs out of width. */
export function Inline({ as: Tag = "div", gap, align, justify, ...rest }: InlineProps) {
  return (
    <Tag
      className={s.inline}
      style={gapStyle("--inline-gap", gap)}
      data-align={align}
      data-justify={justify}
      {...rest}
    />
  );
}
