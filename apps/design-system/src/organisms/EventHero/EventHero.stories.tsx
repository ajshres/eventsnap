import type { Meta, StoryObj } from "@storybook/react-vite";
import { EventHero } from "./EventHero";

const meta = {
  title: "Organisms/EventHero",
  component: EventHero,
  args: {
    name: "Aarav and Mina",
    dateLabel: "14 Feb 2027",
    welcome: "Thank you for celebrating with us.",
    coverAlt: "A wedding venue at sunset",
    accentColor: "#C2410C",
  },
} satisfies Meta<typeof EventHero>;
export default meta;
type Story = StoryObj<typeof meta>;

export const WithCover: Story = { args: { coverUrl: "https://picsum.photos/780/600" } };
export const WithoutCover: Story = {};
export const NoWelcome: Story = { args: { welcome: undefined } };
export const InvalidAccent: Story = { args: { accentColor: "red" } };
