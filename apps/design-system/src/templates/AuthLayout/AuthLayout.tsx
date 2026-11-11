import type { ReactNode } from "react";
import { Text } from "../../atoms/Text/Text";
import s from "./AuthLayout.module.css";

export type AuthLayoutProps = {
  /** Text for the brand panel. The tagline is display text, not a heading, so the page keeps one h1. */
  brand: {
    wordmark: string;
    tagline: string;
    subline?: string;
    footnote?: string;
  };
  /** The sign-in content, shown in the main area. */
  children: ReactNode;
};

/** Sign-in frame (C1): brand panel beside the content, stacked on narrow screens. */
export function AuthLayout({ brand, children }: AuthLayoutProps) {
  return (
    <div className={s.root}>
      <div className={s.shell}>
        <aside className={s.brand}>
          <Text
            as="div"
            size="lg"
            family="display"
            weight="bold"
            tone="onBrand"
          >
            {brand.wordmark}
          </Text>
          <div className={s.pitch}>
            <Text
              as="div"
              size="display"
              family="display"
              weight="semibold"
              tone="onBrand"
            >
              {brand.tagline}
            </Text>
            {brand.subline && (
              <Text as="div" size="lg" tone="onBrand">
                {brand.subline}
              </Text>
            )}
          </div>
          {brand.footnote && (
            <Text as="div" size="sm" tone="onBrand">
              {brand.footnote}
            </Text>
          )}
        </aside>
        <main className={s.main}>{children}</main>
      </div>
    </div>
  );
}
