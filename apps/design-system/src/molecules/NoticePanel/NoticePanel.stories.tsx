import type { Meta, StoryObj } from "@storybook/react-vite";
import { Button } from "../../atoms/Button/Button";
import { NoticePanel } from "./NoticePanel";

/** Use for a state the user cannot act past on this screen. Pass an action only when there is a next step. */
const meta = {
  title: "Molecules/NoticePanel",
  component: NoticePanel,
  args: {
    tone: "warning",
    title: "You have shared all 20 photos",
    children: "That is the limit for each guest. Ask the host to raise it.",
  },
  decorators: [(S) => <div style={{ width: 326 }}><S /></div>],
} satisfies Meta<typeof NoticePanel>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Info: Story = { args: { tone: "info", title: "Uploads open on 16 Mar", children: "You can share photos from then." } };
export const Warning: Story = {};
export const Closed: Story = { args: { tone: "closed", title: "Uploads are closed", children: "Please ask the hosts if you still have photos to share." } };
export const WithAction: Story = {
  args: { action: <Button variant="outline">View my photos</Button> },
};
