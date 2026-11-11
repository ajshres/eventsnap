import { render, screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { AllowanceCounter } from "./AllowanceCounter";

const photos = { id: "photos", primary: "8 left", secondary: "of 20 photos", used: 12, total: 20 };
const videos = { id: "videos", primary: "2 left", secondary: "of 3 videos", used: 1, total: 3 };

describe("AllowanceCounter", () => {
  it("renders the primary and secondary text of each item", () => {
    render(<AllowanceCounter items={[photos, videos]} />);
    expect(screen.getByText("8 left")).toBeInTheDocument();
    expect(screen.getByText("of 20 photos")).toBeInTheDocument();
    expect(screen.getByText("2 left")).toBeInTheDocument();
    expect(screen.getByText("of 3 videos")).toBeInTheDocument();
  });

  it("exposes one list item per entry, named by primary and secondary together", () => {
    render(<AllowanceCounter items={[photos, videos]} />);
    const list = screen.getByRole("list");
    expect(within(list).getAllByRole("listitem")).toHaveLength(2);
    expect(within(list).getByRole("listitem", { name: "8 left of 20 photos" })).toBeInTheDocument();
    expect(within(list).getByRole("listitem", { name: "2 left of 3 videos" })).toBeInTheDocument();
  });

  it("shows no progress bar", () => {
    render(<AllowanceCounter items={[photos, videos]} />);
    expect(screen.queryByRole("progressbar")).not.toBeInTheDocument();
  });

  it("marks an item that has used its whole allowance as full, and only that one", () => {
    render(
      <AllowanceCounter items={[{ ...photos, primary: "0 left", used: 20 }, videos]} />,
    );
    expect(screen.getByRole("listitem", { name: "0 left of 20 photos" })).toHaveAttribute("data-state", "full");
    expect(screen.getByRole("listitem", { name: "2 left of 3 videos" })).not.toHaveAttribute("data-state");
  });

  it("treats used above total as full", () => {
    render(<AllowanceCounter items={[{ ...photos, used: 25 }]} />);
    expect(screen.getByRole("listitem")).toHaveAttribute("data-state", "full");
  });
});
