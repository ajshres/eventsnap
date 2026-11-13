import { render } from "@testing-library/react";
import {
  Badge, Button, ButtonLink, Card, Eyebrow, Heading, Inline, Input, Label, Select, Stack, Switch, Text, Textarea,
} from "./index";

// Type-level: atoms take no className or style (ADR 0005). Each directive must be needed,
// so while an atom still accepts the prop, typecheck reports "Unused '@ts-expect-error' directive".
export function _typeChecks() {
  return (
    <>
      {/* @ts-expect-error className is not a Button prop */}
      <Button className="x">a</Button>
      {/* @ts-expect-error style is not a Button prop */}
      <Button style={{}}>a</Button>
      {/* @ts-expect-error className is not a ButtonLink prop */}
      <ButtonLink to="/" className="x">a</ButtonLink>
      {/* @ts-expect-error style is not a ButtonLink prop */}
      <ButtonLink to="/" style={{}}>a</ButtonLink>
      {/* @ts-expect-error className is not an Input prop */}
      <Input className="x" />
      {/* @ts-expect-error style is not an Input prop */}
      <Input style={{}} />
      {/* @ts-expect-error className is not a Textarea prop */}
      <Textarea label="a" className="x" />
      {/* @ts-expect-error style is not a Textarea prop */}
      <Textarea label="a" style={{}} />
      {/* @ts-expect-error className is not a Select prop */}
      <Select className="x" label="l" options={[]} value="" onChange={() => {}} />
      {/* @ts-expect-error style is not a Select prop */}
      <Select style={{}} label="l" options={[]} value="" onChange={() => {}} />
      {/* @ts-expect-error className is not a Switch prop */}
      <Switch className="x" label="l" checked onChange={() => {}} />
      {/* @ts-expect-error style is not a Switch prop */}
      <Switch style={{}} label="l" checked onChange={() => {}} />
      {/* @ts-expect-error className is not a Label prop */}
      <Label className="x">a</Label>
      {/* @ts-expect-error style is not a Label prop */}
      <Label style={{}}>a</Label>
      {/* @ts-expect-error className is not a Text prop */}
      <Text className="x">a</Text>
      {/* @ts-expect-error style is not a Text prop */}
      <Text style={{}}>a</Text>
      {/* @ts-expect-error className is not a Heading prop */}
      <Heading level={2} className="x">a</Heading>
      {/* @ts-expect-error style is not a Heading prop */}
      <Heading level={2} style={{}}>a</Heading>
      {/* @ts-expect-error className is not an Eyebrow prop */}
      <Eyebrow className="x">a</Eyebrow>
      {/* @ts-expect-error style is not an Eyebrow prop */}
      <Eyebrow style={{}}>a</Eyebrow>
      {/* @ts-expect-error className is not a Badge prop */}
      <Badge className="x">a</Badge>
      {/* @ts-expect-error style is not a Badge prop */}
      <Badge style={{}}>a</Badge>
      {/* @ts-expect-error className is not a Card prop */}
      <Card className="x">a</Card>
      {/* @ts-expect-error style is not a Card prop */}
      <Card style={{}}>a</Card>
      {/* Controls: these already pass */}
      {/* @ts-expect-error className is not a Stack prop */}
      <Stack className="x" />
      {/* @ts-expect-error style is not a Stack prop */}
      <Stack style={{}} />
      {/* @ts-expect-error className is not an Inline prop */}
      <Inline className="x" />
      {/* @ts-expect-error style is not an Inline prop */}
      <Inline style={{}} />
    </>
  );
}

describe("atoms render with only their own props", () => {
  const atoms: [string, JSX.Element][] = [
    ["Button", <Button>a</Button>],
    ["ButtonLink", <ButtonLink to="/">a</ButtonLink>],
    ["Input", <Input aria-label="a" />],
    ["Textarea", <Textarea label="a"  />],
    ["Select", <Select label="a" options={[{ value: "1", label: "One" }]} value="1" onChange={() => {}} />],
    ["Switch", <Switch label="a" checked onChange={() => {}} />],
    ["Label", <Label>a</Label>],
    ["Text", <Text>a</Text>],
    ["Heading", <Heading level={2}>a</Heading>],
    ["Eyebrow", <Eyebrow>a</Eyebrow>],
    ["Badge", <Badge>a</Badge>],
    ["Card", <Card>a</Card>],
    ["Stack", <Stack>a</Stack>],
    ["Inline", <Inline>a</Inline>],
  ];

  it.each(atoms)("%s renders", (_name, element) => {
    const { container } = render(element);
    expect(container.firstElementChild).not.toBeNull();
  });
});
