import type { ReactNode } from "react";
import { useLinkComponent } from "../Link/LinkProvider";
import styles from "./TextLink.module.css";

export type TextLinkProps = {
  href: string;
  children: ReactNode;
  /** `inline` sits in running text; `nav` is medium weight with no underline at rest. */
  variant?: "inline" | "nav";
};

/** A brand-coloured text link, rendered through the app's router link. */
export function TextLink({ href, children, variant = "inline" }: TextLinkProps) {
  const Link = useLinkComponent();
  return (
    <Link href={href} className={styles.link} data-variant={variant}>
      {children}
    </Link>
  );
}
