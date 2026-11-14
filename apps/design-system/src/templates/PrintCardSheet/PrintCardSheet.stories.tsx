import type { Meta, StoryObj } from "@storybook/react-vite";
import { PrintCardSheet } from "./PrintCardSheet";

const meta = {
  title: "Templates/PrintCardSheet",
  component: PrintCardSheet,
  parameters: { layout: "centered" },
  args: {
    qrValue: "https://eventsnap.example/e/K7M2Q9XD",
    qrLabel: "QR code for Aarav and Mina's wedding",
    headline: "Scan to share your photos and videos",
    eventLine: "AARAV AND MINA · 14 FEB 2027",
    instruction: "Open your phone camera and point it here.",
    shortUrl: "eventsnap.example/e/K7M2Q9XD",
  },
} satisfies Meta<typeof PrintCardSheet>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const Accent: Story = { args: { accentColor: "#B4432C" } };
export const Letter: Story = { args: { paper: "letter" } };
