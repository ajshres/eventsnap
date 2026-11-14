import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import * as designSystem from "../../index";
import { PrintStickers } from "./PrintStickers";

const props = {
  qrValue: "https://eventsnap.app/e/ab12cd",
  qrLabel: "QR code for Asha and Ram's wedding",
  headline: "Scan to share photos",
  shortUrl: "eventsnap.app/e/ab12cd",
};

// A4 is 210 x 297 mm; 5 cm stickers fit floor(210/50) = 4 across and
// floor(297/50) = 5 down, so one sheet holds 4 x 5 = 20 stickers.
// (The mockup's 3 x 2 grid is a scaled-down preview, not the print layout.)
const STICKERS_PER_SHEET = 20;

describe("PrintStickers", () => {
  it("is one print sheet", () => {
    const { container } = render(<PrintStickers {...props} />);
    expect(container.querySelectorAll("[data-print-sheet]")).toHaveLength(1);
  });

  it("fills the A4 sheet with 20 stickers, each with a QR named by qrLabel", () => {
    render(<PrintStickers {...props} />);
    expect(screen.getAllByRole("img", { name: props.qrLabel })).toHaveLength(STICKERS_PER_SHEET);
  });

  it("shows the headline and short URL on every sticker", () => {
    render(<PrintStickers {...props} />);
    expect(screen.getAllByText(props.headline)).toHaveLength(STICKERS_PER_SHEET);
    expect(screen.getAllByText(props.shortUrl)).toHaveLength(STICKERS_PER_SHEET);
  });

  it("is exported from the design system index", () => {
    expect(designSystem.PrintStickers).toBe(PrintStickers);
  });
});
