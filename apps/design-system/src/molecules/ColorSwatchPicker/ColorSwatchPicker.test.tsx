import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { ColorSwatchPicker } from "./ColorSwatchPicker";

const options = [
  { value: "#0E6B5E", label: "Teal" },
  { value: "#9A3412", label: "Rust" },
  { value: "#3F4F9E", label: "Indigo" },
];

function setup(opts = options, value = "#0E6B5E") {
  const onChange = vi.fn();
  render(<ColorSwatchPicker label="Accent colour" options={opts} value={value} onChange={onChange} />);
  return onChange;
}

// The colour may sit on the radio itself or on its swatch inside it.
const colorOf = (radio: HTMLElement) =>
  (radio.hasAttribute("data-color") ? radio : radio.querySelector("[data-color]"))?.getAttribute("data-color") ?? null;

describe("ColorSwatchPicker", () => {
  it("is a radiogroup named by label with one radio per option, the value's radio checked", () => {
    setup();
    const group = screen.getByRole("radiogroup", { name: "Accent colour" });
    expect(group).toBeInTheDocument();
    expect(screen.getAllByRole("radio")).toHaveLength(3);
    expect(screen.getByRole("radio", { name: "Teal" })).toBeChecked();
    expect(screen.getByRole("radio", { name: "Rust" })).not.toBeChecked();
    expect(screen.getByRole("radio", { name: "Indigo" })).not.toBeChecked();
  });

  it("calls onChange with the option value when a swatch is clicked", () => {
    const onChange = setup();
    fireEvent.click(screen.getByRole("radio", { name: "Rust" }));
    expect(onChange).toHaveBeenCalledWith("#9A3412");
  });

  it("moves selection with ArrowRight and only the checked radio is tabbable", () => {
    const onChange = setup();
    expect(screen.getByRole("radio", { name: "Teal" })).toHaveAttribute("tabindex", "0");
    expect(screen.getByRole("radio", { name: "Rust" })).toHaveAttribute("tabindex", "-1");
    expect(screen.getByRole("radio", { name: "Indigo" })).toHaveAttribute("tabindex", "-1");
    fireEvent.keyDown(screen.getByRole("radio", { name: "Teal" }), { key: "ArrowRight" });
    expect(onChange).toHaveBeenCalledWith("#9A3412");
  });

  it("renders an invalid colour option without applying it as a colour", () => {
    setup([...options, { value: "red; background: url(x)", label: "Bad" }]);
    expect(screen.getByRole("radio", { name: "Bad" })).toBeInTheDocument();
    expect(colorOf(screen.getByRole("radio", { name: "Bad" }))).toBeNull();
    expect(colorOf(screen.getByRole("radio", { name: "Teal" }))).toBe("#0E6B5E");
    expect(colorOf(screen.getByRole("radio", { name: "Rust" }))).toBe("#9A3412");
  });
});
