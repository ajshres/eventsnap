import type { Meta, StoryObj } from "@storybook/react-vite";
import { ConfirmDialog } from "./ConfirmDialog";

/** Use before an action that cannot be undone. Add confirmText to make the user type the event name first. */
const meta = {
  title: "Molecules/ConfirmDialog",
  component: ConfirmDialog,
  args: {
    open: true,
    title: "Regenerate the guest link?",
    body: "The old link and QR code stop working straight away.",
    confirmLabel: "Regenerate",
    cancelLabel: "Keep it",
    onConfirm: () => {},
    onCancel: () => {},
  },
} satisfies Meta<typeof ConfirmDialog>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Neutral: Story = {};
export const Danger: Story = { args: { tone: "danger", title: "Delete this event?", confirmLabel: "Delete event" } };
export const TypedConfirmation: Story = {
  args: {
    tone: "danger",
    title: "Delete this event?",
    body: "All photos and videos are deleted for good.",
    confirmLabel: "Delete event",
    confirmText: "Aarav and Mina's Wedding",
    confirmTextLabel: "Type the event name to confirm",
  },
};
