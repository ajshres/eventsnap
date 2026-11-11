import { render, screen } from "@testing-library/react";
import QRCode from "qrcode";
import { describe, expect, it } from "vitest";
import { QrCode } from "./QrCode";

const value = "https://eventsnap.example/e/abc123";

describe("QrCode", () => {
  it("is an image named by label, with an error-correction-Q matrix and a 4-module quiet zone", () => {
    render(<QrCode value={value} label="Event QR code" />);
    const svg = screen.getByRole("img", { name: "Event QR code" });
    expect(svg.tagName.toLowerCase()).toBe("svg");
    const n = QRCode.create(value, { errorCorrectionLevel: "Q" }).modules.size + 8;
    expect(svg).toHaveAttribute("viewBox", `0 0 ${n} ${n}`);
  });

  it("draws black modules on a white background regardless of accentColor", () => {
    render(<QrCode value={value} label="Event QR code" accentColor="#e11d48" framed />);
    const svg = screen.getByRole("img", { name: "Event QR code" });
    expect(svg.querySelector('rect[fill="#fff"]')).not.toBeNull();
    expect(svg.querySelector('path[fill="#000"]')).not.toBeNull();
    expect(svg.innerHTML).not.toContain("#e11d48");
  });

  it("puts the accent on a frame outside the svg only when framed", () => {
    const { container, rerender } = render(
      <QrCode value={value} label="Event QR code" framed accentColor="#e11d48" />,
    );
    const svg = screen.getByRole("img", { name: "Event QR code" });
    const frame = container.querySelector('[data-accent="#e11d48"]');
    expect(frame).not.toBeNull();
    expect(svg.contains(frame)).toBe(false);
    expect(frame!.contains(svg)).toBe(true);

    rerender(<QrCode value={value} label="Event QR code" accentColor="#e11d48" />);
    expect(container.querySelector("[data-accent]")).toBeNull();
  });

  it("has no logo or image inside the code", () => {
    render(<QrCode value={value} label="Event QR code" framed accentColor="#e11d48" />);
    const svg = screen.getByRole("img", { name: "Event QR code" });
    expect(svg.querySelector("image")).toBeNull();
    expect(svg.querySelector("img")).toBeNull();
  });
});
