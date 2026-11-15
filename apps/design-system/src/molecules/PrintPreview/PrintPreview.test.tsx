import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import postcss from "postcss";
import { act, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import * as pkg from "../../index";
import { PrintPreview } from "./PrintPreview";

// Observable seam: the region carries `data-scale` (a number as text, e.g. "0.5")
// and an inline `height` equal to the scaled sheet height.
let containerWidth = 0;
let sheetWidth = 0;
let sheetHeight = 0;
let observers: Array<() => void> = [];

function isRegion(el: HTMLElement) {
  return el.getAttribute("role") === "region" || el.hasAttribute("aria-label");
}

beforeEach(() => {
  observers = [];
  vi.stubGlobal(
    "ResizeObserver",
    class {
      constructor(cb: () => void) {
        observers.push(cb);
      }
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  );
  const sheetSize = (self: HTMLElement, value: () => number) => {
    const sheet = document.querySelector('[data-testid="sheet"]');
    return sheet && !isRegion(self) && self.contains(sheet) ? value() : 0;
  };
  Object.defineProperty(HTMLElement.prototype, "clientWidth", {
    configurable: true,
    get(this: HTMLElement) {
      return isRegion(this) ? containerWidth : 0;
    },
  });
  for (const prop of ["offsetWidth", "scrollWidth"]) {
    Object.defineProperty(HTMLElement.prototype, prop, {
      configurable: true,
      get(this: HTMLElement) {
        return sheetSize(this, () => sheetWidth);
      },
    });
  }
  for (const prop of ["offsetHeight", "scrollHeight"]) {
    Object.defineProperty(HTMLElement.prototype, prop, {
      configurable: true,
      get(this: HTMLElement) {
        return sheetSize(this, () => sheetHeight);
      },
    });
  }
});

afterEach(() => {
  vi.unstubAllGlobals();
  for (const prop of ["clientWidth", "offsetWidth", "scrollWidth", "offsetHeight", "scrollHeight"]) {
    delete (HTMLElement.prototype as unknown as Record<string, unknown>)[prop];
  }
});

function show() {
  render(
    <PrintPreview label="Preview">
      <div data-testid="sheet">A4 sheet</div>
    </PrintPreview>,
  );
  return screen.getByRole("region", { name: "Preview" });
}

describe("PrintPreview", () => {
  it("shows its children in a region named by label", () => {
    containerWidth = 600;
    sheetWidth = 300;
    sheetHeight = 400;
    const region = show();
    expect(region).toContainElement(screen.getByTestId("sheet"));
  });

  it("scales a sheet wider than its container to fit, and takes the scaled height", () => {
    containerWidth = 397;
    sheetWidth = 794;
    sheetHeight = 1000;
    const region = show();
    expect(region.getAttribute("data-scale")).toBe("0.5");
    expect(region.style.height).toBe("500px");
  });

  it("keeps a sheet narrower than its container at scale 1", () => {
    containerWidth = 600;
    sheetWidth = 300;
    sheetHeight = 400;
    const region = show();
    expect(region.getAttribute("data-scale")).toBe("1");
    expect(region.style.height).toBe("400px");
  });

  it("recomputes the scale when the container is resized", () => {
    containerWidth = 397;
    sheetWidth = 794;
    sheetHeight = 1000;
    const region = show();
    expect(region.getAttribute("data-scale")).toBe("0.5");
    containerWidth = 198.5;
    act(() => observers.forEach((cb) => cb()));
    expect(region.getAttribute("data-scale")).toBe("0.25");
    expect(region.style.height).toBe("250px");
  });

  it("is exported from the package index", () => {
    expect((pkg as Record<string, unknown>).PrintPreview).toBe(PrintPreview);
  });
});

describe("PrintPreview page edge on screen", () => {
  it("draws a visible edge around the sheet frame from design tokens", () => {
    const css = postcss.parse(
      readFileSync(resolve(process.cwd(), "src/molecules/PrintPreview/PrintPreview.module.css"), "utf8"),
    );
    const shadows: string[] = [];
    const outlines: string[] = [];
    const offsets: string[] = [];
    css.walkRules(/^\.scaled$/, (rule) =>
      rule.walkDecls((d) => {
        if (d.prop === "box-shadow") shadows.push(d.value);
        if (d.prop === "outline") outlines.push(d.value);
        if (d.prop === "outline-offset") offsets.push(d.value.trim());
      }),
    );
    // The region clips overflow, so the edge must be drawn inside the sheet frame.
    const insetShadow = shadows.some((v) => /\binset\b/.test(v) && /var\(--es-/.test(v));
    const insideOutline =
      outlines.some((v) => !/^\s*(none|0)\s*$/.test(v) && /var\(--es-/.test(v)) &&
      offsets.some((v) => /^-/.test(v));
    expect(insetShadow || insideOutline).toBe(true);
  });
});
