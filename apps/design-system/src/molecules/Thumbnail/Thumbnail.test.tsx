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

  it("renders a lazy, async-decoded img for a photo", () => {
    const { container } = render(<Thumbnail {...base} />);
    const img = container.querySelector("img");
    expect(img).not.toBeNull();
    expect(img).toHaveAttribute("src", "/p/1.jpg");
    expect(img).toHaveAttribute("loading", "lazy");
    expect(img).toHaveAttribute("decoding", "async");
  });

  it("renders no img for a video, so its src is never loaded, and keeps badge and checkbox", () => {
    const { container } = render(<Thumbnail {...base} kind="video" src="/p/1.mp4" durationLabel="0:42" />);
    expect(container.querySelector("img")).toBeNull();
    expect(screen.queryByRole("img")).not.toBeInTheDocument();
    expect(screen.getByText("0:42")).toBeInTheDocument();
    expect(screen.getByRole("checkbox", { name: "Select Cutting the cake" })).toBeInTheDocument();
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

  it("shows a visible hiddenLabel badge and marks the tile dimmed when hidden", () => {
    const { container } = render(<Thumbnail {...base} hidden hiddenLabel="Hidden" />);
    expect(screen.getByText("Hidden")).toBeVisible();
    expect(container.querySelector('[data-hidden="true"]')).not.toBeNull();
  });

  it("shows no badge and no dimmed mark when not hidden", () => {
    const { container } = render(<Thumbnail {...base} hiddenLabel="Hidden" />);
    expect(screen.queryByText("Hidden")).not.toBeInTheDocument();
    expect(container.querySelector("[data-hidden]")).toBeNull();
  });

  it("exposes the hidden badge text to screen readers as part of the tile", () => {
    render(<Thumbnail {...base} hidden hiddenLabel="Hidden" />);
    expect(screen.getByText("Hidden")).not.toHaveAttribute("aria-hidden", "true");
    expect(screen.getByText("Hidden").closest("[aria-hidden='true']")).toBeNull();
  });
});
