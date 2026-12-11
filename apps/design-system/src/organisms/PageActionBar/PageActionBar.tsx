import type { ReactNode } from "react";
import styles from "./PageActionBar.module.css";

export interface PageActionBarProps {
  title: ReactNode;
  actions?: ReactNode;
}

export function PageActionBar({ title, actions }: PageActionBarProps) {
  return (
    <div className={styles.root}>
      <div className={styles.title}>{title}</div>
      {actions ? <div className={styles.actions}>{actions}</div> : null}
    </div>
  );
}
