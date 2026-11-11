import type { Meta, StoryObj } from "@storybook/react-vite";
import { Avatar } from "../../atoms/Avatar/Avatar";
import { Badge } from "../../atoms/Badge/Badge";
import { Button } from "../../atoms/Button/Button";
import { Card } from "../../atoms/Card/Card";
import { Heading } from "../../atoms/Heading/Heading";
import { Text } from "../../atoms/Text/Text";
import { Stat } from "../../molecules/Stat/Stat";
import { UsageMeter } from "../../molecules/UsageMeter/UsageMeter";
import { DesktopLayout } from "./DesktopLayout";

const meta = {
  title: "Templates/DesktopLayout",
  component: DesktopLayout,
  parameters: { layout: "fullscreen" },
} satisfies Meta<typeof DesktopLayout>;
export default meta;
type Story = StoryObj<typeof meta>;

/** The client dashboard (C2) built from the design system. */
export const Dashboard: Story = {
  args: {
    headerEnd: <><span>Signed in with Google</span><Avatar name="Sita" /></>,
    children: (
      <>
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "flex-end", gap: 24, flexWrap: "wrap" }}>
          <div style={{ display: "flex", flexDirection: "column", gap: 6 }}>
            <Heading level={1}>Your events</Heading>
            <Text size="sm" tone="muted">Each account can have up to 2 events.</Text>
          </div>
          <div style={{ display: "flex", gap: 20, alignItems: "center" }}>
            <UsageMeter used={1} limit={2} label="1 of 2 events used" />
            <Button size="lg">Create event</Button>
          </div>
        </div>
        <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fit, minmax(320px, 1fr))", gap: 24 }}>
          <Card>
            <div style={{ display: "flex", justifyContent: "space-between", gap: 12 }}>
              <div>
                <Heading level={2} size="h3">Aarav and Mina's Wedding</Heading>
                <Text size="sm" tone="muted">Wedding · 14 Feb 2027 · Kathmandu</Text>
              </div>
              <Badge tone="success">Open</Badge>
            </div>
            <div style={{ display: "grid", gridTemplateColumns: "repeat(3, 1fr)", gap: 12 }}>
              <Stat value={0} label="photos" />
              <Stat value={0} label="videos" />
              <Stat value="0 of 5 GB" label="storage" />
            </div>
            <div style={{ display: "flex", gap: 10 }}>
              <Button>Open event</Button>
              <Button variant="secondary">Print QR</Button>
            </div>
          </Card>
          <Card variant="dashed">
            <Text size="lg" weight="semibold">1 event left</Text>
            <Text size="sm" tone="muted">Add an engagement party, reception or any gathering.</Text>
            <Button variant="outline">Create event</Button>
          </Card>
        </div>
      </>
    ),
  },
};
