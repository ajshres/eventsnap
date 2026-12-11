import type { ReactNode } from "react";
import { AppHeader } from "../../organisms/AppHeader/AppHeader";
import s from "./DesktopLayout.module.css";

export type DesktopLayoutProps = {
  /** Right side of the header, such as the signed-in user. */
  headerEnd?: ReactNode;
  /** When set, the header's EventSnap wordmark links here. */
  brandHref?: string;
  children: ReactNode;
};

/** The client app's page frame: header, then a padded content column. */
export function DesktopLayout({ headerEnd, brandHref, children }: DesktopLayoutProps) {
  return (
    <div className={s.shell}>
      <AppHeader end={headerEnd} brandHref={brandHref} />
      <main className={s.main}>{children}</main>
    </div>
  );
}
