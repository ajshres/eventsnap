import type { Meta, StoryObj } from "@storybook/react-vite";
import { Input } from "./Input";

/** Use FormField for a labelled input. Input alone is for custom layouts that supply their own label. */
const meta = {
  title: "Atoms/Input",
  component: Input,
  args: { "aria-label": "Event name", placeholder: "Aarav and Mina's Wedding" },
  decorators: [(S) => <div style={{ width: 326 }}><S /></div>],
} satisfies Meta<typeof Input>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const Touch: Story = { args: { size: "touch", "aria-label": "PIN", placeholder: "••••" } };
export const Invalid: Story = { args: { invalid: true, defaultValue: "12" } };
export const Disabled: Story = { args: { disabled: true, defaultValue: "Locked" } };
