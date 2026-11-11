import type { CSSProperties } from "react";

/** Spacing steps that exist as --es-space-<step> in styles/base-tokens.css. */
export type SpaceStep = "0" | "0-5" | "1" | "1-5" | "2" | "2-5" | "3" | "3-5" | "4" | "4-5" | "5" | "6" | "7" | "8" | "10";

/** Sets a layout's gap custom property to a spacing token. Nothing is set when gap is omitted. */
export function gapStyle(property: "--stack-gap" | "--inline-gap", gap?: SpaceStep): CSSProperties | undefined {
  return gap === undefined ? undefined : ({ [property]: `var(--es-space-${gap})` } as CSSProperties);
}
