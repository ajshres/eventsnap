import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { DesktopLayout } from "./DesktopLayout";

describe("DesktopLayout", () => {
  it("passes brandHref to the header so the EventSnap wordmark links there", () => {
    render(
      <DesktopLayout brandHref="/dashboard">
        <p>Content</p>
      </DesktopLayout>,
    );
    expect(screen.getByRole("link", { name: "EventSnap" })).toHaveAttribute("href", "/dashboard");
  });
});
