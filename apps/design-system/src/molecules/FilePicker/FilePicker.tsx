import { useRef, type ChangeEvent } from "react";
import { Button } from "../../atoms/Button/Button";
import { Text } from "../../atoms/Text/Text";
import s from "./FilePicker.module.css";

export type FilePickerProps = {
  /** Button text. */
  label: string;
  /** Passed to the file input, such as "image/*,video/*". */
  accept: string;
  /** Optional line under the button. */
  hint?: string;
  /** Opens the camera on phones: "user" or "environment". */
  capture?: "user" | "environment";
  /** Allow several files. Default true. */
  multiple?: boolean;
  disabled?: boolean;
  onFiles: (files: File[]) => void;
};

/** A big touch button that opens the phone's file chooser. */
export function FilePicker({ label, accept, hint, capture, multiple = true, disabled, onFiles }: FilePickerProps) {
  const inputRef = useRef<HTMLInputElement>(null);

  function handleChange(event: ChangeEvent<HTMLInputElement>) {
    const files = Array.from(event.target.files ?? []);
    if (files.length > 0) onFiles(files);
    event.target.value = "";
  }

  return (
    <div className={s.picker}>
      <input
        ref={inputRef}
        className={s.input}
        type="file"
        accept={accept}
        capture={capture}
        multiple={multiple}
        disabled={disabled}
        tabIndex={-1}
        aria-hidden="true"
        onChange={handleChange}
      />
      <Button size="touch" block disabled={disabled} onClick={() => inputRef.current?.click()}>
        {label}
      </Button>
      {hint ? (
        <Text as="span" size="sm" tone="muted">
          {hint}
        </Text>
      ) : null}
    </div>
  );
}
