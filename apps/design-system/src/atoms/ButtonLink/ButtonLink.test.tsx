import { render, screen } from "@testing-library/react";
import type { ReactNode } from "react";
import { describe, expect, it, vi } from "vitest";
import { LinkProvider } from "../Link/LinkProvider";
import { ButtonLink } from "./ButtonLink";

describe("ButtonLink", () => {
  it("renders a link with an accessible name and href from to", () => {
    render(<ButtonLink to="/events/new">Create event</ButtonLink>);
    expect(screen.getByRole("link", { name: "Create event" })).toHaveAttribute("href", "/events/new");
  });

  it("exposes its variant, primary by default", () => {
    render(
      <>
        <ButtonLink to="/a">Plain</ButtonLink>
        <ButtonLink to="/b" variant="danger">
          Danger
        </ButtonLink>
      </>,
    );
    expect(screen.getByRole("link", { name: "Plain" })).toHaveAttribute("data-variant", "primary");
    expect(screen.getByRole("link", { name: "Danger" })).toHaveAttribute("data-variant", "danger");
  });

  it("renders through the LinkProvider component", () => {
    const Spy = vi.fn(({ href, children }: { href: string; children: ReactNode }) => (
      <a href={href} data-spy="yes">
        {children}
      </a>
    ));
    render(
      <LinkProvider component={Spy}>
        <ButtonLink to="/account">Account</ButtonLink>
      </LinkProvider>,
    );
    expect(Spy).toHaveBeenCalled();
    expect(screen.getByRole("link", { name: "Account" })).toHaveAttribute("data-spy", "yes");
  });

  it.each(["mailto:host@example.com", "https://example.com/x"])(
    "renders a plain anchor for external %s even inside a provider",
    (to) => {
      const Spy = vi.fn(({ href, children }: { href: string; children: ReactNode }) => (
        <a href={href} data-spy="yes">
          {children}
        </a>
      ));
      render(
        <LinkProvider component={Spy}>
          <ButtonLink to={to}>External</ButtonLink>
        </LinkProvider>,
      );
      expect(Spy).not.toHaveBeenCalled();
      const link = screen.getByRole("link", { name: "External" });
      expect(link).toHaveAttribute("href", to);
      expect(link).not.toHaveAttribute("data-spy");
    },
  );

  it("forwards anchor props", () => {
    render(
      <ButtonLink to="/a" aria-describedby="hint">
        Go
      </ButtonLink>,
    );
    expect(screen.getByRole("link", { name: "Go" })).toHaveAttribute("aria-describedby", "hint");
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
        <ButtonLink to={unsafe}>Unsafe</ButtonLink>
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
        <ButtonLink to={safe}>Safe</ButtonLink>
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
        <ButtonLink to="/events/1">Internal</ButtonLink>
      </LinkProvider>,
    );
    expect(Spy).toHaveBeenCalled();
    expect(screen.getByRole("link", { name: "Internal" })).toHaveAttribute("href", "/events/1");
  });
});
