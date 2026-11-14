import type { Meta, StoryObj } from "@storybook/react-vite";
import { PrintSign } from "./PrintSign";

const meta = {
  title: "Templates/PrintSign",
  component: PrintSign,
  parameters: { layout: "centered" },
  args: {
    qrValue: "https://eventsnap.example/e/K7M2Q9XD",
    qrLabel: "QR code for Aarav and Mina's wedding",
    headline: "Aarav and Mina",
    eventLine: "WELCOME TO THE WEDDING OF",
    instruction: "Share your photos and videos with us. Scan the code with your phone camera.",
    shortUrl: "eventsnap.example/e/K7M2Q9XD",
  },
} satisfies Meta<typeof PrintSign>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const Accent: Story = { args: { accentColor: "#B4432C" } };
export const Letter: Story = { args: { paper: "letter" } };
export const A3: Story = { args: { paper: "a3" } };
export const Tabloid: Story = { args: { paper: "tabloid" } };
