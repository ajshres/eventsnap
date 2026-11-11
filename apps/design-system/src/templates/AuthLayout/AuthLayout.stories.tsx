import type { Meta, StoryObj } from "@storybook/react-vite";
import { Button } from "../../atoms/Button/Button";
import { Heading } from "../../atoms/Heading/Heading";
import { Text } from "../../atoms/Text/Text";
import { AuthLayout } from "./AuthLayout";

const meta = {
  title: "Templates/AuthLayout",
  component: AuthLayout,
  parameters: { layout: "fullscreen" },
  args: {
    brand: { wordmark: "EventSnap", tagline: "Every guest's photos and videos, in one place." },
    children: (
      <>
        <Heading level={1} size="h2">Sign in to manage your events</Heading>
        <Text tone="muted">Use the account you already have.</Text>
        <Button block>Continue with Google</Button>
      </>
    ),
  },
} satisfies Meta<typeof AuthLayout>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Desktop: Story = { globals: { viewport: { value: "desktop" } } };
export const Mobile: Story = { globals: { viewport: { value: "mobile1" } } };
