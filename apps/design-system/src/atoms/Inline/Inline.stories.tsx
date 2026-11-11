import type { Meta, StoryObj } from "@storybook/react-vite";
import { Badge } from "../Badge/Badge";
import { Inline } from "./Inline";

const meta = { title: "Atoms/Inline", component: Inline, args: { gap: "2" } } satisfies Meta<typeof Inline>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  render: (args) => (
    <Inline {...args}>
      <Badge>First</Badge>
      <Badge tone="success">Second</Badge>
      <Badge tone="warning">Third</Badge>
    </Inline>
  ),
};
export const Between: Story = {
  render: (args) => (
    <Inline {...args} justify="between" align="center">
      <Badge>Left</Badge>
      <Badge tone="danger">Right</Badge>
    </Inline>
  ),
};
