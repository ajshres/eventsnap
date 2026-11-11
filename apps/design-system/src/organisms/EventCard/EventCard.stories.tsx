import type { Meta, StoryObj } from "@storybook/react-vite";
import { EventCard } from "./EventCard";

const meta = {
  title: "Organisms/EventCard",
  component: EventCard,
  args: {
    name: "Aarav and Mina's Wedding",
    dateLabel: "14 Feb 2027",
    status: "open",
    statusLabel: "Open",
    accentColor: "#C2410C",
    stats: [
      { label: "photos", value: "128" },
      { label: "videos", value: "6" },
      { label: "storage", value: "1.2 of 5 GB" },
    ],
    href: "#",
  },
} satisfies Meta<typeof EventCard>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Open: Story = {};
export const Draft: Story = { args: { status: "draft", statusLabel: "Draft" } };
export const Closed: Story = { args: { status: "closed", statusLabel: "Closed" } };
export const Expired: Story = { args: { status: "expired", statusLabel: "Expired" } };
export const WithThumbnail: Story = { args: { thumbnailUrl: "https://picsum.photos/240/150" } };
