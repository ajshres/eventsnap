import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { UsageMeter } from "./UsageMeter";

describe("UsageMeter", () => {
  it("shows the label as visible text", () => {
    render(<UsageMeter used={1} limit={2} label="1 of 2 events used" />);
    expect(screen.getAllByText("1 of 2 events used").length).toBeGreaterThan(0);
  });

  it("exposes the usage on the progressbar from 0 to limit", () => {
    render(<UsageMeter used={1} limit={2} label="1 of 2 events used" />);
    const bar = screen.getByRole("progressbar");
    expect(bar).toHaveAttribute("aria-valuenow", "1");
    expect(bar).toHaveAttribute("aria-valuemin", "0");
    expect(bar).toHaveAttribute("aria-valuemax", "2");
  });

  it("shows no English 'of … used' text when the label is Nepali", () => {
    const { container } = render(<UsageMeter used={1} limit={2} label="२ मध्ये १ कार्यक्रम प्रयोग भयो" />);
    expect(screen.getAllByText("२ मध्ये १ कार्यक्रम प्रयोग भयो").length).toBeGreaterThan(0);
    expect(container.textContent).not.toMatch(/\bof\b.*\bused\b/);
  });
});
