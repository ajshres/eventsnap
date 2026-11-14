import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import * as pkg from "../../index";
import { OptionCardGroup } from "./OptionCardGroup";

const options = [
  { value: "card", title: "Table card", description: "A6 or 4 x 6 in" },
  { value: "sign", title: "Welcome sign", description: "A4 or Letter" },
  { value: "stickers", title: "Stickers", description: "5 x 5 cm sheet" },
];

function setup(value = "card") {
  const onChange = vi.fn();
  render(<OptionCardGroup legend="Layout" name="layout" options={options} value={value} onChange={onChange} />);
  return onChange;
}

describe("OptionCardGroup", () => {
  it("is a radio group named by legend", () => {
    setup();
    expect(screen.getByRole("radiogroup", { name: "Layout" })).toBeInTheDocument();
  });

  it("renders one radio per option, named by its title and described by its description", () => {
    setup();
    expect(screen.getAllByRole("radio")).toHaveLength(3);
    for (const o of options) {
      expect(screen.getByRole("radio", { name: o.title })).toHaveAccessibleDescription(o.description);
    }
  });

  it("checks only the option matching value", () => {
    setup("sign");
    expect(screen.getByRole("radio", { name: "Welcome sign" })).toBeChecked();
    expect(screen.getByRole("radio", { name: "Table card" })).not.toBeChecked();
    expect(screen.getByRole("radio", { name: "Stickers" })).not.toBeChecked();
  });

  it("calls onChange with the option value when another option is clicked", () => {
    const onChange = setup();
    fireEvent.click(screen.getByRole("radio", { name: "Stickers" }));
    expect(onChange).toHaveBeenCalledWith("stickers");
  });

  it("moves selection with arrow keys like a native radio group", () => {
    const onChange = setup();
    const checked = screen.getByRole("radio", { name: "Table card" });
    fireEvent.keyDown(checked, { key: "ArrowDown" });
    expect(onChange).toHaveBeenLastCalledWith("sign");
    fireEvent.keyDown(checked, { key: "ArrowRight" });
    expect(onChange).toHaveBeenLastCalledWith("sign");
    fireEvent.keyDown(checked, { key: "ArrowUp" });
    expect(onChange).toHaveBeenLastCalledWith("stickers");
  });

  it("is exported from the package index", () => {
    expect(pkg.OptionCardGroup).toBe(OptionCardGroup);
  });
});
