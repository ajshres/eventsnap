import { useState } from "react";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { Switch } from "./Switch";

/** An on/off switch with an optional description. */
const meta = {
  title: "Atoms/Switch",
  component: Switch,
  args: { label: "Guest gallery", description: "Guests can see each other's photos", checked: false, onChange: () => {} },
  render: (args) => {
    const [checked, setChecked] = useState(args.checked);
    return (
      <div style={{ width: 326 }}>
        <Switch {...args} checked={checked} onChange={setChecked} />
      </div>
    );
  },
} satisfies Meta<typeof Switch>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Off: Story = {};
export const On: Story = { args: { checked: true } };
export const Disabled: Story = { args: { disabled: true } };
