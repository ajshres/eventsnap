import { useId } from "react";

/** Stable ids for a field and its hint and error text, so labels and descriptions are wired up for screen readers. */
export function useFieldIds(id?: string) {
  const auto = useId();
  const base = id ?? auto;
  return { input: base, hint: `${base}-hint`, error: `${base}-error` };
}
