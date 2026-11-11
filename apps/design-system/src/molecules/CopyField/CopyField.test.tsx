import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { CopyField } from "./CopyField";

const link = "https://eventsnap.example/e/abc123";

describe("CopyField", () => {
  const writeText = vi.fn().mockResolvedValue(undefined);

  beforeEach(() => {
    writeText.mockClear();
    Object.defineProperty(navigator, "clipboard", {
      value: { writeText },
      configurable: true,
    });
  });
  afterEach(() => vi.restoreAllMocks());

  it("shows the value in a read-only input named by label", () => {
    render(<CopyField label="Guest link" value={link} copyLabel="Copy" copiedLabel="Copied" />);
    const input = screen.getByLabelText("Guest link");
    expect(input).toHaveValue(link);
    expect(input).toHaveAttribute("readonly");
  });

  it("copies the value, switches the button text and calls onCopy", async () => {
    const onCopy = vi.fn();
    render(
      <CopyField label="Guest link" value={link} copyLabel="Copy" copiedLabel="Copied" onCopy={onCopy} />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Copy" }));
    expect(writeText).toHaveBeenCalledWith(link);
    expect(await screen.findByRole("button", { name: "Copied" })).toBeInTheDocument();
    await waitFor(() => expect(onCopy).toHaveBeenCalledTimes(1));
  });
});
