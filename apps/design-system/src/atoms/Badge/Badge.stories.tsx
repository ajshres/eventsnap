import type { Meta, StoryObj } from "@storybook/react-vite";
import { Badge } from "./Badge";

const meta = { title: "Atoms/Badge", component: Badge, args: { children: "Open" } } satisfies Meta<typeof Badge>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Success: Story = { args: { tone: "success" } };
export const Tones: Story = {
  render: () => (
    <div style={{ display: "flex", gap: 8 }}>
      <Badge tone="success">Open</Badge>
      <Badge tone="neutral">Closed</Badge>
      <Badge tone="warning">Almost full</Badge>
      <Badge tone="danger">Failed</Badge>
    </div>
  ),
};
