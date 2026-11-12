import { useState } from "react";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { Button } from "../../atoms/Button/Button";
import { GalleryGrid, type GalleryFilter, type GalleryItem } from "./GalleryGrid";

const img = (c: string) =>
  `data:image/svg+xml;utf8,<svg xmlns='http://www.w3.org/2000/svg' width='200' height='200'><rect width='200' height='200' fill='%23${c}'/></svg>`;
const colors = ["DCEFEA", "F3E6C4", "DDE1F5", "F3D9D2"];
const photos: GalleryItem[] = Array.from({ length: 12 }, (_, i) => ({
  id: `p${i}`,
  src: img(colors[i % 4]),
  alt: `Photo ${i + 1}`,
  kind: "photo",
}));
const mixed: GalleryItem[] = photos.map((p, i) => (i % 4 === 3 ? { ...p, kind: "video", durationLabel: "0:1" + (i % 10) } : p));
const withHidden: GalleryItem[] = mixed.map((p, i) => (i === 1 ? { ...p, hidden: true } : p));

const labels = {
  filter: "Show",
  all: "All",
  photos: "Photos",
  videos: "Videos",
  empty: "Nothing to show yet",
  select: (item: GalleryItem) => `Select ${item.alt}`,
  hidden: "Hidden",
};

const meta = {
  title: "Organisms/GalleryGrid",
  component: GalleryGrid,
  args: {
    items: photos,
    filter: "all",
    onFilterChange: () => {},
    labels,
    selectedIds: new Set<string>(),
    onSelectedChange: () => {},
    actions: <Button>Download all (ZIP)</Button>,
  },
  render: (args) => {
    const [filter, setFilter] = useState<GalleryFilter>(args.filter);
    const [ids, setIds] = useState(args.selectedIds);
    return (
      <GalleryGrid
        {...args}
        filter={filter}
        onFilterChange={setFilter}
        selectedIds={ids}
        onSelectedChange={(id, sel) => {
          const next = new Set(ids);
          if (sel) next.add(id);
          else next.delete(id);
          setIds(next);
        }}
      />
    );
  },
} satisfies Meta<typeof GalleryGrid>;
export default meta;
type Story = StoryObj<typeof meta>;
export const Photos: Story = {};
export const Mixed: Story = { args: { items: mixed } };
export const Selected: Story = { args: { items: mixed, selectedIds: new Set(["p1", "p3", "p5"]) } };
export const WithHidden: Story = { args: { items: withHidden } };
export const Empty: Story = { args: { items: [] } };
