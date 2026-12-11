import type { Meta, StoryObj } from "@storybook/react-vite";
import { Avatar } from "../../atoms/Avatar/Avatar";
import { AppHeader } from "./AppHeader";

const meta = { title: "Organisms/AppHeader", component: AppHeader, parameters: { layout: "fullscreen" } } satisfies Meta<typeof AppHeader>;
export default meta;
type Story = StoryObj<typeof meta>;

export const SignedIn: Story = {
  args: { end: <><span>Signed in with Google</span><Avatar name="Sita" /></> },
};
export const Bare: Story = {};
export const LinkedBrand: Story = {
  args: { brandHref: "/dashboard", end: <span>Signed in with Google</span> },
};
