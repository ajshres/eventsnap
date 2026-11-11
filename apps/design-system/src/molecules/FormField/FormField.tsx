import { forwardRef, type ReactNode } from "react";
import { Input, type InputProps } from "../../atoms/Input/Input";
import { Label } from "../../atoms/Label/Label";
import { Text } from "../../atoms/Text/Text";
import { cx } from "../../internal/cx";
import { useFieldIds } from "../../internal/useFieldIds";
import s from "./FormField.module.css";

export type FormFieldProps = Omit<InputProps, "invalid"> & {
  label: ReactNode;
  /** Help text under the input. Hidden while an error is shown. */
  hint?: ReactNode;
  /** When set, the field shows the error state and the message is announced to screen readers. */
  error?: ReactNode;
};

/** A labelled input. Ids, aria-describedby and aria-invalid are wired for you. */
export const FormField = forwardRef<HTMLInputElement, FormFieldProps>(function FormField(
  { label, hint, error, id, className, ...inputProps },
  ref,
) {
  const ids = useFieldIds(id);
  const describedBy = error ? ids.error : hint ? ids.hint : undefined;
  return (
    <div className={cx(s.field, className)}>
      <Label htmlFor={ids.input}>{label}</Label>
      <Input ref={ref} id={ids.input} invalid={Boolean(error)} aria-describedby={describedBy} {...inputProps} />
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
