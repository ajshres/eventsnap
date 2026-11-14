import type { Meta, StoryObj } from "@storybook/react-vite";
import { PrintPreview } from "./PrintPreview";

const Sheet = ({ width }: { width: number }) => (
  <div
    style={{
      width,
      height: width * 1.414,
      boxSizing: "border-box",
      border: "1px solid currentColor",
      display: "grid",
      placeItems: "center",
    }}
  >
    A4 sheet
  </div>
);

const meta = {
  title: "Molecules/PrintPreview",
  component: PrintPreview,
  args: { label: "Preview", children: <Sheet width={794} /> },
  decorators: [
    (Story) => (
      <div style={{ width: 400 }}>
        <Story />
      </div>
    ),
  ],
} satisfies Meta<typeof PrintPreview>;
export default meta;
type Story = StoryObj<typeof meta>;
export const WiderThanContainer: Story = {};
export const Narrow: Story = { args: { children: <Sheet width={300} /> } };
