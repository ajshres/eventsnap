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
export const AllVariants: Story = {
  render: () => (
    <div style={{ display: "flex", flexDirection: "column", gap: 8 }}>
      {(["display", "lg", "base", "sm", "xs"] as const).map((size) => (
        <Text key={size} size={size}>size {size}</Text>
      ))}
      {(["default", "body", "muted", "danger"] as const).map((tone) => (
        <Text key={tone} tone={tone}>tone {tone}</Text>
      ))}
      <div style={{ background: "var(--es-color-bg-brand)", padding: 8 }}>
        <Text tone="onBrand">tone onBrand</Text>
      </div>
      {(["sans", "display"] as const).map((family) => (
        <Text key={family} family={family}>family {family}</Text>
      ))}
      {(["regular", "medium", "semibold", "bold"] as const).map((weight) => (
        <Text key={weight} weight={weight}>weight {weight}</Text>
      ))}
    </div>
  ),
};
