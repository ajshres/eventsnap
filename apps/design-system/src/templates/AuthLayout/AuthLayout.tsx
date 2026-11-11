import type { ReactNode } from "react";
import { Text } from "../../atoms/Text/Text";
import s from "./AuthLayout.module.css";

export type AuthLayoutProps = {
  /** Text for the brand panel. The tagline is display text, not a heading, so the page keeps one h1. */
  brand: { wordmark: string; tagline: string };
  /** The sign-in content, shown in the main area. */
  children: ReactNode;
};

/** Sign-in frame (C1): brand panel beside the content, stacked on narrow screens. */
export function AuthLayout({ brand, children }: AuthLayoutProps) {
  return (
    <div className={s.shell}>
      <aside className={s.brand}>
        <Text as="div" size="lg" weight="semibold" tone="onBrand">{brand.wordmark}</Text>
        <Text as="div" size="display" tone="onBrand">{brand.tagline}</Text>
      </aside>
      <main className={s.main}>{children}</main>
    </div>
  );
}
