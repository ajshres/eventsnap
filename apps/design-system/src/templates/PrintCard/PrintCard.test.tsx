import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import * as designSystem from "../../index";
import { PrintCard } from "./PrintCard";

const props = {
  qrValue: "https://eventsnap.app/e/ab12cd",
  qrLabel: "QR code for Asha and Ram's wedding",
  headline: "Share your photos",
  eventLine: "Asha and Ram, 14 March 2027",
  instruction: "Open your phone camera and point it here.",
  shortUrl: "eventsnap.app/e/ab12cd",
};

describe("PrintCard", () => {
  it("shows the headline, event line, instruction and short URL", () => {
    render(<PrintCard {...props} />);
    expect(screen.getByText(props.headline)).toBeInTheDocument();
    expect(screen.getByText(props.eventLine)).toBeInTheDocument();
    expect(screen.getByText(props.instruction)).toBeInTheDocument();
    expect(screen.getByText(props.shortUrl)).toBeInTheDocument();
  });

  it("shows the QR as an image named by qrLabel", () => {
    render(<PrintCard {...props} />);
    expect(screen.getByRole("img", { name: props.qrLabel })).toBeInTheDocument();
  });

  it("is one print sheet", () => {
    const { container } = render(<PrintCard {...props} />);
    expect(container.querySelectorAll("[data-print-sheet]")).toHaveLength(1);
  });

  it("is exported from the design system index", () => {
    expect(designSystem.PrintCard).toBe(PrintCard);
  });
});
