import type { Meta, StoryObj } from "@storybook/react-vite";
import { Eyebrow } from "./Eyebrow";

const meta = { title: "Atoms/Eyebrow", component: Eyebrow, args: { children: "Priya's birthday" } } satisfies Meta<typeof Eyebrow>;
export default meta;
export const Default: StoryObj<typeof meta> = {};
