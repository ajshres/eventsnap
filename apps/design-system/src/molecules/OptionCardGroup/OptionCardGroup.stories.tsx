import { useState } from "react";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { OptionCardGroup } from "./OptionCardGroup";

/** A radio group drawn as cards: a title and a description for each option. */
const meta = {
  title: "Molecules/OptionCardGroup",
  component: OptionCardGroup,
  args: {
    legend: "Layout",
    name: "layout",
    value: "card",
    onChange: () => {},
    options: [
      { value: "card", title: "Table card", description: "A6 or 4 x 6 in" },
      { value: "sign", title: "Welcome sign", description: "A4 or Letter" },
      { value: "stickers", title: "Stickers", description: "5 x 5 cm sheet" },
    ],
  },
  render: (args) => {
    const [value, setValue] = useState(args.value);
    return <OptionCardGroup {...args} value={value} onChange={setValue} />;
  },
} satisfies Meta<typeof OptionCardGroup>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const SecondSelected: Story = { args: { value: "sign" } };
