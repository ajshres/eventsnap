import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { UploadTestPage } from "./UploadTestPage";

vi.mock("../api/devUpload", () => ({
  devUpload: vi.fn().mockResolvedValue({ uploadId: "u1", size: 1, contentType: "image/jpeg" }),
}));

describe("UploadTestPage", () => {
  it("invites the guest to test an upload", () => {
    render(<UploadTestPage />);

    expect(screen.getByRole("heading", { level: 1, name: "Test an upload" })).toBeTruthy();
    expect(screen.getByText("Pick a photo to send it to local storage.")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Choose a photo" })).toBeTruthy();
  });
});
