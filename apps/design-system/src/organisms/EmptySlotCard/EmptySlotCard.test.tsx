import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { EmptySlotCard } from "./EmptySlotCard";

const base = {
  title: "Create your next event",
  description: "Start a new gallery for guests to share photos.",
  actionLabel: "New event",
  href: "/events/new",
};

describe("EmptySlotCard", () => {
  it("shows the title and description", () => {
    render(<EmptySlotCard {...base} />);
    expect(screen.getByText("Create your next event")).toBeInTheDocument();
    expect(screen.getByText("Start a new gallery for guests to share photos.")).toBeInTheDocument();
  });

  it("offers the action as a link named by actionLabel to href", () => {
    render(<EmptySlotCard {...base} />);
    expect(screen.getByRole("link", { name: "New event" })).toHaveAttribute("href", "/events/new");
  });

  it("when disabled shows the action as text with aria-disabled and not as a link", () => {
    render(<EmptySlotCard {...base} disabled />);
    expect(screen.queryByRole("link")).toBeNull();
    expect(screen.getByText("New event")).toHaveAttribute("aria-disabled", "true");
  });
});
