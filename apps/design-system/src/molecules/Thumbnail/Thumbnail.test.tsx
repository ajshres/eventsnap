import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { Thumbnail } from "./Thumbnail";

const base = {
  src: "/p/1.jpg",
  alt: "Cutting the cake",
  kind: "photo" as const,
  selected: false,
  onSelectedChange: () => {},
  selectLabel: "Select Cutting the cake",
};

describe("Thumbnail", () => {
  it("shows the image with its alt text", () => {
    render(<Thumbnail {...base} />);
    expect(screen.getByRole("img", { name: "Cutting the cake" })).toHaveAttribute("src", "/p/1.jpg");
  });

  it("has a checkbox named by selectLabel that is unchecked when not selected", () => {
    render(<Thumbnail {...base} />);
    expect(screen.getByRole("checkbox", { name: "Select Cutting the cake" })).not.toBeChecked();
  });

  it("has a checked checkbox when selected", () => {
    render(<Thumbnail {...base} selected />);
    expect(screen.getByRole("checkbox", { name: "Select Cutting the cake" })).toBeChecked();
  });

  it("calls onSelectedChange with the opposite of selected when clicked", () => {
    const onSelectedChange = vi.fn();
    render(<Thumbnail {...base} selected onSelectedChange={onSelectedChange} />);
    fireEvent.click(screen.getByRole("checkbox", { name: "Select Cutting the cake" }));
    expect(onSelectedChange).toHaveBeenCalledWith(false);
  });

  it("shows the duration label for a video", () => {
    render(<Thumbnail {...base} kind="video" durationLabel="0:42" />);
    expect(screen.getByText("0:42")).toBeInTheDocument();
  });
});
