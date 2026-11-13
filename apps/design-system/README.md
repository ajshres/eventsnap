# @eventsnap/design-system

The EventSnap design system, used by `apps/client` and `apps/guest`. Tokens and components come from the prototype in `eventsnap-mockups/`.

Every design-system change adds an entry to [CHANGELOG.md](CHANGELOG.md); breaking changes go under its Breaking heading.

## Browse it

```
make storybook      # or: pnpm storybook   → http://localhost:6006
```

Storybook shows the Foundations pages (colours, type, spacing, radius and sizes, read live from the token CSS) and every atom, molecule, organism and template. Each one has controls, an accessibility check and autodocs built from its props.

## How apps use it

Apps consume the **prebuilt** `dist/` folder only. Building or running an app never compiles or changes this package's source.

```ts
// main.tsx, once per app
import "@eventsnap/design-system/styles.css";

// anywhere
import { Button, FormField, PhoneLayout } from "@eventsnap/design-system";
```

`package.json` `exports` exposes only `dist/index.js`, its types and `dist/styles.css`, so deep imports are impossible.

After changing the design system, rebuild it:

```
make ds             # or: pnpm build:ds
pnpm --filter @eventsnap/design-system build:watch   # rebuild on every save while working on it
```

Docker builds it once when the `web` service starts.

## Tokens: base and semantic

All styling runs on CSS variables (`--es-*`) in two levels:

| File | Level | Examples | Who uses it |
|---|---|---|---|
| `src/styles/base-tokens.css` | **Base**: raw palette and scales | `--es-teal-600`, `--es-font-size-500`, `--es-space-4`, `--es-radius-3`, `--es-size-control-touch` | `theme.css`. Components may use the spacing, type, radius and size scales directly. |
| `src/styles/theme.css` | **Semantic**: what a value is for | `--es-color-bg-brand`, `--es-color-text-muted`, `--es-color-border-danger`, `--es-font-display` | Components, for every colour and font. |

**To re-theme**, override the semantic variables. Leave base tokens and components alone:

```css
[data-theme="midnight"] {
  --es-color-bg-canvas: var(--es-ink-900);
  --es-color-text-primary: var(--es-white);
}
```

### Type scale

Font sizes are a modular scale, like [typescale.com](https://typescale.com). There are two inputs in `base-tokens.css`:

```css
--es-font-size-base: 1rem;                            /* 16px */
--es-font-scale-ratio: var(--es-ratio-minor-third);   /* 1.2; presets from minor second to golden ratio */
```

Every step is `base × ratio^step`, computed with chained `calc()`:

| Token | Step | Size at 16px / 1.2 | Typography roles (`typography.css`) |
|---|---|---|---|
| `--es-font-size-1000` | 5 | 39.8px | display |
| `--es-font-size-900` | 4 | 33.2px | h1 |
| `--es-font-size-800` | 3 | 27.6px | h2 |
| `--es-font-size-700` | 2 | 23.0px | h3 |
| `--es-font-size-600` | 1 | 19.2px | h4, body-lg, touch controls |
| `--es-font-size-500` | 0 | 16px | h5, body, controls |
| `--es-font-size-400` | −1 | 13.3px | h6, body-sm, label, overline |
| `--es-font-size-300` | −2 | 11.1px | caption |

Each role (`--es-type-h1-size`, `-line-height`, `-weight`, `-family`, and so on) picks a step. Components use only roles. Change the base or ratio to rescale everything, or point a role at a different step.

An element with `data-type-scale` can set its own base or ratio, for example a large venue screen: `<div data-type-scale style="--es-font-scale-ratio: 1.333">`. Try other values on **Foundations → Typography** in Storybook.

`src/tokens.test.ts` enforces the rules: no raw hex values, base colours, font families, scale steps or px font sizes in component CSS. Component CSS may not contain hex or rgb values, base colour tokens or base font families, and every token it reads must exist.

## Atomic layers

| Layer | Contents | Rule |
|---|---|---|
| atoms | Button, Input, Label, Text, Heading, Eyebrow, Badge, Avatar, ProgressBar, Card | One element; imports no other layer. |
| molecules | FormField, Stat, UsageMeter | A few atoms doing one job. |
| organisms | AppHeader | A self-contained section of a screen. |
| templates | PhoneLayout (guest), DesktopLayout (client) | Page frames with slots, no data. |
| pages | **in the apps** (`src/pages/`) | Screens that fetch data and fill templates. |

A layer imports only from layers below it (`src/layers.test.ts`).

**What belongs here?** It needs no product data and no fetching. Organisms tied to one app's data live in that app's `src/organisms/` until both apps need them.

## Adding a component

1. Put `Name.tsx`, `Name.module.css` and `Name.stories.tsx` in a folder under the right layer, then export it from that layer's `index.ts`.
2. Keep props small. Have the component do the wiring for callers, the way `FormField` creates its own ids and aria attributes.
3. Use semantic tokens for colour and font, and scale tokens for size.
4. Test through props and what the user sees or hears (`src/components.test.tsx`), never class names.
5. Run `pnpm --filter @eventsnap/design-system test`, then `pnpm build:ds`.

## Exception: third-party brand artwork

Provider logos in `SignInProviders` (Google, Facebook, Microsoft) keep their brand colours as hex values inside inline, `aria-hidden` SVGs. Brand artwork must not follow our theme, so it is the one place colours are not tokens. Everything else uses tokens.

## Exception: QR code black and white

`QrCode` draws its modules as `#000` on a `#fff` background, as hex values, whatever the theme or the event accent (QR-2). Scanners need that contrast. The accent colour only appears on the optional frame around the code, passed through the `--es-qr-frame-accent` custom property, which is the one allowed dynamic style. Never put a logo inside the code.

## Router links

`EventCard` and `EmptySlotCard` render a plain `<a href>` by default. To get client-side navigation, wrap the app once in `LinkProvider` with a component that accepts `href`:

```tsx
import { Link } from "react-router-dom";
import { LinkProvider } from "@eventsnap/design-system";

<LinkProvider component={({ href, ...rest }) => <Link to={href} {...rest} />}>
  <App />
</LinkProvider>
```
