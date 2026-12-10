import type { Meta, StoryObj } from "@storybook/react-vite";
import { Pagination } from "./Pagination";

const labels = { nav: "Accounts pages", previous: "Previous", next: "Next" };

const meta = {
  title: "Molecules/Pagination",
  component: Pagination,
  args: { page: 1, pageCount: 5, onPageChange: () => {}, labels: { ...labels, status: "Page 1 of 5" } },
} satisfies Meta<typeof Pagination>;
export default meta;
type Story = StoryObj<typeof meta>;
export const FirstPage: Story = {};
export const MiddlePage: Story = { args: { page: 3, labels: { ...labels, status: "Page 3 of 5" } } };
export const LastPage: Story = { args: { page: 5, labels: { ...labels, status: "Page 5 of 5" } } };
export const SinglePageRendersNothing: Story = { args: { page: 1, pageCount: 1, labels: { ...labels, status: "Page 1 of 1" } } };
