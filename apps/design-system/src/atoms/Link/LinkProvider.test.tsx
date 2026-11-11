import { render, screen } from "@testing-library/react";
import type { ReactNode } from "react";
import { describe, expect, it, vi } from "vitest";
import { EmptySlotCard } from "../../organisms/EmptySlotCard/EmptySlotCard";
import { EventCard } from "../../organisms/EventCard/EventCard";
import { LinkProvider } from "./LinkProvider";

type SpyProps = { href: string; className?: string; children: ReactNode; "aria-label"?: string };

const event = {
  name: "Sita and Ram Wedding",
  dateLabel: "12 Dec 2026",
  status: "open" as const,
  statusLabel: "Open",
  accentColor: "#C2410C",
  stats: [{ label: "Uploads", value: "128" }],
  href: "/events/abc",
};
const slot = {
  title: "Create your next event",
  description: "Start a new gallery.",
  actionLabel: "New event",
  href: "/events/new",
};

function setup() {
  const received: SpyProps[] = [];
  const Spy = vi.fn((props: SpyProps) => {
    received.push(props);
    return (
      <a data-spy="" href={props.href} className={props.className} aria-label={props["aria-label"]}>
        {props.children}
      </a>
    );
  });
  return { Spy, received };
}

describe("LinkProvider", () => {
  it("without a provider, EventCard and EmptySlotCard render plain anchors with the href", () => {
    render(
      <>
        <EventCard {...event} />
        <EmptySlotCard {...slot} />
      </>,
    );
    const card = screen.getByRole("link", { name: /Sita and Ram Wedding/ });
    const action = screen.getByRole("link", { name: "New event" });
    expect(card).toHaveAttribute("href", "/events/abc");
    expect(action).toHaveAttribute("href", "/events/new");
    expect(card).not.toHaveAttribute("data-spy");
    expect(action).not.toHaveAttribute("data-spy");
  });

  it("with a provider, EventCard renders through the provided component", () => {
    const { Spy, received } = setup();
    render(
      <LinkProvider component={Spy}>
        <EventCard {...event} />
      </LinkProvider>,
    );
    const link = screen.getByRole("link", { name: /Sita and Ram Wedding/ });
    expect(link).toHaveAttribute("data-spy");
    expect(link).toHaveAttribute("href", "/events/abc");
    expect(received.some((p) => p.href === "/events/abc")).toBe(true);
  });

  it("with a provider, EmptySlotCard renders through the provided component", () => {
    const { Spy, received } = setup();
    render(
      <LinkProvider component={Spy}>
        <EmptySlotCard {...slot} />
      </LinkProvider>,
    );
    const link = screen.getByRole("link", { name: "New event" });
    expect(link).toHaveAttribute("data-spy");
    expect(link).toHaveAttribute("href", "/events/new");
    expect(received.some((p) => p.href === "/events/new")).toBe(true);
  });

  it("a disabled EmptySlotCard renders no link with or without a provider", () => {
    const { Spy } = setup();
    const { unmount } = render(<EmptySlotCard {...slot} disabled />);
    expect(screen.queryByRole("link")).toBeNull();
    unmount();
    render(
      <LinkProvider component={Spy}>
        <EmptySlotCard {...slot} disabled />
      </LinkProvider>,
    );
    expect(screen.queryByRole("link")).toBeNull();
    expect(Spy).not.toHaveBeenCalled();
  });
});
