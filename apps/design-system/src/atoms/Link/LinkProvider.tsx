import { createContext, useContext, type ComponentType, type CSSProperties, type ReactNode } from "react";

export type LinkComponentProps = {
  href: string;
  className?: string;
  children: ReactNode;
  "aria-label"?: string;
  style?: CSSProperties;
  "data-status"?: string;
  "data-variant"?: string;
};

export type LinkComponent = ComponentType<LinkComponentProps>;

export type LinkProviderProps = {
  /** The router link the design system renders its links through, for example React Router's `Link` wrapped to accept `href`. */
  component: LinkComponent;
  children: ReactNode;
};

const PlainAnchor: LinkComponent = ({ href, className, children, ...rest }) => (
  <a href={href} className={className} {...rest}>{children}</a>
);

const LinkContext = createContext<LinkComponent>(PlainAnchor);

/** Lets an app swap the plain `<a>` used by linking components for its router link. */
export function LinkProvider({ component, children }: LinkProviderProps) {
  return <LinkContext.Provider value={component}>{children}</LinkContext.Provider>;
}

/** Internal. Returns the provided link component, or a plain anchor. */
export function useLinkComponent(): LinkComponent {
  return useContext(LinkContext);
}
