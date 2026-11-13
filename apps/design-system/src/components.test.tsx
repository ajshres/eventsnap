import { fireEvent, render, screen } from "@testing-library/react";
import { Button, FormField, Heading, ProgressBar, UsageMeter } from "./index";

describe("FormField", () => {
  it("labels the input and describes it with the hint", () => {
    render(<FormField label="PIN" hint="Ask the host" />);
    const input = screen.getByLabelText("PIN");
    expect(input).toHaveAttribute("aria-describedby", screen.getByText("Ask the host").id);
    expect(input).not.toHaveAttribute("aria-invalid");
  });

  it("swaps the hint for an announced error and marks the input invalid", () => {
    render(<FormField label="PIN" hint="Ask the host" error="That PIN is not right." />);
    const input = screen.getByLabelText("PIN");
    const error = screen.getByRole("alert");
    expect(error).toHaveTextContent("That PIN is not right.");
    expect(input).toHaveAttribute("aria-invalid", "true");
    expect(input).toHaveAttribute("aria-describedby", error.id);
    expect(screen.queryByText("Ask the host")).toBeNull();
  });

  it("keeps a caller-supplied id", () => {
    render(<FormField label="Email" id="email" />);
    expect(screen.getByLabelText("Email")).toHaveAttribute("id", "email");
  });
});

describe("Button", () => {
  it("does not fire clicks while loading and reports busy", () => {
    const onClick = vi.fn();
    render(<Button loading onClick={onClick}>Upload</Button>);
    const button = screen.getByRole("button", { name: "Upload" });
    fireEvent.click(button);
    expect(onClick).not.toHaveBeenCalled();
    expect(button).toHaveAttribute("aria-busy", "true");
  });

  it("defaults to type=button so it never submits a form by accident", () => {
    render(<Button>Save</Button>);
    expect(screen.getByRole("button")).toHaveAttribute("type", "button");
  });
});

describe("Button danger variant", () => {
  it("exposes data-variant=danger and still works as a button", () => {
    const onClick = vi.fn();
    render(<Button variant="danger" onClick={onClick}>Delete</Button>);
    const button = screen.getByRole("button", { name: "Delete" });
    expect(button).toHaveAttribute("data-variant", "danger");
    fireEvent.click(button);
    expect(onClick).toHaveBeenCalledTimes(1);
  });
});

describe("ProgressBar and UsageMeter", () => {
  it("exposes its size as data-size, md by default", () => {
    const { rerender } = render(<ProgressBar value={1} label="Upload" />);
    expect(screen.getByRole("progressbar", { name: "Upload" })).toHaveAttribute("data-size", "md");
    rerender(<ProgressBar value={1} label="Upload" size="sm" />);
    expect(screen.getByRole("progressbar", { name: "Upload" })).toHaveAttribute("data-size", "sm");
  });

  it("clamps the value into range", () => {
    render(<ProgressBar value={150} max={100} label="Upload" />);
    expect(screen.getByRole("progressbar", { name: "Upload" })).toHaveAttribute("aria-valuenow", "100");
  });

  it("states usage in words and in the bar", () => {
    render(<UsageMeter used={1} limit={2} label="1 of 2 events used" />);
    expect(screen.getByText("1 of 2 events used")).toBeInTheDocument();
    expect(screen.getByRole("progressbar", { name: "1 of 2 events used" })).toHaveAttribute("aria-valuenow", "1");
  });
});

describe("Heading", () => {
  it("keeps the document level when it looks like another role", () => {
    render(<Heading level={2} size="display">Thank you</Heading>);
    expect(screen.getByRole("heading", { level: 2, name: "Thank you" })).toBeInTheDocument();
  });

  it("supports all six levels", () => {
    render(<>{([1, 2, 3, 4, 5, 6] as const).map((l) => <Heading key={l} level={l}>H{l}</Heading>)}</>);
    for (const l of [1, 2, 3, 4, 5, 6]) expect(screen.getByRole("heading", { level: l })).toHaveTextContent(`H${l}`);
  });
});

describe("Heading tone", () => {
  it('defaults to data-tone="default"', () => {
    render(<Heading level={2}>Plain</Heading>);
    expect(screen.getByText("Plain")).toHaveAttribute("data-tone", "default");
  });

  it('applies tone="onBrand"', () => {
    render(<Heading level={2} tone="onBrand">Brand</Heading>);
    expect(screen.getByText("Brand")).toHaveAttribute("data-tone", "onBrand");
  });
});
