import { useState } from "react";
import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { Textarea } from "./Textarea";

function Controlled({ initial = "", ...rest }: { initial?: string } & Partial<Parameters<typeof Textarea>[0]>) {
  const [value, setValue] = useState(initial);
  return <Textarea label="Welcome message" maxLength={280} {...rest} value={value} onChange={(e) => setValue(e.target.value)} />;
}

describe("Textarea", () => {
  it("is labelled by its visible label", () => {
    render(<Controlled />);
    expect(screen.getByLabelText("Welcome message").tagName).toBe("TEXTAREA");
  });

  it("shows a live character counter that updates as the user types", () => {
    render(<Controlled initial="Hello there!" />);
    expect(screen.getByText("12 / 280")).toBeInTheDocument();
    fireEvent.change(screen.getByLabelText("Welcome message"), { target: { value: "Hello there, friends" } });
    expect(screen.getByText("20 / 280")).toBeInTheDocument();
  });

  it("renders the counterLabel result in place of the default counter", () => {
    render(<Controlled initial="0123456789" counterLabel={(n, max) => `${n} of ${max} characters`} />);
    expect(screen.getByText("10 of 280 characters")).toBeInTheDocument();
  });

  it("keeps the default 'n / max' counter when no counterLabel is given", () => {
    render(<Controlled initial="0123456789" />);
    expect(screen.getByText("10 / 280")).toBeInTheDocument();
  });

  it("sets the native maxLength so input cannot exceed it", () => {
    render(<Controlled />);
    expect(screen.getByLabelText("Welcome message")).toHaveAttribute("maxlength", "280");
  });

  it("shows no counter without maxLength", () => {
    render(<Textarea label="Notes" value="abc" onChange={() => {}} />);
    expect(screen.queryByText(/\d+ \/ \d+/)).not.toBeInTheDocument();
  });

  it("shows the hint", () => {
    render(<Controlled hint="Shown to guests on arrival" />);
    expect(screen.getByText("Shown to guests on arrival")).toBeInTheDocument();
  });

  it("announces an error, marks the field invalid and describes it with the message", () => {
    render(<Controlled error="Message is too long" />);
    const field = screen.getByLabelText("Welcome message");
    expect(field).toHaveAttribute("aria-invalid", "true");
    expect(field).toHaveAttribute("aria-describedby", screen.getByText("Message is too long").id);
  });

  it("is not marked invalid without an error", () => {
    render(<Controlled />);
    expect(screen.getByLabelText("Welcome message")).not.toHaveAttribute("aria-invalid", "true");
  });

  it("passes rows and native props through", () => {
    render(<Controlled rows={5} placeholder="Say hi" />);
    const field = screen.getByLabelText("Welcome message");
    expect(field).toHaveAttribute("rows", "5");
    expect(field).toHaveAttribute("placeholder", "Say hi");
  });
});
