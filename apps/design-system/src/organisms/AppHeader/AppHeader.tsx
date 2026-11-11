import type { ReactNode } from "react";
import s from "./AppHeader.module.css";

export type AppHeaderProps = {
  /** Shown on the right, such as the signed-in user. */
  end?: ReactNode;
};

/** The top bar with the EventSnap wordmark. */
export function AppHeader({ end }: AppHeaderProps) {
  return (
    <header className={s.header}>
      <span className={s.brand}>EventSnap</span>
      {end && <div className={s.end}>{end}</div>}
    </header>
  );
}
