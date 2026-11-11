import { useState } from "react";
import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { PinInput } from "./PinInput";

function Controlled({
  onChangeSpy,
  ...rest
}: { onChangeSpy?: (v: string) => void } & Partial<Parameters<typeof PinInput>[0]>) {
  const [value, setValue] = useState("");
  return (
    <PinInput
      label="Event PIN"
      digitLabel={(n, total) => `Digit ${n} of ${total}`}
      {...rest}
      value={value}
      onChange={(v) => {
        setValue(v);
        onChangeSpy?.(v);
      }}
    />
  );
}

const digit = (n: number, of = 4) => screen.getByLabelText(`Digit ${n} of ${of}`);

describe("PinInput", () => {
  it("renders a group named by its label", () => {
    render(<Controlled />);
    expect(screen.getByRole("group", { name: "Event PIN" })).toBeInTheDocument();
  });

  it("renders four numeric inputs by default, named by position", () => {
    render(<Controlled />);
    for (let i = 1; i <= 4; i++) {
      expect(digit(i)).toHaveAttribute("inputmode", "numeric");
    }
    expect(screen.getAllByRole("textbox")).toHaveLength(4);
  });

  it.each([4, 5, 6])("renders %i inputs for length=%i", (length) => {
    render(<Controlled length={length} />);
    expect(screen.getAllByRole("textbox")).toHaveLength(length);
    expect(digit(length, length)).toBeInTheDocument();
  });

  it("names each input with the supplied digitLabel, not English text", () => {
    render(<Controlled digitLabel={(n, t) => `अङ्क ${n} / ${t}`} />);
    for (let i = 1; i <= 4; i++) {
      expect(screen.getByLabelText(`अङ्क ${i} / 4`)).toBeInTheDocument();
    }
    screen.getAllByRole("textbox").forEach((el) => {
      expect(el).not.toHaveAccessibleName(/Digit/);
    });
  });

  it("asks the browser for a one-time code on the first input", () => {
    render(<Controlled />);
    expect(digit(1)).toHaveAttribute("autocomplete", "one-time-code");
  });

  it("typing a digit moves focus to the next input and reports the joined value", () => {
    const spy = vi.fn();
    render(<Controlled onChangeSpy={spy} />);
    fireEvent.change(digit(1), { target: { value: "7" } });
    expect(spy).toHaveBeenLastCalledWith("7");
    expect(digit(2)).toHaveFocus();
    fireEvent.change(digit(2), { target: { value: "3" } });
    expect(spy).toHaveBeenLastCalledWith("73");
    expect(digit(3)).toHaveFocus();
  });

  it("ignores non-digits", () => {
    const spy = vi.fn();
    render(<Controlled onChangeSpy={spy} />);
    digit(1).focus();
    fireEvent.change(digit(1), { target: { value: "a" } });
    expect(digit(1)).toHaveValue("");
    expect(digit(1)).toHaveFocus();
    expect(spy).not.toHaveBeenCalledWith("a");
  });

  it("Backspace on an empty box moves focus back", () => {
    render(<Controlled />);
    fireEvent.change(digit(1), { target: { value: "1" } });
    expect(digit(2)).toHaveFocus();
    fireEvent.keyDown(digit(2), { key: "Backspace" });
    expect(digit(1)).toHaveFocus();
  });

  it("pasting a full PIN fills every box and calls onComplete", () => {
    const onComplete = vi.fn();
    const spy = vi.fn();
    render(<Controlled onComplete={onComplete} onChangeSpy={spy} />);
    fireEvent.paste(digit(1), { clipboardData: { getData: () => "1234" } });
    expect(spy).toHaveBeenLastCalledWith("1234");
    expect(onComplete).toHaveBeenCalledWith("1234");
    expect([1, 2, 3, 4].map((n) => (digit(n) as HTMLInputElement).value)).toEqual(["1", "2", "3", "4"]);
  });

  it("calls onComplete once the last digit is typed", () => {
    const onComplete = vi.fn();
    render(<Controlled onComplete={onComplete} />);
    ["1", "2", "3"].forEach((d, i) => fireEvent.change(digit(i + 1), { target: { value: d } }));
    expect(onComplete).not.toHaveBeenCalled();
    fireEvent.change(digit(4), { target: { value: "4" } });
    expect(onComplete).toHaveBeenCalledWith("1234");
  });

  it("announces an error and marks the group invalid and described by it", () => {
    render(<Controlled error="Wrong PIN" />);
    const alert = screen.getByRole("alert");
    expect(alert).toHaveTextContent("Wrong PIN");
    const group = screen.getByRole("group", { name: "Event PIN" });
    expect(group).toHaveAttribute("aria-invalid", "true");
    expect(group).toHaveAttribute("aria-describedby", alert.id);
  });

  it("shows no alert without an error", () => {
    render(<Controlled />);
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("disables every input when disabled", () => {
    render(<Controlled disabled />);
    screen.getAllByRole("textbox").forEach((el) => expect(el).toBeDisabled());
  });
});
