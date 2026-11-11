import type { Meta, StoryObj } from "@storybook/react-vite";
import { Button } from "../Button/Button";
import { Heading } from "../Heading/Heading";
import { Text } from "../Text/Text";
import { Card } from "./Card";

const meta = {
  title: "Atoms/Card",
  component: Card,
  decorators: [(S) => <div style={{ width: 420 }}><S /></div>],
} satisfies Meta<typeof Card>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Solid: Story = {
  args: {
    children: (
      <>
        <Heading level={2} size="h3">Aarav and Mina's Wedding</Heading>
        <Text size="sm" tone="muted">Wedding · 14 Feb 2027 · Kathmandu</Text>
      </>
    ),
  },
};
/** An empty slot that invites an action, as on the dashboard. */
export const Dashed: Story = {
  args: {
    variant: "dashed",
    children: (
      <>
        <Text size="lg" weight="semibold">1 event left</Text>
        <Text size="sm" tone="muted">Add an engagement party, reception or any gathering.</Text>
        <Button variant="outline">Create event</Button>
      </>
    ),
  },
};
