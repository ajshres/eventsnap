import type { Meta, StoryObj } from "@storybook/react-vite";
import { ButtonLink } from "./ButtonLink";

const meta = {
  title: "Atoms/ButtonLink",
  component: ButtonLink,
  args: { to: "/events/new", children: "Create event" },
} satisfies Meta<typeof ButtonLink>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Primary: Story = {};
export const Secondary: Story = { args: { variant: "secondary", children: "Print QR" } };
export const Outline: Story = { args: { variant: "outline" } };
export const Danger: Story = { args: { variant: "danger", children: "Delete event" } };
export const External: Story = { args: { to: "https://example.com", children: "Open site" } };
export const Sizes: Story = {
  render: (args) => (
    <div style={{ display: "flex", gap: 12, alignItems: "center" }}>
      <ButtonLink {...args} size="md">md</ButtonLink>
      <ButtonLink {...args} size="lg">lg</ButtonLink>
      <ButtonLink {...args} size="touch">touch</ButtonLink>
    </div>
  ),
};
