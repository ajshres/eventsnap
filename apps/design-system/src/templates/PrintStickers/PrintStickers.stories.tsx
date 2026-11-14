import type { Meta, StoryObj } from "@storybook/react-vite";
import { PrintStickers } from "./PrintStickers";

const meta = {
  title: "Templates/PrintStickers",
  component: PrintStickers,
  parameters: { layout: "centered" },
  args: {
    qrValue: "https://eventsnap.example/e/K7M2Q9XD",
    qrLabel: "QR code for Aarav and Mina's wedding",
    headline: "Scan to share photos",
    shortUrl: "eventsnap.example/e/K7M2Q9XD",
  },
} satisfies Meta<typeof PrintStickers>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const Accent: Story = { args: { accentColor: "#B4432C" } };
export const Letter: Story = { args: { paper: "letter" } };
