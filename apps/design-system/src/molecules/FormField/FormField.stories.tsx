import type { Meta, StoryObj } from "@storybook/react-vite";
import { FormField } from "./FormField";

const meta = {
  title: "Molecules/FormField",
  component: FormField,
  args: { label: "Event name", hint: "Guests see this on the upload page." },
  decorators: [(S) => <div style={{ width: 326 }}><S /></div>],
} satisfies Meta<typeof FormField>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
/** The error replaces the hint, marks the input invalid and is announced to screen readers. */
export const WithError: Story = {
  args: { label: "PIN", size: "touch", defaultValue: "1234", error: "That PIN is not right. 2 tries left.", hint: undefined },
};
