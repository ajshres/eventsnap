import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { UploadRow } from "./UploadRow";

type Props = Parameters<typeof UploadRow>[0];

function setup(props: Partial<Props> = {}) {
  return render(
    <UploadRow name="IMG_0042.jpg" status="queued" statusLabel="Waiting" progress={0} retryLabel="Retry" {...props} />,
  );
}

describe("UploadRow", () => {
  it("shows the file name and the translated status", () => {
    setup({ status: "done", statusLabel: "Uploaded", progress: 1 });
    expect(screen.getByText("IMG_0042.jpg")).toBeInTheDocument();
    expect(screen.getByText("Uploaded")).toBeInTheDocument();
  });

  it("reflects the status in data-status", () => {
    const { container } = setup({ status: "uploading", statusLabel: "Uploading", progress: 0.3 });
    expect(container.querySelector("[data-status]")).toHaveAttribute("data-status", "uploading");
  });

  it("exposes a progressbar named by the file name while uploading", () => {
    setup({ status: "uploading", statusLabel: "Uploading", progress: 0.456 });
    const bar = screen.getByRole("progressbar", { name: "IMG_0042.jpg" });
    expect(bar).toHaveAttribute("aria-valuenow", "46");
    expect(bar).toHaveAttribute("aria-valuemax", "100");
  });

  it.each(["queued", "done"] as const)("shows no progressbar when %s", (status) => {
    setup({ status, progress: status === "done" ? 1 : 0 });
    expect(screen.queryByRole("progressbar")).not.toBeInTheDocument();
  });

  it("shows the error message and a Retry button that calls onRetry when failed", () => {
    const onRetry = vi.fn();
    setup({ status: "failed", statusLabel: "Failed", errorMessage: "Network lost", retryLabel: "Try again", onRetry });
    expect(screen.getByText("Network lost")).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(onRetry).toHaveBeenCalledTimes(1);
  });

  it("styles the Retry button as danger when failed", () => {
    setup({ status: "failed", statusLabel: "Failed", errorMessage: "Network lost", retryLabel: "Try again", onRetry: vi.fn() });
    expect(screen.getByRole("button", { name: "Try again" })).toHaveAttribute("data-variant", "danger");
  });

  it("uses the small progress bar while uploading", () => {
    setup({ status: "uploading", statusLabel: "Uploading", progress: 0.3 });
    expect(screen.getByRole("progressbar", { name: "IMG_0042.jpg" })).toHaveAttribute("data-size", "sm");
  });

  it.each(["queued", "uploading", "done"] as const)("has no Retry button when %s", (status) => {
    setup({ status, progress: 0.5 });
    expect(screen.queryByRole("button", { name: "Retry" })).not.toBeInTheDocument();
  });

  it("shows a Remove button that calls onRemove when failed", () => {
    const onRemove = vi.fn();
    setup({ status: "failed", statusLabel: "Failed", errorMessage: "Over the limit", retryLabel: "Retry", onRemove, removeLabel: "Remove" });
    fireEvent.click(screen.getByRole("button", { name: "Remove" }));
    expect(onRemove).toHaveBeenCalledTimes(1);
  });

  it("shows no Remove button when onRemove is not given", () => {
    setup({ status: "failed", statusLabel: "Failed", errorMessage: "Network lost", retryLabel: "Retry", removeLabel: "Remove" });
    expect(screen.queryByRole("button", { name: "Remove" })).not.toBeInTheDocument();
  });

  it("shows Remove and Retry together when both handlers are given", () => {
    setup({
      status: "failed",
      statusLabel: "Failed",
      errorMessage: "Network lost",
      retryLabel: "Retry",
      onRetry: vi.fn(),
      onRemove: vi.fn(),
      removeLabel: "Remove",
    });
    expect(screen.getByRole("button", { name: "Retry" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Remove" })).toBeInTheDocument();
  });

  it("shows Remove but no Retry when failed with onRemove and no onRetry", () => {
    setup({ status: "failed", statusLabel: "Failed", errorMessage: "Over the limit", retryLabel: "Retry", onRemove: vi.fn(), removeLabel: "Remove" });
    expect(screen.getByRole("button", { name: "Remove" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Retry" })).not.toBeInTheDocument();
  });
});
