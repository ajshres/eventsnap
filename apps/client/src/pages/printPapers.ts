export type Layout = "card" | "sheet" | "sign" | "stickers";
export type Paper = "a6" | "4x6" | "5x7" | "a5" | "a4" | "letter" | "a3" | "tabloid";

type PaperOption = { value: Paper; title: string; hint: string };

const A4: PaperOption = { value: "a4", title: "print.paperA4", hint: "print.paperA4Hint" };
const LETTER: PaperOption = { value: "letter", title: "print.paperLetter", hint: "print.paperLetterHint" };

export const PRINT_PAPERS: Record<Layout, { options: PaperOption[]; letterDefault: Paper; otherDefault: Paper }> = {
  card: {
    options: [
      { value: "a6", title: "print.paperA6", hint: "print.paperA6Hint" },
      { value: "4x6", title: "print.paper4x6", hint: "print.paper4x6Hint" },
      { value: "5x7", title: "print.paper5x7", hint: "print.paper5x7Hint" },
      { value: "a5", title: "print.paperA5", hint: "print.paperA5Hint" },
      { ...A4, hint: "print.paperA4CardHint" },
      { ...LETTER, hint: "print.paperLetterCardHint" },
    ],
    letterDefault: "4x6",
    otherDefault: "a6",
  },
  sheet: { options: [A4, LETTER], letterDefault: "letter", otherDefault: "a4" },
  sign: {
    options: [
      A4,
      LETTER,
      { value: "a3", title: "print.paperA3", hint: "print.paperA3Hint" },
      { value: "tabloid", title: "print.paperTabloid", hint: "print.paperTabloidHint" },
    ],
    letterDefault: "letter",
    otherDefault: "a4",
  },
  stickers: { options: [A4, LETTER], letterDefault: "letter", otherDefault: "a4" },
};

const LETTER_REGIONS = ["US", "CA", "MX", "PH"];

export function defaultPaper(layout: Layout, language: string): Paper {
  const region = language.split(/[-_]/)[1]?.toUpperCase();
  const config = PRINT_PAPERS[layout];
  return region && LETTER_REGIONS.includes(region) ? config.letterDefault : config.otherDefault;
}
