import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { ConfirmDialog } from "./ConfirmDialog";

function setup(props: Partial<Parameters<typeof ConfirmDialog>[0]> = {}) {
  const onConfirm = vi.fn();
  const onCancel = vi.fn();
  render(
    <ConfirmDialog
      open
      title="Regenerate link?"
      body={<p>The old QR code will stop working.</p>}
      confirmLabel="Regenerate"
      cancelLabel="Keep it"
      onConfirm={onConfirm}
      onCancel={onCancel}
      {...props}
    />,
  );
  return { onConfirm, onCancel };
}

describe("ConfirmDialog", () => {
  it("renders nothing when closed", () => {
    setup({ open: false });
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(screen.queryByRole("alertdialog")).toBeNull();
    expect(screen.queryByText("Regenerate link?")).toBeNull();
  });

  it("shows a modal dialog named by its title with the body visible", () => {
    setup();
    const dialog = screen.getByRole("dialog", { name: "Regenerate link?" });
    expect(dialog).toHaveAttribute("aria-modal", "true");
    expect(screen.getByText("The old QR code will stop working.")).toBeVisible();
  });

  it("is an alertdialog with data-tone=danger in the danger tone", () => {
    setup({ tone: "danger" });
    const dialog = screen.getByRole("alertdialog", { name: "Regenerate link?" });
    expect(dialog).toHaveAttribute("data-tone", "danger");
  });

  it.each([
    { tone: "default", role: "dialog" },
    { tone: "danger", role: "alertdialog" },
  ] as const)("describes the $role by its body text", ({ tone, role }) => {
    setup({ tone, body: <p>This deletes all photos.</p> });
    expect(screen.getByRole(role)).toHaveAccessibleDescription("This deletes all photos.");
  });

  it("calls onCancel from the cancel button and from Escape", () => {
    const { onCancel } = setup();
    fireEvent.click(screen.getByRole("button", { name: "Keep it" }));
    expect(onCancel).toHaveBeenCalledTimes(1);
    fireEvent.keyDown(screen.getByRole("dialog"), { key: "Escape" });
    expect(onCancel).toHaveBeenCalledTimes(2);
  });

  it("enables confirm straight away without confirmText", () => {
    const { onConfirm } = setup();
    const confirm = screen.getByRole("button", { name: "Regenerate" });
    expect(confirm).toBeEnabled();
    fireEvent.click(confirm);
    expect(onConfirm).toHaveBeenCalledTimes(1);
  });

  it("keeps confirm disabled until the typed text matches exactly (case-sensitive)", () => {
    const { onConfirm } = setup({
      tone: "danger",
      confirmText: "Sita's Wedding",
      confirmTextLabel: "Type the event name to confirm",
      confirmLabel: "Delete event",
    });
    const confirm = screen.getByRole("button", { name: "Delete event" });
    const input = screen.getByLabelText("Type the event name to confirm");
    expect(confirm).toBeDisabled();

    fireEvent.change(input, { target: { value: "sita's wedding" } });
    expect(confirm).toBeDisabled();
    fireEvent.change(input, { target: { value: "Sita's Weddin" } });
    expect(confirm).toBeDisabled();
    fireEvent.click(confirm);
    expect(onConfirm).not.toHaveBeenCalled();

    fireEvent.change(input, { target: { value: "Sita's Wedding" } });
    expect(confirm).toBeEnabled();
    fireEvent.click(confirm);
    expect(onConfirm).toHaveBeenCalledTimes(1);
  });

  it("moves focus to the confirm-text input when present", () => {
    setup({ confirmText: "DELETE", confirmTextLabel: "Type DELETE" });
    expect(screen.getByLabelText("Type DELETE")).toHaveFocus();
  });

  it("moves focus to the cancel button when there is no input", () => {
    setup();
    expect(screen.getByRole("button", { name: "Keep it" })).toHaveFocus();
  });
});
