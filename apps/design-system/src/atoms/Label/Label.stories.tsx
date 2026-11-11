import type { Meta, StoryObj } from "@storybook/react-vite";
import { Label } from "./Label";

const meta = { title: "Atoms/Label", component: Label, args: { children: "Event name" } } satisfies Meta<typeof Label>;
export default meta;
export const Default: StoryObj<typeof meta> = {};
