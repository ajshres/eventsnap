import type { Meta, StoryObj } from "@storybook/react-vite";
import { TextLink } from "./TextLink";

/** A brand-coloured link. Use `nav` for header-style links. */
const meta = {
  title: "Atoms/TextLink",
  component: TextLink,
  args: { href: "#", children: "Account" },
} satisfies Meta<typeof TextLink>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Inline: Story = {};
export const Nav: Story = { args: { variant: "nav" } };
