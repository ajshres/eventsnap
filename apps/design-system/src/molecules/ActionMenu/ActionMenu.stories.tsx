import type { Meta, StoryObj } from "@storybook/react-vite";
import { ActionMenu } from "./ActionMenu";

/** A secondary button that opens a menu of actions, aligned to its end edge. */
const meta = {
  title: "Molecules/ActionMenu",
  component: ActionMenu,
  args: {
    label: "Actions",
    items: [
      { id: "hide", label: "Hide", onSelect: () => {} },
      { id: "download", label: "Download all", onSelect: () => {} },
    ],
  },
} satisfies Meta<typeof ActionMenu>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};

export const WithDanger: Story = {
  args: {
    items: [
      { id: "hide", label: "Hide", onSelect: () => {} },
      { id: "delete", label: "Delete", onSelect: () => {}, tone: "danger" },
    ],
  },
};

export const Disabled: Story = { args: { disabled: true } };
