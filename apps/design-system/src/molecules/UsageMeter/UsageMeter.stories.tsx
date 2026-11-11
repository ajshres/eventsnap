import type { Meta, StoryObj } from "@storybook/react-vite";
import { UsageMeter } from "./UsageMeter";

const meta = { title: "Molecules/UsageMeter", component: UsageMeter, args: { used: 1, limit: 2, label: "1 of 2 events used" } } satisfies Meta<typeof UsageMeter>;
export default meta;
type Story = StoryObj<typeof meta>;
export const Default: Story = {};
export const Full: Story = { args: { used: 2 } };
