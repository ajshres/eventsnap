import type { Meta, StoryObj } from "@storybook/react-vite";
import { Stat } from "./Stat";

const meta = { title: "Molecules/Stat", component: Stat, args: { value: 128, label: "photos" } } satisfies Meta<typeof Stat>;
export default meta;
type Story = StoryObj<typeof meta>;
export const Default: Story = {};
export const Row: Story = {
  render: () => (
    <div style={{ display: "grid", gridTemplateColumns: "repeat(3, 120px)", gap: 12 }}>
      <Stat value={128} label="photos" />
      <Stat value={6} label="videos" />
      <Stat value="1.2 of 5 GB" label="storage" />
    </div>
  ),
};
