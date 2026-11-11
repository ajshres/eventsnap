import type { Meta, StoryObj } from "@storybook/react-vite";
import { Badge } from "../Badge/Badge";
import { Stack } from "./Stack";

const meta = { title: "Atoms/Stack", component: Stack, args: { gap: "2" } } satisfies Meta<typeof Stack>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  render: (args) => (
    <Stack {...args}>
      <Badge>First</Badge>
      <Badge tone="success">Second</Badge>
      <Badge tone="warning">Third</Badge>
    </Stack>
  ),
};
export const Aligned: Story = {
  render: (args) => (
    <Stack {...args} align="center" gap="1">
      <Badge>Short</Badge>
      <Badge>A longer label</Badge>
    </Stack>
  ),
};
