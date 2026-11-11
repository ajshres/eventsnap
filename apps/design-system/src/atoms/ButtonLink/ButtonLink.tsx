import type { AnchorHTMLAttributes } from "react";
import { cx } from "../../internal/cx";
import buttonStyles from "../Button/Button.module.css";
import { useLinkComponent, type LinkComponentProps } from "../Link/LinkProvider";
import type { ButtonProps } from "../Button/Button";
import { isExternal, safeHref } from "../Link/href";
import s from "./ButtonLink.module.css";

export type ButtonLinkProps = Omit<AnchorHTMLAttributes<HTMLAnchorElement>, "href" | "className" | "style"> & {
  /** Destination. http(s), mailto and tel render a plain anchor; anything else goes through the app's router link. */
  to: string;
  /** Same variants as Button. Default primary. */
  variant?: NonNullable<ButtonProps["variant"]>;
  /** Same sizes as Button. Default md (44px). */
  size?: NonNullable<ButtonProps["size"]>;
  /** Stretch to the container width. */
  block?: boolean;
};

/** A link that looks exactly like a Button, for navigation. */
export function ButtonLink({ to, variant = "primary", size = "md", block, children, ...rest }: ButtonLinkProps) {
  const Link = useLinkComponent();
  const className = cx(buttonStyles.button, buttonStyles[variant], buttonStyles[size], block && buttonStyles.block, s.link);
  if (isExternal(to)) {
    return (
      <a href={safeHref(to)} className={className} data-variant={variant} {...rest}>
        {children}
      </a>
    );
  }
  const props = { href: to, className, "data-variant": variant, ...rest } as LinkComponentProps;
  return <Link {...props}>{children}</Link>;
}
