import { render, screen } from "@testing-library/react";
import { Avatar } from "./Avatar";

describe("Avatar", () => {
  it("shows the uppercased first letter and the full name as its label", () => {
    render(<Avatar name="asha rai" />);
    const el = screen.getByRole("img", { name: "asha rai" });
    expect(el).toHaveTextContent("A");
  });

  it("falls back to ? for an empty name", () => {
    render(<Avatar name="  " />);
    expect(screen.getByRole("img")).toHaveTextContent("?");
  });

  it("defaults to size md", () => {
    render(<Avatar name="Asha" />);
    expect(screen.getByRole("img")).toHaveAttribute("data-size", "md");
  });

  it.each(["sm", "md", "lg"] as const)("reflects size=%s in data-size", (size) => {
    render(<Avatar name="Asha" size={size} />);
    expect(screen.getByRole("img")).toHaveAttribute("data-size", size);
  });

  it("sets no inline style", () => {
    render(<Avatar name="Asha" size="lg" />);
    expect(screen.getByRole("img")).not.toHaveAttribute("style");
  });

  it("does not accept className", () => {
    // @ts-expect-error className is not part of the public props
    render(<Avatar name="Asha" className="x" />);
  });
});
