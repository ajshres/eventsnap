import { fireEvent, render, screen, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { Pagination } from "./Pagination";

const labels = { nav: "Accounts pages", previous: "Previous", next: "Next", status: "Page 1 of 5" };

describe("Pagination", () => {
  it("shows Previous, the status text and Next in a named navigation; Previous is disabled on page 1 and Next moves to page 2", () => {
    const onPageChange = vi.fn();
    render(<Pagination page={1} pageCount={5} onPageChange={onPageChange} labels={labels} />);

    const nav = screen.getByRole("navigation", { name: "Accounts pages" });
    expect(within(nav).getByText("Page 1 of 5")).toBeInTheDocument();
    expect(within(nav).getByRole("button", { name: "Previous" })).toBeDisabled();
    const next = within(nav).getByRole("button", { name: "Next" });
    expect(next).toBeEnabled();

    fireEvent.click(next);
    expect(onPageChange).toHaveBeenCalledTimes(1);
    expect(onPageChange).toHaveBeenCalledWith(2);
  });

  it("on the last page Next is disabled and Previous goes back one page", () => {
    const onPageChange = vi.fn();
    render(<Pagination page={5} pageCount={5} onPageChange={onPageChange} labels={{ ...labels, status: "Page 5 of 5" }} />);

    expect(screen.getByRole("button", { name: "Next" })).toBeDisabled();
    const previous = screen.getByRole("button", { name: "Previous" });
    expect(previous).toBeEnabled();

    fireEvent.click(previous);
    expect(onPageChange).toHaveBeenCalledTimes(1);
    expect(onPageChange).toHaveBeenCalledWith(4);
  });

  it("on a middle page both buttons are enabled and each moves one page", () => {
    const onPageChange = vi.fn();
    render(<Pagination page={3} pageCount={5} onPageChange={onPageChange} labels={{ ...labels, status: "Page 3 of 5" }} />);

    const previous = screen.getByRole("button", { name: "Previous" });
    const next = screen.getByRole("button", { name: "Next" });
    expect(previous).toBeEnabled();
    expect(next).toBeEnabled();

    fireEvent.click(previous);
    expect(onPageChange).toHaveBeenLastCalledWith(2);
    fireEvent.click(next);
    expect(onPageChange).toHaveBeenLastCalledWith(4);
  });

  it.each([1, 0])("renders nothing when pageCount is %i", (pageCount) => {
    const { container } = render(<Pagination page={1} pageCount={pageCount} onPageChange={vi.fn()} labels={labels} />);
    expect(container).toBeEmptyDOMElement();
  });

  it("announces the status text politely", () => {
    render(<Pagination page={2} pageCount={5} onPageChange={vi.fn()} labels={{ ...labels, status: "Page 2 of 5" }} />);
    expect(screen.getByText("Page 2 of 5")).toHaveAttribute("aria-live", "polite");
  });
});
