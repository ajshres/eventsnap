import { useRef, type CSSProperties, type KeyboardEvent } from "react";
import styles from "./ColorSwatchPicker.module.css";

export type ColorSwatchOption = { value: string; label: string };

export type ColorSwatchPickerProps = {
  /** Accessible name of the group. */
  label: string;
  /** Colours as #RRGGBB, each with an accessible name. */
  options: ColorSwatchOption[];
  value: string;
  onChange: (value: string) => void;
};

const HEX_COLOR = /^#[0-9a-fA-F]{6}$/;

/** A row of colour swatches, one radio each. Arrow keys move and select, wrapping around. */
export function ColorSwatchPicker({ label, options, value, onChange }: ColorSwatchPickerProps) {
  const refs = useRef<(HTMLButtonElement | null)[]>([]);
  const checkedIndex = options.findIndex((o) => o.value === value);
  const tabbable = checkedIndex >= 0 ? checkedIndex : 0;

  const move = (from: number, step: number) => {
    const next = (from + step + options.length) % options.length;
    onChange(options[next].value);
    refs.current[next]?.focus();
  };

  const onKeyDown = (event: KeyboardEvent, index: number) => {
    if (event.key === "ArrowRight" || event.key === "ArrowDown") {
      event.preventDefault();
      move(index, 1);
    } else if (event.key === "ArrowLeft" || event.key === "ArrowUp") {
      event.preventDefault();
      move(index, -1);
    }
  };

  return (
    <div role="radiogroup" aria-label={label} className={styles.group}>
      {options.map((option, index) => {
        const color = HEX_COLOR.test(option.value) ? option.value : undefined;
        return (
          <button
            key={option.value}
            ref={(el) => {
              refs.current[index] = el;
            }}
            type="button"
            role="radio"
            aria-checked={option.value === value}
            aria-label={option.label}
            tabIndex={index === tabbable ? 0 : -1}
            className={styles.target}
            onClick={() => onChange(option.value)}
            onKeyDown={(e) => onKeyDown(e, index)}
          >
            <span
              className={styles.swatch}
              data-color={color}
              style={color ? ({ "--es-swatch-color": color } as CSSProperties) : undefined}
            />
          </button>
        );
      })}
    </div>
  );
}
