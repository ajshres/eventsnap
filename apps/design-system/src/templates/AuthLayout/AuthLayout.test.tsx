import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { AuthLayout } from "./AuthLayout";

const brand = {
  wordmark: "EventSnap",
  tagline: "Every guest's photos and videos, in one place.",
};

describe("AuthLayout", () => {
  it("renders its children inside the main landmark", () => {
    render(
      <AuthLayout brand={brand}>
        <p>Sign in form</p>
      </AuthLayout>,
    );
    expect(screen.getByRole("main")).toContainElement(screen.getByText("Sign in form"));
  });

  it("shows the wordmark and tagline in a complementary brand panel", () => {
    render(
      <AuthLayout brand={brand}>
        <p>content</p>
      </AuthLayout>,
    );
    const panel = screen.getByRole("complementary");
    expect(panel).toHaveTextContent("EventSnap");
    expect(panel).toHaveTextContent(brand.tagline);
  });

  it("does not make the wordmark a heading, so the page's own h1 stays the only one", () => {
    render(
      <AuthLayout brand={brand}>
        <h1>Sign in</h1>
      </AuthLayout>,
    );
    expect(screen.getAllByRole("heading", { level: 1 })).toHaveLength(1);
    expect(screen.queryByRole("heading", { name: "EventSnap" })).not.toBeInTheDocument();
  });
  it("shows the subline and footnote inside the brand panel when given", () => {
    render(
      <AuthLayout brand={{ ...brand, subline: "Share every moment.", footnote: "Made in Nepal" }}>
        <p>content</p>
      </AuthLayout>,
    );
    const panel = screen.getByRole("complementary");
    expect(panel).toHaveTextContent("Share every moment.");
    expect(panel).toHaveTextContent("Made in Nepal");
  });

  it("renders no subline or footnote when they are not given", () => {
    render(
      <AuthLayout brand={brand}>
        <p>content</p>
      </AuthLayout>,
    );
    const panel = screen.getByRole("complementary");
    expect(panel).toHaveTextContent("EventSnap");
    expect(panel).not.toHaveTextContent("Share every moment.");
    expect(panel).not.toHaveTextContent("Made in Nepal");
  });
});
