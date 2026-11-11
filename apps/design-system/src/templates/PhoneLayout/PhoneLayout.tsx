import type { ReactNode } from "react";
import { cx } from "../../internal/cx";
import s from "./PhoneLayout.module.css";

export type PhoneLayoutProps = {
  children: ReactNode;
  /** center: short screens such as PIN or thank-you. top: screens that scroll, such as the upload list. Default center. */
  align?: "center" | "top";
};

/** The guest flow's single-column phone layout. */
export function PhoneLayout({ children, align = "center" }: PhoneLayoutProps) {
  return <main className={cx(s.phone, s[align])}>{children}</main>;
}
