import type { ElementType, HTMLAttributes } from "react";
import { gapStyle, type SpaceStep } from "../../internal/space";
import s from "./Stack.module.css";

export type StackProps = Omit<HTMLAttributes<HTMLElement>, "align" | "className" | "style"> & {
  /** Element to render. Default div. */
  as?: ElementType;
  /** Space between children, from the spacing scale. Default none. */
  gap?: SpaceStep;
  /** Cross-axis alignment. Default stretch. */
  align?: "start" | "center" | "end" | "stretch";
  /** Main-axis distribution. Default start. */
  justify?: "start" | "center" | "end" | "between";
};

/** Vertical flex column. */
export function Stack({ as: Tag = "div", gap, align, justify, ...rest }: StackProps) {
  return (
    <Tag
      className={s.stack}
      style={gapStyle("--stack-gap", gap)}
      data-align={align}
      data-justify={justify}
      {...rest}
    />
  );
}
