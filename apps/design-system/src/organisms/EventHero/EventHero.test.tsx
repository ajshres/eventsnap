import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { EventHero } from "./EventHero";

const base = {
  name: "Sita and Ram Wedding",
  dateLabel: "12 Dec 2026",
  welcome: "Share your favourite moments with us!",
  coverAlt: "Sita and Ram at the ceremony",
  accentColor: "#C2410C",
};

describe("EventHero", () => {
  it("shows the event name as a level-1 heading, with the date and welcome text", () => {
    render(<EventHero {...base} />);
    expect(
      screen.getByRole("heading", { level: 1, name: "Sita and Ram Wedding" }),
    ).toBeInTheDocument();
    expect(screen.getByText("12 Dec 2026")).toBeInTheDocument();
    expect(screen.getByText("Share your favourite moments with us!")).toBeInTheDocument();
  });

  it("shows the cover image with its alt text when coverUrl is given", () => {
    render(<EventHero {...base} coverUrl="https://example.com/cover.jpg" />);
    const img = screen.getByRole("img", { name: "Sita and Ram at the ceremony" });
    expect(img).toHaveAttribute("src", "https://example.com/cover.jpg");
  });

  it("shows no image and exposes the accent colour when coverUrl is missing", () => {
    const { container } = render(<EventHero {...base} />);
    expect(screen.queryByRole("img")).not.toBeInTheDocument();
    expect(container.firstElementChild).toHaveAttribute("data-accent", "#C2410C");
  });

  it("renders no empty paragraph when welcome is missing", () => {
    const { container } = render(<EventHero {...base} welcome={undefined} />);
    expect(container.querySelector("p:empty")).toBeNull();
    expect(screen.queryByText(base.welcome)).not.toBeInTheDocument();
    expect(container.querySelectorAll("p")).toHaveLength(1);
  });

  it("ignores an accent colour that is not #RRGGBB and falls back", () => {
    const { container } = render(
      <EventHero {...base} accentColor="red;background:url(x)" />,
    );
    const root = container.firstElementChild as HTMLElement;
    expect(root).not.toHaveAttribute("data-accent");
    expect(root.getAttribute("style") ?? "").not.toContain("url(x)");
    expect(screen.getByRole("heading", { level: 1 })).toBeInTheDocument();
  });
});
