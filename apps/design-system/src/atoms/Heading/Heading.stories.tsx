import type { Meta, StoryObj } from "@storybook/react-vite";
import { Heading } from "./Heading";

const meta = {
  title: "Atoms/Heading",
  component: Heading,
  args: { level: 1, children: "Enter the event PIN" },
  argTypes: { size: { control: "select", options: [undefined, "display", "h1", "h2", "h3", "h4", "h5", "h6"] } },
} satisfies Meta<typeof Heading>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};

/** Each level uses its typography role from the type scale (see Foundations/Typography). */
export const AllLevels: Story = {
  render: () => (
    <div style={{ display: "flex", flexDirection: "column", gap: 12 }}>
      {([1, 2, 3, 4, 5, 6] as const).map((level) => (
        <Heading key={level} level={level}>Heading {level}: Priya's birthday</Heading>
      ))}
    </div>
  ),
};

/** level sets document structure; size sets the look. Here an h2 looks like display text. */
export const LevelVersusSize: Story = { args: { level: 2, size: "display", children: "Thank you!" } };
