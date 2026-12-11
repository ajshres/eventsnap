import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { Select } from "./Select";

const options = [
  { value: "wedding", label: "Wedding" },
  { value: "birthday", label: "Birthday" },
  { value: "corporate", label: "Corporate" },
];

function setup(props: Partial<Parameters<typeof Select>[0]> = {}) {
  const onChange = vi.fn();
  render(<Select label="Event type" options={options} value="wedding" onChange={onChange} {...props} />);
  return { onChange };
}

describe("Select", () => {
  it("is a combobox labelled by its visible label", () => {
    setup();
    expect(screen.getByRole("combobox", { name: "Event type" })).toBeInTheDocument();
    expect(screen.getByLabelText("Event type").tagName).toBe("SELECT");
  });

  it("renders every option", () => {
    setup();
    expect(screen.getAllByRole("option").map((o) => o.textContent)).toEqual(["Wedding", "Birthday", "Corporate"]);
  });

  it("reflects the current value", () => {
    setup({ value: "birthday" });
    expect(screen.getByLabelText("Event type")).toHaveValue("birthday");
  });

  it("calls onChange with the selected option's value", () => {
    const { onChange } = setup();
    fireEvent.change(screen.getByLabelText("Event type"), { target: { value: "corporate" } });
    expect(onChange).toHaveBeenCalledWith("corporate");
  });

  it("shows the hint", () => {
    setup({ hint: "Pick the closest match" });
    expect(screen.getByText("Pick the closest match")).toBeInTheDocument();
  });

  it("announces an error, marks the field invalid and describes it with the message", () => {
    setup({ error: "Choose an event type" });
    const field = screen.getByLabelText("Event type");
    expect(field).toHaveAttribute("aria-invalid", "true");
    expect(field).toHaveAttribute("aria-describedby", screen.getByText("Choose an event type").id);
  });

  it("is not marked invalid without an error", () => {
    setup();
    expect(screen.getByLabelText("Event type")).not.toHaveAttribute("aria-invalid", "true");
  });

  it("passes native props through", () => {
    setup({ disabled: true });
    expect(screen.getByLabelText("Event type")).toBeDisabled();
  });

  describe("without a visible label", () => {
    function setupUnlabelled() {
      const onChange = vi.fn();
      const { container } = render(
        <Select options={options} value="wedding" onChange={onChange} aria-label="Event type" />,
      );
      return { onChange, container };
    }

    it("renders no label element", () => {
      const { container } = setupUnlabelled();
      expect(container.querySelector("label")).toBeNull();
    });

    it("is a combobox named by aria-label", () => {
      setupUnlabelled();
      expect(screen.getByRole("combobox", { name: "Event type" })).toBeInTheDocument();
    });

    it("calls onChange with the selected option's value", () => {
      const { onChange } = setupUnlabelled();
      fireEvent.change(screen.getByRole("combobox", { name: "Event type" }), { target: { value: "corporate" } });
      expect(onChange).toHaveBeenCalledWith("corporate");
    });
  });
});
