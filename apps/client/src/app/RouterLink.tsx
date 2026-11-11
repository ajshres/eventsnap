import type { ReactNode } from "react";
import { Link } from "react-router";

/** Adapts React Router's `Link` to the `href` prop that design-system links use. */
export function RouterLink({ href, children, ...rest }: { href: string; children: ReactNode; className?: string; "aria-label"?: string; "data-status"?: string; "data-variant"?: string }) {
  return (
    <Link to={href} {...rest}>
      {children}
    </Link>
  );
}
