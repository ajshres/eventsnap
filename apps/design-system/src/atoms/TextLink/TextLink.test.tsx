import { render, screen } from "@testing-library/react";
import type { ReactNode } from "react";
import { describe, expect, it, vi } from "vitest";
import { LinkProvider } from "../Link/LinkProvider";
import { TextLink } from "./TextLink";

describe("TextLink", () => {
  it("renders a link with the href and children text", () => {
    render(<TextLink href="/account">Account</TextLink>);
    expect(screen.getByRole("link", { name: "Account" })).toHaveAttribute("href", "/account");
  });

  it("renders through the LinkProvider component", () => {
    const Spy = vi.fn(({ href, children }: { href: string; children: ReactNode }) => (
      <a href={href} data-spy="yes">
        {children}
      </a>
    ));
    render(
      <LinkProvider component={Spy}>
        <TextLink href="/account">Account</TextLink>
      </LinkProvider>,
    );
    expect(Spy).toHaveBeenCalled();
    expect(screen.getByRole("link", { name: "Account" })).toHaveAttribute("data-spy", "yes");
  });

  it("exposes its variant, inline by default", () => {
    render(
      <>
        <TextLink href="/a">Plain</TextLink>
        <TextLink href="/b" variant="nav">
          Nav
        </TextLink>
      </>,
    );
    expect(screen.getByRole("link", { name: "Plain" })).toHaveAttribute("data-variant", "inline");
    expect(screen.getByRole("link", { name: "Nav" })).toHaveAttribute("data-variant", "nav");
  });
});
