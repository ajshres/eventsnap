import type { Meta, StoryObj } from "@storybook/react-vite";
import { AllowanceCounter } from "./AllowanceCounter";

const meta = {
  title: "Molecules/AllowanceCounter",
  component: AllowanceCounter,
  args: {
    items: [
      { id: "photos", primary: "8 left", secondary: "of 20 photos", used: 12, total: 20 },
      { id: "videos", primary: "3 left", secondary: "of 5 videos", used: 2, total: 5 },
    ],
  },
} satisfies Meta<typeof AllowanceCounter>;
export default meta;
type Story = StoryObj<typeof meta>;
export const Default: Story = {};
export const Full: Story = {
  args: {
    items: [
      { id: "photos", primary: "0 left", secondary: "of 20 photos", used: 20, total: 20 },
      { id: "videos", primary: "3 left", secondary: "of 5 videos", used: 2, total: 5 },
    ],
  },
};
