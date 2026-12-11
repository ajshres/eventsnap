import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { ActionMenu, type ActionMenuItem } from "./ActionMenu";

function makeItems(): ActionMenuItem[] {
  return [
    { id: "hide", label: "Hide", onSelect: vi.fn() },
    { id: "download", label: "Download all", onSelect: vi.fn() },
    { id: "delete", label: "Delete", onSelect: vi.fn(), tone: "danger" },
  ];
}

const trigger = () => screen.getByRole("button", { name: "Actions" });
const open = () => fireEvent.click(trigger());
const pressOnFocused = (key: string) => fireEvent.keyDown(document.activeElement as Element, { key });

describe("ActionMenu", () => {
  it("is closed by default: a trigger with aria-haspopup=menu and aria-expanded=false, and no menu", () => {
    render(<ActionMenu label="Actions" items={makeItems()} />);

    expect(trigger()).toHaveAttribute("aria-haspopup", "menu");
    expect(trigger()).toHaveAttribute("aria-expanded", "false");
    expect(screen.queryByRole("menu")).not.toBeInTheDocument();
  });

  it("the trigger shows an aria-hidden down-arrow svg and its accessible name is still the label", () => {
    render(<ActionMenu label="Actions" items={makeItems()} />);

    const svg = trigger().querySelector("svg");
    expect(svg).not.toBeNull();
    expect(svg).toHaveAttribute("aria-hidden", "true");
    expect(screen.getByRole("button", { name: "Actions" })).toBe(trigger());
  });

  it("opens a menu with one menuitem per item when the trigger is clicked", () => {
    render(<ActionMenu label="Actions" items={makeItems()} />);
    open();

    expect(trigger()).toHaveAttribute("aria-expanded", "true");
    const menu = screen.getByRole("menu");
    expect(menu).toBeInTheDocument();
    const items = screen.getAllByRole("menuitem");
    expect(items.map((i) => i.textContent)).toEqual(["Hide", "Download all", "Delete"]);
  });

  it("choosing an item calls its onSelect once and closes the menu", () => {
    const items = makeItems();
    render(<ActionMenu label="Actions" items={items} />);
    open();
    fireEvent.click(screen.getByRole("menuitem", { name: "Download all" }));

    expect(items[1].onSelect).toHaveBeenCalledTimes(1);
    expect(items[0].onSelect).not.toHaveBeenCalled();
    expect(screen.queryByRole("menu")).not.toBeInTheDocument();
    expect(trigger()).toHaveAttribute("aria-expanded", "false");
  });

  it("Escape closes the menu and returns focus to the trigger", () => {
    render(<ActionMenu label="Actions" items={makeItems()} />);
    open();
    pressOnFocused("Escape");

    expect(screen.queryByRole("menu")).not.toBeInTheDocument();
    expect(trigger()).toHaveFocus();
  });

  it("a click outside closes the menu", () => {
    render(
      <div>
        <ActionMenu label="Actions" items={makeItems()} />
        <p>elsewhere</p>
      </div>,
    );
    open();
    const outside = screen.getByText("elsewhere");
    fireEvent.mouseDown(outside);
    fireEvent.mouseUp(outside);
    fireEvent.click(outside);

    expect(screen.queryByRole("menu")).not.toBeInTheDocument();
  });

  it("ArrowDown on the focused trigger opens the menu with the first item focused", () => {
    render(<ActionMenu label="Actions" items={makeItems()} />);
    trigger().focus();
    fireEvent.keyDown(trigger(), { key: "ArrowDown" });

    expect(screen.getByRole("menu")).toBeInTheDocument();
    expect(screen.getByRole("menuitem", { name: "Hide" })).toHaveFocus();
  });

  it("ArrowDown and ArrowUp move focus between items and wrap at both ends", () => {
    render(<ActionMenu label="Actions" items={makeItems()} />);
    trigger().focus();
    fireEvent.keyDown(trigger(), { key: "ArrowDown" });

    pressOnFocused("ArrowDown");
    expect(screen.getByRole("menuitem", { name: "Download all" })).toHaveFocus();
    pressOnFocused("ArrowDown");
    expect(screen.getByRole("menuitem", { name: "Delete" })).toHaveFocus();
    pressOnFocused("ArrowDown");
    expect(screen.getByRole("menuitem", { name: "Hide" })).toHaveFocus();
    pressOnFocused("ArrowUp");
    expect(screen.getByRole("menuitem", { name: "Delete" })).toHaveFocus();
    pressOnFocused("ArrowUp");
    expect(screen.getByRole("menuitem", { name: "Download all" })).toHaveFocus();
  });

  it("Home and End jump to the first and last item", () => {
    render(<ActionMenu label="Actions" items={makeItems()} />);
    trigger().focus();
    fireEvent.keyDown(trigger(), { key: "ArrowDown" });

    pressOnFocused("End");
    expect(screen.getByRole("menuitem", { name: "Delete" })).toHaveFocus();
    pressOnFocused("Home");
    expect(screen.getByRole("menuitem", { name: "Hide" })).toHaveFocus();
  });

  it("a disabled item is aria-disabled and clicking it does not call onSelect", () => {
    const items = makeItems();
    items[0] = { ...items[0], disabled: true };
    render(<ActionMenu label="Actions" items={items} />);
    open();

    const hide = screen.getByRole("menuitem", { name: "Hide" });
    expect(hide).toHaveAttribute("aria-disabled", "true");
    fireEvent.click(hide);
    expect(items[0].onSelect).not.toHaveBeenCalled();
  });

  it("a disabled trigger does not open the menu", () => {
    render(<ActionMenu label="Actions" items={makeItems()} disabled />);
    open();

    expect(trigger()).toBeDisabled();
    expect(screen.queryByRole("menu")).not.toBeInTheDocument();
  });
});
