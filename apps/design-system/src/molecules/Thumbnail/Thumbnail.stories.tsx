import type { Meta, StoryObj } from "@storybook/react-vite";
import { Thumbnail } from "./Thumbnail";

const meta = {
  title: "Molecules/Thumbnail",
  component: Thumbnail,
  args: {
    src: "data:image/svg+xml;utf8,<svg xmlns='http://www.w3.org/2000/svg' width='200' height='200'><rect width='200' height='200' fill='%23DCEFEA'/></svg>",
    alt: "Cutting the cake",
    kind: "photo",
    selected: false,
    onSelectedChange: () => {},
    selectLabel: "Select Cutting the cake",
  },
  decorators: [(Story) => <div style={{ width: 160 }}><Story /></div>],
} satisfies Meta<typeof Thumbnail>;
export default meta;
type Story = StoryObj<typeof meta>;
export const Photo: Story = {};
export const Selected: Story = { args: { selected: true } };
export const Video: Story = { args: { kind: "video", durationLabel: "0:42" } };
export const Hidden: Story = { args: { hidden: true, hiddenLabel: "Hidden" } };
