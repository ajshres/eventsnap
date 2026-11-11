import type { Meta, StoryObj } from "@storybook/react-vite";
import { QrCode } from "./QrCode";

/** Always black on white so phones can scan it. The accent only colours the frame. Never put a logo inside. */
const meta = {
  title: "Atoms/QrCode",
  component: QrCode,
  args: { value: "https://eventsnap.example/e/K7M2Q9XD", label: "Guest link QR code" },
  decorators: [(S) => <div style={{ width: 200 }}><S /></div>],
} satisfies Meta<typeof QrCode>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Plain: Story = {};
export const Framed: Story = { args: { framed: true, accentColor: "#0E6B5E" } };
