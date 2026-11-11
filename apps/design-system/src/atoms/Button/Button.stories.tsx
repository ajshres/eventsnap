import type { Meta, StoryObj } from "@storybook/react-vite";
import { fn } from "storybook/test";
import { Button } from "./Button";

const meta = {
  title: "Atoms/Button",
  component: Button,
  args: { children: "Create event", onClick: fn() },
} satisfies Meta<typeof Button>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Primary: Story = {};
export const Secondary: Story = { args: { variant: "secondary", children: "Print QR" } };
export const Outline: Story = { args: { variant: "outline" } };
export const Danger: Story = { args: { variant: "danger", children: "Retry" } };
export const Loading: Story = { args: { loading: true, children: "Uploading..." } };
export const Disabled: Story = { args: { disabled: true } };
/** Guest phone flow: 56px tall and full width. */
export const Touch: Story = {
  args: { size: "touch", block: true, children: "Continue" },
  decorators: [(S) => <div style={{ width: 326 }}><S /></div>],
};
export const Sizes: Story = {
  render: (args) => (
    <div style={{ display: "flex", gap: 12, alignItems: "center" }}>
      <Button {...args} size="md">md</Button>
      <Button {...args} size="lg">lg</Button>
      <Button {...args} size="touch">touch</Button>
    </div>
  ),
};
