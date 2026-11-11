import { useState } from "react";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { PinInput } from "./PinInput";

/** Large numeric boxes for the event PIN. Typing advances, Backspace goes back, paste fills every box. */
const meta = {
  title: "Molecules/PinInput",
  component: PinInput,
  args: { label: "PIN", value: "", onChange: () => {}, digitLabel: (n, total) => `Digit ${n} of ${total}` },
  render: (args) => {
    const [value, setValue] = useState(args.value);
    return <PinInput {...args} value={value} onChange={setValue} />;
  },
} satisfies Meta<typeof PinInput>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const SixDigits: Story = { args: { length: 6 } };
export const Invalid: Story = { args: { value: "1234", error: "That PIN is not right. 2 tries left." } };
export const Disabled: Story = { args: { disabled: true } };
