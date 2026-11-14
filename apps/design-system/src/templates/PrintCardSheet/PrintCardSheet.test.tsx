import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import * as designSystem from "../../index";
import { PrintCardSheet } from "./PrintCardSheet";

const props = {
  qrValue: "https://eventsnap.app/e/ab12cd",
  qrLabel: "QR code for Asha and Ram's wedding",
  headline: "Share your photos",
  eventLine: "Asha and Ram, 14 March 2027",
  instruction: "Open your phone camera and point it here.",
  shortUrl: "eventsnap.app/e/ab12cd",
};

describe("PrintCardSheet", () => {
  it("is one print sheet", () => {
    const { container } = render(<PrintCardSheet {...props} />);
    expect(container.querySelectorAll("[data-print-sheet]")).toHaveLength(1);
  });

  it("shows four QR images named by qrLabel", () => {
    render(<PrintCardSheet {...props} />);
    expect(screen.getAllByRole("img", { name: props.qrLabel })).toHaveLength(4);
  });

  it("shows the headline, event line, instruction and short URL four times each", () => {
    render(<PrintCardSheet {...props} />);
    for (const text of [props.headline, props.eventLine, props.instruction, props.shortUrl]) {
      expect(screen.getAllByText(text)).toHaveLength(4);
    }
  });

  it.each([
    [undefined, "a4"],
    ["a4", "a4"],
    ["letter", "letter"],
  ] as const)("is one print sheet with data-paper for paper=%s", (paper, expected) => {
    const { container } = render(<PrintCardSheet {...props} paper={paper} />);
    const sheets = container.querySelectorAll("[data-print-sheet]");
    expect(sheets).toHaveLength(1);
    expect(sheets[0]).toHaveAttribute("data-paper", expected);
  });

  it.each(["a4", "letter"] as const)("has the same content on paper=%s", (paper) => {
    render(<PrintCardSheet {...props} paper={paper} />);
    expect(screen.getAllByRole("img", { name: props.qrLabel })).toHaveLength(4);
    for (const text of [props.headline, props.eventLine, props.instruction, props.shortUrl]) {
      expect(screen.getAllByText(text)).toHaveLength(4);
    }
  });

  it("is exported from the design system index", () => {
    expect(designSystem.PrintCardSheet).toBe(PrintCardSheet);
  });
});
