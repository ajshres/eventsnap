// Variant seam (same as Stack and ButtonLink): size -> data-size, tone -> data-tone,
// family -> data-family, weight -> data-weight.
import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { Text } from "./Text";

describe("Text", () => {
  it("renders a p by default and the element given by as", () => {
    const { rerender } = render(<Text>Hello</Text>);
    expect(screen.getByText("Hello").tagName).toBe("P");
    rerender(<Text as="span">Hello</Text>);
    expect(screen.getByText("Hello").tagName).toBe("SPAN");
  });

  it('applies size="display"', () => {
    render(<Text size="display">Big</Text>);
    expect(screen.getByText("Big")).toHaveAttribute("data-size", "display");
  });

  it('applies tone="onBrand"', () => {
    render(<Text tone="onBrand">Brand</Text>);
    expect(screen.getByText("Brand")).toHaveAttribute("data-tone", "onBrand");
  });

  it('applies family="display"', () => {
    render(<Text family="display">Mark</Text>);
    expect(screen.getByText("Mark")).toHaveAttribute("data-family", "display");
  });

  it('applies weight="bold"', () => {
    render(<Text weight="bold">Strong</Text>);
    expect(screen.getByText("Strong")).toHaveAttribute("data-weight", "bold");
  });
});
