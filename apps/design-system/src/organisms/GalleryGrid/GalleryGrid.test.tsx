import { fireEvent, render, screen, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { GalleryGrid } from "./GalleryGrid";

const items = [
  { id: "a", src: "/a.jpg", alt: "Photo A", kind: "photo" as const },
  { id: "b", src: "/b.jpg", alt: "Photo B", kind: "photo" as const },
  { id: "c", src: "/c.jpg", alt: "Video C", kind: "video" as const, durationLabel: "0:10" },
];

const labels = {
  filter: "Show",
  all: "All",
  photos: "Photos",
  videos: "Videos",
  empty: "Nothing to show yet",
  hidden: "Hidden",
  select: (item: { alt: string }) => `Select ${item.alt}`,
};

const base = {
  items,
  filter: "all" as const,
  onFilterChange: () => {},
  labels,
  selectedIds: new Set<string>(),
  onSelectedChange: () => {},
};

describe("GalleryGrid", () => {
  it("renders one list item per item", () => {
    render(<GalleryGrid {...base} />);
    expect(screen.getAllByRole("listitem")).toHaveLength(3);
  });

  it("shows only photos when the filter is photo", () => {
    render(<GalleryGrid {...base} filter="photo" />);
    const list = screen.getByRole("list");
    expect(within(list).getAllByRole("listitem")).toHaveLength(2);
    expect(screen.queryByRole("img", { name: "Video C" })).not.toBeInTheDocument();
  });

  it("calls onFilterChange with video when the filter select changes", () => {
    const onFilterChange = vi.fn();
    render(<GalleryGrid {...base} onFilterChange={onFilterChange} />);
    fireEvent.change(screen.getByLabelText("Show"), { target: { value: "video" } });
    expect(onFilterChange).toHaveBeenCalledWith("video");
  });

  it("shows the empty text when nothing matches the filter", () => {
    render(<GalleryGrid {...base} items={[items[0]]} filter="video" />);
    expect(screen.getByText("Nothing to show yet")).toBeInTheDocument();
    expect(screen.queryAllByRole("listitem")).toHaveLength(0);
  });

  it("checks the checkboxes of the selected ids only", () => {
    render(<GalleryGrid {...base} selectedIds={new Set(["b"])} />);
    expect(screen.getByRole("checkbox", { name: "Select Photo B" })).toBeChecked();
    expect(screen.getByRole("checkbox", { name: "Select Photo A" })).not.toBeChecked();
  });

  it("renders the actions slot", () => {
    render(<GalleryGrid {...base} actions={<button type="button">Download all</button>} />);
    expect(screen.getByRole("button", { name: "Download all" })).toBeInTheDocument();
  });

  it("shows the labels.hidden badge on hidden items only, and the checkbox still works", () => {
    const onSelectedChange = vi.fn();
    const withHidden = [{ ...items[0], hidden: true }, items[1], items[2]];
    render(
      <GalleryGrid
        {...base}
        items={withHidden}
        labels={{ ...labels, hidden: "Hidden" }}
        onSelectedChange={onSelectedChange}
      />,
    );
    expect(screen.getAllByText("Hidden")).toHaveLength(1);
    const cells = screen.getAllByRole("listitem");
    expect(within(cells[0]).getByText("Hidden")).toBeVisible();
    expect(within(cells[1]).queryByText("Hidden")).not.toBeInTheDocument();
    fireEvent.click(screen.getByRole("checkbox", { name: "Select Photo A" }));
    expect(onSelectedChange).toHaveBeenCalledWith("a", true);
  });
});
