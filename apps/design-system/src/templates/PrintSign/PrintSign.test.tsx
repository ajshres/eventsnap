import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import * as designSystem from "../../index";
import { PrintSign } from "./PrintSign";

const props = {
  qrValue: "https://eventsnap.app/e/ab12cd",
  qrLabel: "QR code for Asha and Ram's wedding",
  headline: "Share your photos",
  eventLine: "Asha and Ram, 14 March 2027",
  instruction: "Open your phone camera and point it here.",
  shortUrl: "eventsnap.app/e/ab12cd",
};

describe("PrintSign", () => {
  it("shows the headline, event line, instruction and short URL", () => {
    render(<PrintSign {...props} />);
    expect(screen.getByText(props.headline)).toBeInTheDocument();
    expect(screen.getByText(props.eventLine)).toBeInTheDocument();
    expect(screen.getByText(props.instruction)).toBeInTheDocument();
    expect(screen.getByText(props.shortUrl)).toBeInTheDocument();
  });

  it("shows the QR as an image named by qrLabel", () => {
    render(<PrintSign {...props} />);
    expect(screen.getByRole("img", { name: props.qrLabel })).toBeInTheDocument();
  });

  it("is one print sheet (A4)", () => {
    const { container } = render(<PrintSign {...props} />);
    expect(container.querySelectorAll("[data-print-sheet]")).toHaveLength(1);
  });

  it.each([
    [undefined, "a4"],
    ["a4", "a4"],
    ["letter", "letter"],
    ["a3", "a3"],
    ["tabloid", "tabloid"],
  ] as const)("is one print sheet with data-paper for paper=%s", (paper, expected) => {
    const { container } = render(<PrintSign {...props} paper={paper} />);
    const sheets = container.querySelectorAll("[data-print-sheet]");
    expect(sheets).toHaveLength(1);
    expect(sheets[0]).toHaveAttribute("data-paper", expected);
  });

  it.each(["a4", "letter", "a3", "tabloid"] as const)("has the same content on paper=%s", (paper) => {
    render(<PrintSign {...props} paper={paper} />);
    expect(screen.getAllByRole("img", { name: props.qrLabel })).toHaveLength(1);
    for (const text of [props.headline, props.eventLine, props.instruction, props.shortUrl]) {
      expect(screen.getAllByText(text)).toHaveLength(1);
    }
  });

  it("is exported from the design system index", () => {
    expect(designSystem.PrintSign).toBe(PrintSign);
  });
});
