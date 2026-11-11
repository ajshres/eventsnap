import type { Meta, StoryObj } from "@storybook/react-vite";
import { EmptySlotCard } from "./EmptySlotCard";

const meta = {
  title: "Organisms/EmptySlotCard",
  component: EmptySlotCard,
  args: {
    title: "1 event left",
    description: "Add an engagement party, reception or any gathering. Deleting an event frees up its slot.",
    actionLabel: "Create event",
    href: "#",
  },
} satisfies Meta<typeof EmptySlotCard>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const Disabled: Story = { args: { disabled: true } };
