import { render, screen } from "@testing-library/react";
import { ProgressBar } from "./ProgressBar";

describe("ProgressBar", () => {
  it("exposes its clamped value to assistive tech", () => {
    render(<ProgressBar value={150} max={100} label="Upload" />);
    expect(screen.getByRole("progressbar", { name: "Upload" })).toHaveAttribute("aria-valuenow", "100");
  });

  it("does not accept className", () => {
    // @ts-expect-error className is not part of the public props
    render(<ProgressBar value={1} label="x" className="x" />);
  });
});
