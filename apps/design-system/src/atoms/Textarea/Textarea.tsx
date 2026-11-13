import { forwardRef, useState, type ChangeEvent, type ReactNode, type TextareaHTMLAttributes } from "react";
import { Label } from "../Label/Label";
import { Text } from "../Text/Text";
import { cx } from "../../internal/cx";
import { useFieldIds } from "../../internal/useFieldIds";
import s from "./Textarea.module.css";

export type TextareaProps = Omit<TextareaHTMLAttributes<HTMLTextAreaElement>, "className" | "style"> & {
  /** Visible label, wired to the field for screen readers. */
  label: ReactNode;
  /** Help text under the field. Hidden while an error is shown. */
  hint?: ReactNode;
  /** When set, the field shows the error state and the message is announced to screen readers. */
  error?: ReactNode;
  /** Renders the counter text from (length, max) when maxLength is set. Default is "n / max". */
  counterLabel?: (length: number, max: number) => ReactNode;
};

/** A labelled multi-line field. With maxLength it shows a live "n / max" counter. */
export const Textarea = forwardRef<HTMLTextAreaElement, TextareaProps>(function Textarea(
  { label, hint, error, counterLabel, id, maxLength, value, defaultValue, onChange, ...rest },
  ref,
) {
  const ids = useFieldIds(id);
  const [typed, setTyped] = useState(() => String(defaultValue ?? ""));
  const length = value !== undefined ? String(value).length : typed.length;
  const describedBy = error ? ids.error : hint ? ids.hint : undefined;

  function handleChange(e: ChangeEvent<HTMLTextAreaElement>) {
    setTyped(e.target.value);
    onChange?.(e);
  }

  return (
    <div className={s.field}>
      <Label htmlFor={ids.input}>{label}</Label>
      <textarea
        ref={ref}
        id={ids.input}
        aria-invalid={Boolean(error) || undefined}
        aria-describedby={describedBy}
        className={cx(s.textarea, Boolean(error) && s.invalid)}
        maxLength={maxLength}
        value={value}
        defaultValue={value === undefined ? defaultValue : undefined}
        onChange={handleChange}
        {...rest}
      />
      <div className={s.footer}>
        {error ? (
          <Text as="span" size="sm" tone="danger" id={ids.error} role="alert">
            {error}
          </Text>
        ) : hint ? (
          <Text as="span" size="sm" tone="muted" id={ids.hint}>
            {hint}
          </Text>
        ) : (
          <span />
        )}
        {maxLength !== undefined ? (
          <span className={s.counter}>
            <Text as="span" size="xs" tone="muted" aria-live="polite">
            {counterLabel ? counterLabel(length, maxLength) : `${length} / ${maxLength}`}
          </Text>
          </span>
        ) : null}
      </div>
    </div>
  );
});
