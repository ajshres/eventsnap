// Layout-only CSS for client and guest (docs/design-system-architecture.md, section 4.2).
const DS = "Apps may only write layout CSS. Visual styling comes from @eventsnap/design-system; file a [ds] task in TASKS.md.";

export const mediaRule = {
  "media-feature-name-value-allowed-list": [
    { "/(width|height)$/": ["/^(?!.*\\d)/"] },
    { message: "Use a named breakpoint such as @media (--es-narrow), not a raw px width or height (ADR 0005)." },
  ],
};

/** @type {import("stylelint").Config} */
export default {
  rules: {
    ...mediaRule,
    "property-allowed-list": [
      [
        "display",
        "/^flex/",
        "/^grid/",
        "gap",
        "row-gap",
        "column-gap",
        "/^align-/",
        "/^justify-/",
        "/^place-/",
        "order",
        "/^margin/",
        "/^padding/",
        "width",
        "height",
        "/^(min|max)-(width|height|inline-size|block-size)$/",
        "inline-size",
        "block-size",
        "/^inset/",
        "position",
        "top",
        "right",
        "bottom",
        "left",
        "z-index",
        "/^overflow/",
        "aspect-ratio",
        "box-sizing",
        "/^container/",
        // Local layout variables are fine; --es-* tokens are read, never assigned (themes live in the design system).
        "/^--(?!es-)/",
      ],
      {
        message: (property) =>
          property.startsWith("--es-")
            ? `Apps must not assign ${property}. Read tokens with var(); themes live in the design system.`
            : `"${property}" is not a layout property. ${DS}`,
      },
    ],
    // Spacing must use tokens: var(--es-space-*). Zero is fine.
    "declaration-property-value-disallowed-list": [
      { "/^(gap|row-gap|column-gap|margin|padding|inset)/": ["/(^|[\\s(,])-?\\d*\\.?\\d+(px|rem|em)\\b/"] },
      { message: (property) => `Use spacing tokens (var(--es-space-*)) for "${property}".` },
    ],
    "declaration-no-important": true,
    "selector-pseudo-class-disallowed-list": [["global"], { message: "No :global. Keep layout scoped to the module." }],
    "at-rule-disallowed-list": [["import", "font-face", "keyframes"], { message: DS }],
    "color-no-hex": true,
  },
};
