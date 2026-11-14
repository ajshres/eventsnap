import type { Meta, StoryObj } from "@storybook/react-vite";
import { Badge } from "../../atoms/Badge/Badge";
import { TextLink } from "../../atoms/TextLink/TextLink";
import { DataTable } from "./DataTable";

const meta = {
  title: "Organisms/DataTable",
  component: DataTable,
  args: {
    caption: "Accounts",
    emptyText: "No accounts yet",
    columns: [
      { key: "email", header: "Email" },
      { key: "plan", header: "Plan" },
      { key: "events", header: "Events", align: "end" },
      { key: "storage", header: "Storage (GB)", align: "end" },
      { key: "open", header: "Details" },
    ],
    rows: [
      {
        id: "1",
        cells: {
          email: "aarav@example.com",
          plan: <Badge tone="success">Pro</Badge>,
          events: "12",
          storage: "4.8",
          open: <TextLink href="#">View</TextLink>,
        },
      },
      {
        id: "2",
        cells: {
          email: "mina@example.com",
          plan: <Badge tone="neutral">Free</Badge>,
          events: "1",
          storage: "0.3",
          open: <TextLink href="#">View</TextLink>,
        },
      },
    ],
  },
} satisfies Meta<typeof DataTable>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Accounts: Story = {};
export const Empty: Story = { args: { rows: [] } };
