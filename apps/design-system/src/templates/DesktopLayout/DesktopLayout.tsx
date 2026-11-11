import type { ReactNode } from "react";
import { AppHeader } from "../../organisms/AppHeader/AppHeader";
import s from "./DesktopLayout.module.css";

export type DesktopLayoutProps = {
  /** Right side of the header, such as the signed-in user. */
  headerEnd?: ReactNode;
  children: ReactNode;
};

/** The client app's page frame: header, then a padded content column. */
export function DesktopLayout({ headerEnd, children }: DesktopLayoutProps) {
  return (
    <div className={s.shell}>
      <AppHeader end={headerEnd} />
      <main className={s.main}>{children}</main>
    </div>
  );
}
