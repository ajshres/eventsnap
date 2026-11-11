import type { Meta, StoryObj } from "@storybook/react-vite";
import { SignInProviders } from "./SignInProviders";

const meta = {
  title: "Molecules/SignInProviders",
  component: SignInProviders,
  args: {
    providers: [
      { id: "google", label: "Continue with Google" },
      { id: "facebook", label: "Continue with Facebook" },
      { id: "microsoft", label: "Continue with Microsoft" },
    ],
    onSelect: () => {},
  },
} satisfies Meta<typeof SignInProviders>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const Disabled: Story = { args: { disabled: true } };
