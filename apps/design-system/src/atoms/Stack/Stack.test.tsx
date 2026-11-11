import { render, screen } from "@testing-library/react";
import { Inline } from "../Inline/Inline";
import { Stack } from "./Stack";

// jsdom does not apply CSS Modules, so the observable contract is:
//   gap     -> inline custom property on the root (--stack-gap / --inline-gap)
//   align   -> data-align, justify -> data-justify
const gapSteps = ["0", "0-5", "1", "1-5", "2", "2-5", "3", "3-5", "4", "4-5", "5", "6", "7", "8", "10"] as const;

const layouts = [
  ["Stack", Stack, "--stack-gap"],
  ["Inline", Inline, "--inline-gap"],
] as const;

describe.each(layouts)("%s", (_name, Layout, gapProperty) => {
  it("renders its children in order", () => {
    render(
      <Layout>
        <span>first</span>
        <span>second</span>
        <span>third</span>
      </Layout>,
    );
    const texts = screen.getAllByText(/first|second|third/).map((el) => el.textContent);
    expect(texts).toEqual(["first", "second", "third"]);
  });

  it.each(gapSteps)("maps gap %s to the matching spacing token", (step) => {
    render(
      <Layout gap={step} data-testid="root">
        x
      </Layout>,
    );
    expect(screen.getByTestId("root").style.getPropertyValue(gapProperty)).toBe(`var(--es-space-${step})`);
  });

  it("sets no gap property when gap is omitted", () => {
    render(<Layout data-testid="root">x</Layout>);
    expect(screen.getByTestId("root").style.getPropertyValue(gapProperty)).toBe("");
  });

  it.each(["start", "center", "end", "stretch"] as const)("exposes align=%s", (align) => {
    render(
      <Layout align={align} data-testid="root">
        x
      </Layout>,
    );
    expect(screen.getByTestId("root")).toHaveAttribute("data-align", align);
  });

  it.each(["start", "center", "end", "between"] as const)("exposes justify=%s", (justify) => {
    render(
      <Layout justify={justify} data-testid="root">
        x
      </Layout>,
    );
    expect(screen.getByTestId("root")).toHaveAttribute("data-justify", justify);
  });

  it("omits alignment attributes when not set", () => {
    render(<Layout data-testid="root">x</Layout>);
    expect(screen.getByTestId("root")).not.toHaveAttribute("data-align");
    expect(screen.getByTestId("root")).not.toHaveAttribute("data-justify");
  });

  it("renders a div by default", () => {
    render(<Layout data-testid="root">x</Layout>);
    expect(screen.getByTestId("root").tagName).toBe("DIV");
  });

  it("renders the element given by as", () => {
    render(
      <Layout as="ul">
        <li>one</li>
      </Layout>,
    );
    expect(screen.getByRole("list")).toBeInTheDocument();
    expect(screen.getByRole("list").tagName).toBe("UL");
  });
});
