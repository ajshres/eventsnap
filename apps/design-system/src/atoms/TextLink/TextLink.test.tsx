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

  it.each([
    "javascript:alert(1)",
    "JavaScript:alert(1)",
    "  javascript:alert(1)",
    "java\tscript:alert(1)",
    "data:text/html,x",
    "vbscript:x",
  ])("renders href # and skips the provider for unsafe %j", (unsafe) => {
    const Spy = vi.fn(({ href, children }: { href: string; children: ReactNode }) => (
      <a href={href}>{children}</a>
    ));
    render(
      <LinkProvider component={Spy}>
        <TextLink href={unsafe}>Unsafe</TextLink>
      </LinkProvider>,
    );
    expect(Spy).not.toHaveBeenCalled();
    expect(screen.getByRole("link", { name: "Unsafe" })).toHaveAttribute("href", "#");
  });

  it.each(["https://x.test", "mailto:a@b.test"])("keeps safe external %s as a plain anchor", (safe) => {
    const Spy = vi.fn(({ href, children }: { href: string; children: ReactNode }) => (
      <a href={href}>{children}</a>
    ));
    render(
      <LinkProvider component={Spy}>
        <TextLink href={safe}>Safe</TextLink>
      </LinkProvider>,
    );
    expect(Spy).not.toHaveBeenCalled();
    expect(screen.getByRole("link", { name: "Safe" })).toHaveAttribute("href", safe);
  });

  it("sends an internal path through the provider", () => {
    const Spy = vi.fn(({ href, children }: { href: string; children: ReactNode }) => (
      <a href={href}>{children}</a>
    ));
    render(
      <LinkProvider component={Spy}>
        <TextLink href="/events/1">Internal</TextLink>
      </LinkProvider>,
    );
    expect(Spy).toHaveBeenCalled();
    expect(screen.getByRole("link", { name: "Internal" })).toHaveAttribute("href", "/events/1");
  });
});
