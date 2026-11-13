import { forwardRef, type ButtonHTMLAttributes } from "react";
import { cx } from "../../internal/cx";
import s from "./Button.module.css";

export type ButtonProps = Omit<ButtonHTMLAttributes<HTMLButtonElement>, "className" | "style"> & {
  /** primary: main action. secondary: neutral. outline: primary-coloured but quiet. danger: solid red for retry or destructive actions. Default primary. */
  variant?: "primary" | "secondary" | "outline" | "danger";
  /** md (44px) and lg (48px) for desktop, touch (56px) for the guest phone flow. Default md. */
  size?: "md" | "lg" | "touch";
  /** Stretch to the container width. */
  block?: boolean;
  /** Shows a busy state and blocks clicks, keeping the label for screen readers. */
  loading?: boolean;
};

export const Button = forwardRef<HTMLButtonElement, ButtonProps>(function Button(
  { variant = "primary", size = "md", block, loading, disabled, type = "button", children, ...rest },
  ref,
) {
  return (
    <button
      ref={ref}
      type={type}
      disabled={disabled || loading}
      data-variant={variant}
      aria-busy={loading || undefined}
      className={cx(s.button, s[variant], s[size], block && s.block, loading && s.loading)}
      {...rest}
    >
      {children}
    </button>
  );
});
