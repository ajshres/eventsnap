import { forwardRef, type ChangeEvent, type ReactNode, type SelectHTMLAttributes } from "react";
import { Label } from "../Label/Label";
import { Text } from "../Text/Text";
import { cx } from "../../internal/cx";
import { useFieldIds } from "../../internal/useFieldIds";
import s from "./Select.module.css";

export type SelectOption = { value: string; label: string };

export type SelectProps = Omit<SelectHTMLAttributes<HTMLSelectElement>, "className" | "style" | "onChange" | "value" | "children"> & {
  /** Visible label, wired to the field for screen readers. Optional: without it, name the field with `aria-label`. */
  label?: ReactNode;
  options: SelectOption[];
  value: string;
  /** Called with the chosen option's value. */
  onChange: (value: string) => void;
  /** Help text under the field. Hidden while an error is shown. */
  hint?: ReactNode;
  /** When set, the field shows the error state and the message is announced to screen readers. */
  error?: ReactNode;
};

/** A labelled native dropdown. Ids, aria-describedby and aria-invalid are wired for you. */
export const Select = forwardRef<HTMLSelectElement, SelectProps>(function Select(
  { label, options, value, onChange, hint, error, id, ...rest },
  ref,
) {
  const ids = useFieldIds(id);
  const describedBy = error ? ids.error : hint ? ids.hint : undefined;
  return (
    <div className={s.field}>
      {label ? <Label htmlFor={ids.input}>{label}</Label> : null}
      <select
        ref={ref}
        id={ids.input}
        className={cx(s.select, Boolean(error) && s.invalid)}
        aria-invalid={Boolean(error) || undefined}
        aria-describedby={describedBy}
        value={value}
        onChange={(e: ChangeEvent<HTMLSelectElement>) => onChange(e.target.value)}
        {...rest}
      >
        {options.map((o) => (
          <option key={o.value} value={o.value}>
            {o.label}
          </option>
        ))}
      </select>
      {error ? (
        <Text as="span" size="sm" tone="danger" id={ids.error} role="alert">
          {error}
        </Text>
      ) : hint ? (
        <Text as="span" size="sm" tone="muted" id={ids.hint}>
          {hint}
        </Text>
      ) : null}
    </div>
  );
});
