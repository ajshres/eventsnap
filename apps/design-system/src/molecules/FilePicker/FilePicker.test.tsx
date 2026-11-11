import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { FilePicker } from "./FilePicker";

function getInput(container: HTMLElement) {
  return container.querySelector('input[type="file"]') as HTMLInputElement;
}

describe("FilePicker", () => {
  it("renders a button named by its label", () => {
    render(<FilePicker label="Choose photos" accept="image/*,video/*" onFiles={() => {}} />);
    expect(screen.getByRole("button", { name: "Choose photos" })).toBeInTheDocument();
  });

  it("shows the hint", () => {
    render(<FilePicker label="Choose photos" accept="image/*" hint="Up to 50 MB each" onFiles={() => {}} />);
    expect(screen.getByText("Up to 50 MB each")).toBeInTheDocument();
  });

  it("passes accept, multiple and capture to the file input", () => {
    const { container } = render(
      <FilePicker label="Take photo" accept="image/*,video/*" capture="environment" onFiles={() => {}} />,
    );
    const input = getInput(container);
    expect(input).toHaveAttribute("accept", "image/*,video/*");
    expect(input).toHaveAttribute("capture", "environment");
    expect(input.multiple).toBe(true);
  });

  it("allows only one file when multiple is false", () => {
    const { container } = render(<FilePicker label="Pick" accept="image/*" multiple={false} onFiles={() => {}} />);
    expect(getInput(container).multiple).toBe(false);
  });

  it("opens the file input when the button is clicked", () => {
    const { container } = render(<FilePicker label="Pick" accept="image/*" onFiles={() => {}} />);
    const click = vi.spyOn(getInput(container), "click");
    fireEvent.click(screen.getByRole("button", { name: "Pick" }));
    expect(click).toHaveBeenCalled();
  });

  it("calls onFiles with the chosen files as an array", () => {
    const onFiles = vi.fn();
    const { container } = render(<FilePicker label="Pick" accept="image/*" onFiles={onFiles} />);
    const a = new File(["a"], "a.jpg", { type: "image/jpeg" });
    const b = new File(["b"], "b.jpg", { type: "image/jpeg" });
    fireEvent.change(getInput(container), { target: { files: [a, b] } });
    expect(onFiles).toHaveBeenCalledTimes(1);
    const arg = onFiles.mock.calls[0][0];
    expect(Array.isArray(arg)).toBe(true);
    expect(arg).toEqual([a, b]);
  });

  it("disables the control and does not call onFiles when disabled", () => {
    const onFiles = vi.fn();
    const { container } = render(<FilePicker label="Pick" accept="image/*" disabled onFiles={onFiles} />);
    expect(screen.getByRole("button", { name: "Pick" })).toBeDisabled();
    expect(getInput(container)).toBeDisabled();
    fireEvent.click(screen.getByRole("button", { name: "Pick" }));
    expect(onFiles).not.toHaveBeenCalled();
  });
});
