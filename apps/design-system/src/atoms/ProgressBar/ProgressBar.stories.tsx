import type { Meta, StoryObj } from "@storybook/react-vite";
import { ProgressBar } from "./ProgressBar";

const meta = {
  title: "Atoms/ProgressBar",
  component: ProgressBar,
  args: { value: 40, max: 100, label: "Uploading IMG_2041.jpg" },
  argTypes: { value: { control: { type: "range", min: 0, max: 100 } } },
  decorators: [(S) => <div style={{ width: 300 }}><S /></div>],
} satisfies Meta<typeof ProgressBar>;
export default meta;
type Story = StoryObj<typeof meta>;
export const Default: Story = {};
export const Small: Story = { args: { size: "sm" } };
export const Complete: Story = { args: { value: 100 } };
