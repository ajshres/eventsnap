import type { Meta, StoryObj } from "@storybook/react-vite";
import { UploadRow } from "./UploadRow";

const meta = {
  title: "Molecules/UploadRow",
  component: UploadRow,
  args: { name: "IMG_0042.jpg", status: "queued", statusLabel: "Waiting", progress: 0, retryLabel: "Retry" },
} satisfies Meta<typeof UploadRow>;
export default meta;
type Story = StoryObj<typeof meta>;
export const Queued: Story = {};
export const Uploading: Story = { args: { status: "uploading", statusLabel: "Uploading", progress: 0.45 } };
export const Done: Story = { args: { status: "done", statusLabel: "Uploaded", progress: 1 } };
export const Failed: Story = {
  args: { status: "failed", statusLabel: "Failed", errorMessage: "Network lost", onRetry: () => {} },
};
export const FailedWithRemove: Story = {
  args: {
    status: "failed",
    statusLabel: "Failed",
    errorMessage: "Over the limit",
    onRetry: () => {},
    removeLabel: "Remove",
    onRemove: () => {},
  },
};
