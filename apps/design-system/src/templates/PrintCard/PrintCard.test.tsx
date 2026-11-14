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

  it("defaults to the a6 paper", () => {
    const { container } = render(<PrintCard {...props} />);
    const sheets = container.querySelectorAll("[data-print-sheet]");
    expect(sheets).toHaveLength(1);
    expect(sheets[0]).toHaveAttribute("data-paper", "a6");
  });

  it.each(["4x6", "5x7", "a5"] as const)("prints on %s paper with the same content", (paper) => {
    const { container } = render(<PrintCard {...props} paper={paper} />);
    const sheets = container.querySelectorAll("[data-print-sheet]");
    expect(sheets).toHaveLength(1);
    expect(sheets[0]).toHaveAttribute("data-paper", paper);
    expect(screen.getAllByRole("img", { name: props.qrLabel })).toHaveLength(1);
    expect(screen.getByText(props.headline)).toBeInTheDocument();
    expect(screen.getByText(props.eventLine)).toBeInTheDocument();
    expect(screen.getByText(props.instruction)).toBeInTheDocument();
    expect(screen.getByText(props.shortUrl)).toBeInTheDocument();
  });

  it.each(["a4", "letter"] as const)(
    "prints one centred card with four crop marks on %s office paper",
    (paper) => {
      const { container } = render(<PrintCard {...props} paper={paper} />);
      const sheets = container.querySelectorAll("[data-print-sheet]");
      expect(sheets).toHaveLength(1);
      expect(sheets[0]).toHaveAttribute("data-paper", paper);
      expect(screen.getAllByRole("img", { name: props.qrLabel })).toHaveLength(1);
      expect(screen.getAllByText(props.headline)).toHaveLength(1);
      expect(screen.getAllByText(props.eventLine)).toHaveLength(1);
      expect(screen.getAllByText(props.instruction)).toHaveLength(1);
      expect(screen.getAllByText(props.shortUrl)).toHaveLength(1);
      const marks = container.querySelectorAll("[data-crop-mark]");
      expect(marks).toHaveLength(4);
      marks.forEach((mark) => expect(mark).toHaveAttribute("aria-hidden", "true"));
    },
  );

  it.each(["a6", "4x6", "5x7", "a5"] as const)("has no crop marks on %s card stock", (paper) => {
    const { container } = render(<PrintCard {...props} paper={paper} />);
    expect(container.querySelectorAll("[data-crop-mark]")).toHaveLength(0);
  });

  it("is exported from the design system index", () => {
    expect(designSystem.PrintCard).toBe(PrintCard);
  });
});
