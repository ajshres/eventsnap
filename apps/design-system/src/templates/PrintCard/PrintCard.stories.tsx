import type { Meta, StoryObj } from "@storybook/react-vite";
import { PrintCard } from "./PrintCard";

const meta = {
  title: "Templates/PrintCard",
  component: PrintCard,
  parameters: { layout: "centered" },
  args: {
    qrValue: "https://eventsnap.example/e/K7M2Q9XD",
    qrLabel: "QR code for Aarav and Mina's wedding",
    headline: "Scan to share your photos and videos",
    eventLine: "AARAV AND MINA · 14 FEB 2027",
    instruction: "Open your phone camera and point it here.",
    shortUrl: "eventsnap.example/e/K7M2Q9XD",
  },
} satisfies Meta<typeof PrintCard>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const Accent: Story = { args: { accentColor: "#B4432C" } };
export const FourBySix: Story = { args: { paper: "4x6" } };
export const FiveBySeven: Story = { args: { paper: "5x7" } };
export const A5: Story = { args: { paper: "a5" } };
export const A4: Story = { args: { paper: "a4" } };
export const Letter: Story = { args: { paper: "letter" } };
