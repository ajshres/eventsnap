import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { SignInProviders } from "./SignInProviders";

const providers = [
  { id: "google" as const, label: "Continue with Google" },
  { id: "facebook" as const, label: "Continue with Facebook" },
  { id: "microsoft" as const, label: "Continue with Microsoft" },
];

describe("SignInProviders", () => {
  it("renders one button per provider, named by its label, in the given order", () => {
    render(<SignInProviders providers={providers} onSelect={() => {}} />);
    const names = screen.getAllByRole("button").map((b) => b.textContent);
    expect(names).toEqual(providers.map((p) => p.label));
    for (const p of providers) expect(screen.getByRole("button", { name: p.label })).toBeInTheDocument();
  });

  it("calls onSelect with the provider id when clicked", () => {
    const onSelect = vi.fn();
    render(<SignInProviders providers={providers} onSelect={onSelect} />);
    fireEvent.click(screen.getByRole("button", { name: "Continue with Facebook" }));
    expect(onSelect).toHaveBeenCalledTimes(1);
    expect(onSelect).toHaveBeenCalledWith("facebook");
  });

  it("disables every button and makes no calls when disabled", () => {
    const onSelect = vi.fn();
    render(<SignInProviders providers={providers} onSelect={onSelect} disabled />);
    for (const b of screen.getAllByRole("button")) {
      expect(b).toBeDisabled();
      fireEvent.click(b);
    }
    expect(onSelect).not.toHaveBeenCalled();
  });
});
