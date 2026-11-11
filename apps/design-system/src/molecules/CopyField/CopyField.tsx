import { useEffect, useRef, useState } from "react";
import { Button } from "../../atoms/Button/Button";
import { FormField } from "../FormField/FormField";
import s from "./CopyField.module.css";

export type CopyFieldProps = {
  label: string;
  value: string;
  /** Button text before copying. */
  copyLabel: string;
  /** Button text for a moment after copying. */
  copiedLabel: string;
  /** Called after the value reaches the clipboard. */
  onCopy?: () => void;
};

/** A read-only value with a copy button. */
export function CopyField({ label, value, copyLabel, copiedLabel, onCopy }: CopyFieldProps) {
  const [copied, setCopied] = useState(false);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  useEffect(() => () => clearTimeout(timer.current), []);

  const copy = async () => {
    await navigator.clipboard.writeText(value);
    setCopied(true);
    onCopy?.();
    clearTimeout(timer.current);
    timer.current = setTimeout(() => setCopied(false), 2000);
  };

  return (
    <div className={s.row}>
      <div className={s.input}>
        <FormField label={label} value={value} readOnly />
      </div>
      <Button variant="secondary" onClick={copy}>
        {copied ? copiedLabel : copyLabel}
      </Button>
    </div>
  );
}
