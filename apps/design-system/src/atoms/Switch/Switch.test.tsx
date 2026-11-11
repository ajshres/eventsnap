import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { Switch } from "./Switch";

function setup(props: Partial<Parameters<typeof Switch>[0]> = {}) {
  const onChange = vi.fn();
  render(<Switch label="Guest gallery" checked={false} onChange={onChange} {...props} />);
  return { onChange, control: screen.getByRole("switch", { name: "Guest gallery" }) };
}

describe("Switch", () => {
  it("is a switch named by its label", () => {
    const { control } = setup();
    expect(control).toBeInTheDocument();
  });

  it("reflects checked in aria-checked", () => {
    const { control } = setup({ checked: true });
    expect(control).toHaveAttribute("aria-checked", "true");
  });

  it("is off when not checked", () => {
    const { control } = setup({ checked: false });
    expect(control).toHaveAttribute("aria-checked", "false");
  });

  it("turns on when clicked while off", () => {
    const { control, onChange } = setup({ checked: false });
    fireEvent.click(control);
    expect(onChange).toHaveBeenCalledWith(true);
  });

  it("turns off when clicked while on", () => {
    const { control, onChange } = setup({ checked: true });
    fireEvent.click(control);
    expect(onChange).toHaveBeenCalledWith(false);
  });

  it("toggles with the Space key", () => {
    const { control, onChange } = setup({ checked: false });
    control.focus();
    // A native button/checkbox activates Space on keyup; fire both so either implementation passes.
    fireEvent.keyDown(control, { key: " ", code: "Space" });
    fireEvent.keyUp(control, { key: " ", code: "Space" });
    expect(onChange).toHaveBeenCalledTimes(1);
    expect(onChange).toHaveBeenCalledWith(true);
  });

  it("shows the description", () => {
    setup({ description: "Guests can see each other's photos" });
    expect(screen.getByText("Guests can see each other's photos")).toBeInTheDocument();
  });

  it("does not call onChange when disabled", () => {
    const { control, onChange } = setup({ disabled: true });
    fireEvent.click(control);
    fireEvent.keyDown(control, { key: " ", code: "Space" });
    fireEvent.keyUp(control, { key: " ", code: "Space" });
    expect(onChange).not.toHaveBeenCalled();
  });
});
