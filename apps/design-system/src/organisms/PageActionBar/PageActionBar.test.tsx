import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { PageActionBar } from "./PageActionBar";

describe("PageActionBar", () => {
  it("shows the title", () => {
    render(<PageActionBar title="Anita & Ram wedding" />);
    expect(screen.getByText("Anita & Ram wedding")).toBeInTheDocument();
  });

  it("shows the actions when given", () => {
    render(<PageActionBar title="Anita & Ram wedding" actions={<button type="button">Settings</button>} />);
    expect(screen.getByRole("button", { name: "Settings" })).toBeInTheDocument();
  });

  it("with no actions renders only the title, with no empty actions element", () => {
    const { container } = render(<PageActionBar title="Anita & Ram wedding" />);
    expect(screen.getByText("Anita & Ram wedding")).toBeInTheDocument();
    expect(screen.queryByRole("button")).toBeNull();
    // the root holds exactly one child (the title), nothing else
    const root = container.firstElementChild as HTMLElement;
    expect(root.children).toHaveLength(1);
    expect(root.children[0]).toHaveTextContent("Anita & Ram wedding");
  });
});
