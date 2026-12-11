import type { Meta, StoryObj } from "@storybook/react-vite";
import { PageActionBar } from "./PageActionBar";

const meta = { title: "Organisms/PageActionBar", component: PageActionBar, parameters: { layout: "fullscreen" } } satisfies Meta<typeof PageActionBar>;
export default meta;
type Story = StoryObj<typeof meta>;

export const LongTitleWithActions: Story = {
  args: {
    title: "Anita and Ram's wedding reception, Saturday evening at the garden hall in Lalitpur",
    actions: (
      <>
        <button type="button">Settings</button>
        <button type="button">Print QR</button>
      </>
    ),
  },
};
export const TitleOnly: Story = { args: { title: "Anita & Ram wedding" } };
