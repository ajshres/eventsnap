import type { Meta, StoryObj } from "@storybook/react-vite";
import { FilePicker } from "./FilePicker";

const meta = {
  title: "Molecules/FilePicker",
  component: FilePicker,
  args: { label: "Choose photos and videos", accept: "image/*,video/*", hint: "Up to 50 MB each", onFiles: () => {} },
} satisfies Meta<typeof FilePicker>;
export default meta;
type Story = StoryObj<typeof meta>;
export const Default: Story = {};
export const Camera: Story = { args: { label: "Take a photo", capture: "environment", multiple: false } };
export const Disabled: Story = { args: { disabled: true } };
