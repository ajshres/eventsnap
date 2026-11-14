import { useId, useRef, type KeyboardEvent } from "react";
import styles from "./OptionCardGroup.module.css";

export type OptionCard = { value: string; title: string; description: string };

export type OptionCardGroupProps = {
  /** Visible heading of the group; it names the radio group. */
  legend: string;
  /** Form name shared by every radio. */
  name: string;
  options: OptionCard[];
  value: string;
  onChange: (value: string) => void;
};

/** A radio group drawn as stacked cards. Each card's title labels its radio and its description describes it. */
export function OptionCardGroup({ legend, name, options, value, onChange }: OptionCardGroupProps) {
  const baseId = useId();
  const refs = useRef<(HTMLInputElement | null)[]>([]);

  const move = (from: number, step: number) => {
    const next = (from + step + options.length) % options.length;
    onChange(options[next].value);
    refs.current[next]?.focus();
  };

  const onKeyDown = (event: KeyboardEvent<HTMLInputElement>, index: number) => {
    if (event.key === "ArrowRight" || event.key === "ArrowDown") {
      event.preventDefault();
      move(index, 1);
    } else if (event.key === "ArrowLeft" || event.key === "ArrowUp") {
      event.preventDefault();
      move(index, -1);
    }
  };

  return (
    <fieldset className={styles.group} role="radiogroup">
      <legend className={styles.legend}>{legend}</legend>
      {options.map((option, index) => {
        const titleId = `${baseId}-title-${index}`;
        const descriptionId = `${baseId}-description-${index}`;
        return (
          <label key={option.value} className={styles.card}>
            <input
              ref={(el) => {
                refs.current[index] = el;
              }}
              className={styles.input}
              type="radio"
              name={name}
              value={option.value}
              checked={option.value === value}
              aria-labelledby={titleId}
              aria-describedby={descriptionId}
              onChange={() => onChange(option.value)}
              onKeyDown={(e) => onKeyDown(e, index)}
            />
            <span id={titleId} className={styles.title}>
              {option.title}
            </span>
            <span id={descriptionId} className={styles.description}>
              {option.description}
            </span>
          </label>
        );
      })}
    </fieldset>
  );
}
