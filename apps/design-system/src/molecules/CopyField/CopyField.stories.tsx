import type { Meta, StoryObj } from "@storybook/react-vite";
import { CopyField } from "./CopyField";

/** Use for a link or code the user will paste elsewhere. */
const meta = {
  title: "Molecules/CopyField",
  component: CopyField,
  args: {
    label: "Guest link",
    value: "https://eventsnap.example/e/K7M2Q9XD",
    copyLabel: "Copy link",
    copiedLabel: "Copied",
  },
  decorators: [(S) => <div style={{ width: 420 }}><S /></div>],
} satisfies Meta<typeof CopyField>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
