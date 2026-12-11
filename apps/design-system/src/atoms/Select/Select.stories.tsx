import { useState } from "react";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { Select } from "./Select";

const options = [
  { value: "birthday", label: "Birthday" },
  { value: "wedding", label: "Wedding" },
  { value: "corporate", label: "Corporate" },
];

/** A labelled native dropdown with hint and error wired up. */
const meta = {
  title: "Atoms/Select",
  component: Select,
  args: { label: "Type", options, value: "birthday", onChange: () => {} },
  render: (args) => {
    const [value, setValue] = useState(args.value);
    return (
      <div style={{ width: 326 }}>
        <Select {...args} value={value} onChange={setValue} />
      </div>
    );
  },
} satisfies Meta<typeof Select>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = { args: { hint: "Pick the closest match" } };
export const Invalid: Story = { args: { error: "Choose an event type" } };
export const Disabled: Story = { args: { disabled: true } };
export const WithoutLabel: Story = { args: { label: undefined, "aria-label": "Type" } };
