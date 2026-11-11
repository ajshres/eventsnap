import { useState } from "react";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { ColorSwatchPicker } from "./ColorSwatchPicker";

/** Pick an accent colour from a short row of swatches. */
const meta = {
  title: "Molecules/ColorSwatchPicker",
  component: ColorSwatchPicker,
  args: {
    label: "Accent colour",
    value: "#0E6B5E",
    onChange: () => {},
    options: [
      { value: "#0E6B5E", label: "Teal" },
      { value: "#9A3412", label: "Rust" },
      { value: "#3F4F9E", label: "Indigo" },
    ],
  },
  render: (args) => {
    const [value, setValue] = useState(args.value);
    return <ColorSwatchPicker {...args} value={value} onChange={setValue} />;
  },
} satisfies Meta<typeof ColorSwatchPicker>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const SecondSelected: Story = { args: { value: "#9A3412" } };
