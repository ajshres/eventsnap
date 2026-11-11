import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { AllowanceCounter } from "./AllowanceCounter";

const format = (used: number, total: number, label: string) => `${total - used} of ${total} ${label} left`;

describe("AllowanceCounter", () => {
  it("renders one formatted entry per item", () => {
    render(
      <AllowanceCounter
        format={format}
        items={[
          { label: "photos", used: 8, total: 20 },
          { label: "videos", used: 1, total: 3 },
        ]}
      />,
    );
    expect(screen.getByText("12 of 20 photos left")).toBeInTheDocument();
    expect(screen.getByText("2 of 3 videos left")).toBeInTheDocument();
    expect(screen.getAllByRole("progressbar")).toHaveLength(2);
  });

  it("exposes a progressbar with value, max and the formatted text as its name", () => {
    render(<AllowanceCounter format={format} items={[{ label: "photos", used: 8, total: 20 }]} />);
    const bar = screen.getByRole("progressbar", { name: "12 of 20 photos left" });
    expect(bar).toHaveAttribute("aria-valuenow", "8");
    expect(bar).toHaveAttribute("aria-valuemax", "20");
  });

  it("marks an item that has used its whole allowance as full", () => {
    render(
      <AllowanceCounter
        format={format}
        items={[
          { label: "photos", used: 20, total: 20 },
          { label: "videos", used: 1, total: 3 },
        ]}
      />,
    );
    const full = screen.getByText("0 of 20 photos left").closest("[data-state]");
    expect(full).toHaveAttribute("data-state", "full");
    const notFull = screen.getByText("2 of 3 videos left").closest("[data-state]");
    expect(notFull?.getAttribute("data-state")).not.toBe("full");
  });

  it("treats used above total as full", () => {
    render(<AllowanceCounter format={format} items={[{ label: "photos", used: 25, total: 20 }]} />);
    expect(screen.getByText("-5 of 20 photos left").closest("[data-state]")).toHaveAttribute("data-state", "full");
  });
});
