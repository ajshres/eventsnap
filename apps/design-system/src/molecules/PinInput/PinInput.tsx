import { useId, useRef, type ClipboardEvent, type ChangeEvent, type KeyboardEvent, type ReactNode } from "react";
import { Label } from "../../atoms/Label/Label";
import { Text } from "../../atoms/Text/Text";
import { cx } from "../../internal/cx";
import s from "./PinInput.module.css";

export type PinInputProps = {
  /** Visible label for the whole PIN. */
  label: ReactNode;
  /** The digits entered so far, e.g. "12". */
  value: string;
  /** Called with the joined digits on every change. */
  onChange: (value: string) => void;
  /** Called once with the full PIN when the last box is filled. Default length 4. */
  onComplete?: (value: string) => void;
  length?: number;
  /** Accessible name for each box, e.g. "Digit 2 of 4". Apps pass a translated string. */
  digitLabel: (n: number, total: number) => string;
  /** When set, the boxes show the error state and the message is announced. */
  error?: ReactNode;
  disabled?: boolean;
  id?: string;
};

/** One large numeric box per digit, for the guest phone flow. Typing advances, Backspace goes back, paste fills all. */
export function PinInput({
  label,
  value,
  onChange,
  onComplete,
  length = 4,
  digitLabel,
  error,
  disabled,
  id,
}: PinInputProps) {
  const auto = useId();
  const base = id ?? auto;
  const labelId = `${base}-label`;
  const errorId = `${base}-error`;
  const refs = useRef<(HTMLInputElement | null)[]>([]);
  const digits = Array.from({ length }, (_, i) => value[i] ?? "");

  function commit(next: string[], focusIndex: number) {
    const joined = next.join("");
    onChange(joined);
    refs.current[Math.min(focusIndex, length - 1)]?.focus();
    if (joined.length === length) onComplete?.(joined);
  }

  function handleChange(i: number, e: ChangeEvent<HTMLInputElement>) {
    const typed = e.target.value.replace(/\D/g, "");
    const next = [...digits];
    if (e.target.value === "") {
      next[i] = "";
      onChange(next.join(""));
      return;
    }
    if (typed === "") return;
    const chars = typed.slice(-1);
    next[i] = chars;
    commit(next, i + 1);
  }

  function handleKeyDown(i: number, e: KeyboardEvent<HTMLInputElement>) {
    if (e.key === "Backspace" && digits[i] === "" && i > 0) {
      e.preventDefault();
      const next = [...digits];
      next[i - 1] = "";
      onChange(next.join(""));
      refs.current[i - 1]?.focus();
    }
  }

  function handlePaste(i: number, e: ClipboardEvent<HTMLInputElement>) {
    const pasted = e.clipboardData.getData("text").replace(/\D/g, "");
    if (!pasted) return;
    e.preventDefault();
    const next = [...digits];
    pasted
      .slice(0, length - i)
      .split("")
      .forEach((d, k) => {
        next[i + k] = d;
      });
    commit(next, i + pasted.length);
  }

  return (
    <div className={s.field}>
      <Label id={labelId} htmlFor={`${base}-0`}>
        {label}
      </Label>
      <div
        role="group"
        aria-labelledby={labelId}
        aria-invalid={Boolean(error) || undefined}
        aria-describedby={error ? errorId : undefined}
        className={s.boxes}
      >
        {digits.map((d, i) => (
          <input
            key={i}
            ref={(el) => {
              refs.current[i] = el;
            }}
            id={`${base}-${i}`}
            className={cx(s.box, Boolean(error) && s.invalid)}
            type="text"
            inputMode="numeric"
            pattern="[0-9]*"
            maxLength={1}
            autoComplete={i === 0 ? "one-time-code" : "off"}
            aria-label={digitLabel(i + 1, length)}
            aria-invalid={Boolean(error) || undefined}
            value={d}
            disabled={disabled}
            onChange={(e) => handleChange(i, e)}
            onKeyDown={(e) => handleKeyDown(i, e)}
            onPaste={(e) => handlePaste(i, e)}
          />
        ))}
      </div>
      {error ? (
        <Text as="span" size="sm" tone="danger" id={errorId} role="alert">
          {error}
        </Text>
      ) : null}
    </div>
  );
}
