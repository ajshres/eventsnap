import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { AppHeader } from "./AppHeader";

describe("AppHeader", () => {
  it("makes the EventSnap wordmark a link to brandHref when given", () => {
    render(<AppHeader brandHref="/dashboard" />);
    expect(screen.getByRole("link", { name: "EventSnap" })).toHaveAttribute("href", "/dashboard");
  });

  it("shows the EventSnap wordmark as plain text, with no link, when brandHref is omitted", () => {
    render(<AppHeader />);
    expect(screen.getByText("EventSnap")).toBeInTheDocument();
    expect(screen.queryByRole("link")).not.toBeInTheDocument();
  });
});
