# 0007. i18n with react-i18next, English and Nepali

- Status: Accepted
- Date: 2026-11-11

## Context

Guests in Nepal may prefer Nepali (the prototype has a Nepali table card). Adding translations after text is hard-coded is costly.

## Decision

- **Library:** `react-i18next` in both apps, starting with English and Nepali. The guest app needs both from the start; the client app can ship English first.
- **No hard-coded user-facing text** in components.
- **Design-system components** take their text as props or translation keys, never fixed English (for example UsageMeter's "1 of 2 events used").

## Consequences

- Every new screen adds its translation keys.
- The design system needs a way to receive translated text (task T-012).
