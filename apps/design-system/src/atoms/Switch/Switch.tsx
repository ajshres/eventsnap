import { forwardRef, useId, type ButtonHTMLAttributes, type KeyboardEvent, type ReactNode } from "react";
import { Text } from "../Text/Text";
import { cx } from "../../internal/cx";
import s from "./Switch.module.css";

export type SwitchProps = Omit<ButtonHTMLAttributes<HTMLButtonElement>, "className" | "style" | "onChange" | "role" | "children"> & {
  /** Visible label; also the switch's accessible name. */
  label: ReactNode;
  /** Optional explanation under the label. */
  description?: ReactNode;
  checked: boolean;
  /** Called with the new on/off state. */
  onChange: (checked: boolean) => void;
};

/** An on/off switch. Toggles on click, Space and Enter. */
export const Switch = forwardRef<HTMLButtonElement, SwitchProps>(function Switch(
  { label, description, checked, onChange, disabled, id, ...rest },
  ref,
) {
  const auto = useId();
  const base = id ?? auto;
  const labelId = `${base}-label`;
  const descId = `${base}-desc`;

  // Space is handled on keyup like a native button; keydown is stopped so the browser does not also click.
  function onKeyDown(e: KeyboardEvent<HTMLButtonElement>) {
    if (e.key === " ") e.preventDefault();
  }
  function onKeyUp(e: KeyboardEvent<HTMLButtonElement>) {
    if (e.key !== " ") return;
    e.preventDefault();
    if (!disabled) onChange(!checked);
  }

  return (
    <div className={s.row}>
      <div className={s.text}>
        <Text as="span" id={labelId} weight="semibold">
          {label}
        </Text>
        {description ? (
          <Text as="span" size="sm" tone="muted" id={descId}>
            {description}
          </Text>
        ) : null}
      </div>
      <button
        ref={ref}
        id={base}
        type="button"
        role="switch"
        aria-checked={checked}
        aria-labelledby={labelId}
        aria-describedby={description ? descId : undefined}
        disabled={disabled}
        className={cx(s.track, checked && s.on)}
        onClick={() => onChange(!checked)}
        onKeyDown={onKeyDown}
        onKeyUp={onKeyUp}
        {...rest}
      >
        <span className={s.thumb} aria-hidden="true" />
      </button>
    </div>
  );
});
