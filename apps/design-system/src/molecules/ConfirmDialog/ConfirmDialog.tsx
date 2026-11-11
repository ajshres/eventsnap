import { useEffect, useId, useRef, useState, type KeyboardEvent, type ReactNode } from "react";
import { Button } from "../../atoms/Button/Button";
import { Heading } from "../../atoms/Heading/Heading";
import { Text } from "../../atoms/Text/Text";
import { FormField } from "../FormField/FormField";
import s from "./ConfirmDialog.module.css";

export type ConfirmDialogProps = {
  open: boolean;
  title: string;
  body: ReactNode;
  confirmLabel: string;
  cancelLabel: string;
  onConfirm: () => void;
  onCancel: () => void;
  /** danger: an alertdialog with a danger confirm button. Default default. */
  tone?: "default" | "danger";
  /** When set, confirm stays disabled until the user types exactly this text (case-sensitive). */
  confirmText?: string;
  /** Label of the confirm-text input. Required with confirmText. */
  confirmTextLabel?: string;
};

const FOCUSABLE = 'button:not([disabled]), input:not([disabled]), [href], select, textarea, [tabindex]:not([tabindex="-1"])';

/** A modal confirmation. Traps focus, closes on Escape, and can require typed text before confirming. */
export function ConfirmDialog({
  open,
  title,
  body,
  confirmLabel,
  cancelLabel,
  onConfirm,
  onCancel,
  tone = "default",
  confirmText,
  confirmTextLabel,
}: ConfirmDialogProps) {
  const titleId = useId();
  const bodyId = useId();
  const [typed, setTyped] = useState("");
  const dialogRef = useRef<HTMLDivElement>(null);
  const inputRef = useRef<HTMLInputElement>(null);
  const cancelRef = useRef<HTMLButtonElement>(null);
  const hasInput = confirmText !== undefined;

  useEffect(() => {
    if (!open) {
      setTyped("");
      return;
    }
    const previous = document.activeElement as HTMLElement | null;
    (hasInput ? inputRef.current : cancelRef.current)?.focus();
    return () => previous?.focus?.();
  }, [open, hasInput]);

  if (!open) return null;

  const onKeyDown = (e: KeyboardEvent<HTMLDivElement>) => {
    if (e.key === "Escape") {
      e.stopPropagation();
      onCancel();
      return;
    }
    if (e.key !== "Tab") return;
    const items = Array.from(dialogRef.current?.querySelectorAll<HTMLElement>(FOCUSABLE) ?? []);
    if (items.length === 0) return;
    const first = items[0]!;
    const last = items[items.length - 1]!;
    const active = document.activeElement;
    if (e.shiftKey && (active === first || !dialogRef.current?.contains(active))) {
      e.preventDefault();
      last.focus();
    } else if (!e.shiftKey && (active === last || !dialogRef.current?.contains(active))) {
      e.preventDefault();
      first.focus();
    }
  };

  const confirmDisabled = hasInput && typed !== confirmText;

  return (
    <div className={s.backdrop}>
      <div
        ref={dialogRef}
        role={tone === "danger" ? "alertdialog" : "dialog"}
        aria-modal="true"
        aria-labelledby={titleId}
        aria-describedby={bodyId}
        data-tone={tone}
        className={s.card}
        onKeyDown={onKeyDown}
      >
        <Heading level={2} size="h4" id={titleId}>
          {title}
        </Heading>
        <Text as="div" tone="body" id={bodyId}>
          {body}
        </Text>
        {hasInput ? (
          <FormField
            ref={inputRef}
            label={confirmTextLabel}
            value={typed}
            onChange={(e) => setTyped(e.target.value)}
            autoComplete="off"
          />
        ) : null}
        <div className={s.actions}>
          <Button ref={cancelRef} variant="secondary" onClick={onCancel}>
            {cancelLabel}
          </Button>
          <Button variant={tone === "danger" ? "danger" : "primary"} disabled={confirmDisabled} onClick={onConfirm}>
            {confirmLabel}
          </Button>
        </div>
      </div>
    </div>
  );
}
