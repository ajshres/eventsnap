import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { NoticePanel } from "./NoticePanel";

const tones = ["info", "warning", "closed"] as const;

describe("NoticePanel", () => {
  it.each(tones)("renders the title as a heading and the body (%s)", (tone) => {
    render(
      <NoticePanel tone={tone} title="Upload limit reached">
        You have used all 10 uploads. Ask the host to raise the limit.
      </NoticePanel>,
    );
    expect(screen.getByRole("heading", { name: "Upload limit reached" })).toBeInTheDocument();
    expect(screen.getByText(/You have used all 10 uploads/)).toBeInTheDocument();
  });

  it.each(tones)("is a status region for screen readers (%s)", (tone) => {
    render(
      <NoticePanel tone={tone} title="T">
        Body
      </NoticePanel>,
    );
    expect(screen.getByRole("status")).toHaveTextContent("Body");
  });

  it.each(tones)("exposes the tone as data-tone (%s)", (tone) => {
    render(
      <NoticePanel tone={tone} title="T">
        Body
      </NoticePanel>,
    );
    expect(screen.getByRole("status")).toHaveAttribute("data-tone", tone);
  });

  it("renders the action when given", () => {
    render(
      <NoticePanel tone="warning" title="T" action={<button type="button">View my photos</button>}>
        Body
      </NoticePanel>,
    );
    expect(screen.getByRole("button", { name: "View my photos" })).toBeInTheDocument();
  });

  it("renders no button when no action is given", () => {
    render(
      <NoticePanel tone="info" title="T">
        Body
      </NoticePanel>,
    );
    expect(screen.queryByRole("button")).not.toBeInTheDocument();
  });
});
