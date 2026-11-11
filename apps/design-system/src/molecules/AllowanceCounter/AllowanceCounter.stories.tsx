import type { Meta, StoryObj } from "@storybook/react-vite";
import { AllowanceCounter } from "./AllowanceCounter";

const format = (used: number, total: number, label: string) => `${total - used} of ${total} ${label} left`;

const meta = {
  title: "Molecules/AllowanceCounter",
  component: AllowanceCounter,
  args: {
    format,
    items: [
      { label: "photos", used: 8, total: 20 },
      { label: "videos", used: 1, total: 5 },
    ],
  },
} satisfies Meta<typeof AllowanceCounter>;
export default meta;
type Story = StoryObj<typeof meta>;
export const Default: Story = {};
export const Full: Story = {
  args: {
    items: [
      { label: "photos", used: 20, total: 20 },
      { label: "videos", used: 1, total: 5 },
    ],
  },
};
