import type { Meta, StoryObj } from "@storybook/react-vite";
import { Text } from "./Text";

const meta = {
  title: "Atoms/Text",
  component: Text,
  args: { children: "The host gave this PIN to guests. Check the invitation or ask them." },
  decorators: [(S) => <div style={{ maxWidth: 360 }}><S /></div>],
} satisfies Meta<typeof Text>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const Body: Story = { args: { tone: "body" } };
export const Muted: Story = { args: { tone: "muted", size: "sm" } };
export const Danger: Story = { args: { tone: "danger", size: "sm", children: "That PIN is not right. 2 tries left." } };
export const Sizes: Story = {
  render: () => (
    <div style={{ display: "flex", flexDirection: "column", gap: 8 }}>
      {(["lg", "base", "sm", "xs"] as const).map((size) => (
        <Text key={size} size={size}>{size}: Share your photos</Text>
      ))}
    </div>
  ),
};
