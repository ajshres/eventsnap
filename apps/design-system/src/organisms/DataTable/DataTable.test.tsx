import { render, screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { DataTable } from "./DataTable";

const columns = [
  { key: "name", header: "Event" },
  { key: "uploads", header: "Uploads", align: "end" as const },
];

const rows = [
  { id: "1", cells: { name: <a href="/events/1">Wedding</a>, uploads: "128" } },
  { id: "2", cells: { name: "Birthday", uploads: "42" } },
];

const base = { caption: "Your events", columns, rows, emptyText: "No events yet" };

describe("DataTable", () => {
  it("is a table named by its caption", () => {
    render(<DataTable {...base} />);
    expect(screen.getByRole("table", { name: "Your events" })).toBeInTheDocument();
  });

  it("shows one column header per column, in order", () => {
    render(<DataTable {...base} />);
    const headers = screen.getAllByRole("columnheader");
    expect(headers.map((h) => h.textContent)).toEqual(["Event", "Uploads"]);
  });

  it("shows one row per data row with its cells in column order, including element cells", () => {
    render(<DataTable {...base} />);
    const dataRows = screen.getAllByRole("row").slice(1);
    expect(dataRows).toHaveLength(2);
    const first = within(dataRows[0]).getAllByRole("cell");
    expect(first.map((c) => c.textContent)).toEqual(["Wedding", "128"]);
    expect(within(first[0]).getByRole("link", { name: "Wedding" })).toHaveAttribute("href", "/events/1");
    const second = within(dataRows[1]).getAllByRole("cell");
    expect(second.map((c) => c.textContent)).toEqual(["Birthday", "42"]);
  });

  it("shows emptyText and no data rows when there are no rows", () => {
    render(<DataTable {...base} rows={[]} />);
    expect(screen.getByText("No events yet")).toBeInTheDocument();
    expect(screen.getAllByRole("row")).toHaveLength(1);
    expect(screen.queryByText("Wedding")).not.toBeInTheDocument();
  });

  it("does not show emptyText when there are rows", () => {
    render(<DataTable {...base} />);
    expect(screen.queryByText("No events yet")).not.toBeInTheDocument();
  });

  it('marks the header and cells of an align "end" column with data-align="end"', () => {
    render(<DataTable {...base} />);
    expect(screen.getByRole("columnheader", { name: "Uploads" })).toHaveAttribute("data-align", "end");
    expect(screen.getByRole("columnheader", { name: "Event" })).not.toHaveAttribute("data-align", "end");
    expect(screen.getByRole("cell", { name: "128" })).toHaveAttribute("data-align", "end");
    expect(screen.getByRole("cell", { name: "42" })).toHaveAttribute("data-align", "end");
    expect(screen.getByRole("cell", { name: "Birthday" })).not.toHaveAttribute("data-align", "end");
  });
});
