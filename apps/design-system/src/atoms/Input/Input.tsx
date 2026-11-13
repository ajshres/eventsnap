import { forwardRef, type InputHTMLAttributes } from "react";
import { cx } from "../../internal/cx";
import s from "./Input.module.css";

export type InputProps = Omit<InputHTMLAttributes<HTMLInputElement>, "size" | "className" | "style"> & {
  /** md (44px) for desktop forms, touch (56px) for the guest phone flow. Default md. */
  size?: "md" | "touch";
  /** Draws the error state. FormField sets this for you. */
  invalid?: boolean;
};

export const Input = forwardRef<HTMLInputElement, InputProps>(function Input(
  { size = "md", invalid, ...rest },
  ref,
) {
  return (
    <input
      ref={ref}
      aria-invalid={invalid || undefined}
      className={cx(s.input, s[size], invalid && s.invalid)}
      {...rest}
    />
  );
});
