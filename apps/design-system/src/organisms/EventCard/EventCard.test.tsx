import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { EventCard } from "./EventCard";

const base = {
  name: "Sita and Ram Wedding",
  dateLabel: "12 Dec 2026",
  status: "open" as const,
  statusLabel: "Open",
  accentColor: "#C2410C",
  stats: [
    { label: "Uploads", value: "128" },
    { label: "Storage", value: "1.2 GB" },
  ],
  href: "/events/abc",
};

describe("EventCard", () => {
  it("is a single link to the event whose name includes the event name", () => {
    render(<EventCard {...base} />);
    const link = screen.getByRole("link", { name: /Sita and Ram Wedding/ });
    expect(link).toHaveAttribute("href", "/events/abc");
  });

  it("shows the date, the status label and each stat label with its value", () => {
    render(<EventCard {...base} />);
    expect(screen.getByText("12 Dec 2026")).toBeInTheDocument();
    expect(screen.getByText("Open")).toBeInTheDocument();
    expect(screen.getByText("Uploads")).toBeInTheDocument();
    expect(screen.getByText("128")).toBeInTheDocument();
    expect(screen.getByText("Storage")).toBeInTheDocument();
    expect(screen.getByText("1.2 GB")).toBeInTheDocument();
  });

  it("renders a decorative thumbnail with empty alt when thumbnailUrl is given", () => {
    const { container } = render(<EventCard {...base} thumbnailUrl="https://example.com/t.jpg" />);
    const img = container.querySelector("img");
    expect(img).not.toBeNull();
    expect(img).toHaveAttribute("src", "https://example.com/t.jpg");
    expect(img).toHaveAttribute("alt", "");
  });

  it("renders no image without thumbnailUrl", () => {
    const { container } = render(<EventCard {...base} />);
    expect(container.querySelector("img")).toBeNull();
  });

  it.each(["draft", "open", "closed", "expired"] as const)("exposes status %s as data-status on the card", (status) => {
    const { container } = render(<EventCard {...base} status={status} />);
    expect(container.querySelector(`[data-status="${status}"]`)).not.toBeNull();
  });
});
