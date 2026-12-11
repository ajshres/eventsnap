import type { ReactNode } from "react";
import s from "./AppHeader.module.css";

export type AppHeaderProps = {
  /** Shown on the right, such as the signed-in user. */
  end?: ReactNode;
  /** When set, the wordmark links here. */
  brandHref?: string;
};

/** The top bar with the EventSnap wordmark. */
export function AppHeader({ end, brandHref }: AppHeaderProps) {
  return (
    <header className={s.header}>
      {brandHref ? (
        <a className={s.brand} href={brandHref}>
          EventSnap
        </a>
      ) : (
        <span className={s.brand}>EventSnap</span>
      )}
      {end && <div className={s.end}>{end}</div>}
    </header>
  );
}
