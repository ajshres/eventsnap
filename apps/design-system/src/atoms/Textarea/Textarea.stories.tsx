import type { Meta, StoryObj } from "@storybook/react-vite";
import { Textarea } from "./Textarea";

/** Textarea with a label, hint and error wired up. Pass maxLength to show a live counter. */
const meta = {
  title: "Atoms/Textarea",
  component: Textarea,
  args: { label: "Welcome message", maxLength: 280, defaultValue: "Share your best moments with us!", rows: 2 },
  decorators: [(S) => <div style={{ width: 326 }}><S /></div>],
} satisfies Meta<typeof Textarea>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = { args: { hint: "Shown to guests on arrival" } };
export const Empty: Story = { args: { defaultValue: "", placeholder: "Say hi to your guests" } };
export const Invalid: Story = { args: { error: "Message is too long" } };
export const CustomCounter: Story = {
  args: { counterLabel: (length, max) => `${length} of ${max} characters` },
};
