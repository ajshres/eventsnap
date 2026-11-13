import type { Meta, StoryObj } from "@storybook/react-vite";
import { Button } from "../../atoms/Button/Button";
import { Eyebrow } from "../../atoms/Eyebrow/Eyebrow";
import { Heading } from "../../atoms/Heading/Heading";
import { Text } from "../../atoms/Text/Text";
import { FormField } from "../../molecules/FormField/FormField";
import { PhoneLayout } from "./PhoneLayout";

const meta = {
  title: "Templates/PhoneLayout",
  component: PhoneLayout,
  parameters: { layout: "fullscreen" },
} satisfies Meta<typeof PhoneLayout>;
export default meta;
type Story = StoryObj<typeof meta>;

/** The guest PIN screen (G2) built from the design system. */
export const PinScreen: Story = {
  args: {
    children: (
      <>
        <div style={{ display: "flex", flexDirection: "column", gap: 8 }}>
          <Eyebrow>Priya's birthday</Eyebrow>
          <Heading level={1}>Enter the event PIN</Heading>
          <Text tone="body">The host gave this PIN to guests. Check the invitation or ask them.</Text>
        </div>
        <FormField label="PIN" size="touch" inputMode="numeric" error="That PIN is not right. 2 tries left." />
        <Button size="touch" block>Continue</Button>
        <div style={{ textAlign: "center" }}>
          <Text as="span" size="xs" tone="muted">
            After 5 wrong tries this device waits 15 minutes.
          </Text>
        </div>
      </>
    ),
  },
};
