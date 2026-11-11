// Frontend rules for client and guest (docs/design-system-architecture.md, section 7).
// The design system has its own rules, enforced by its tests.
import tseslint from "typescript-eslint";
import react from "eslint-plugin-react";
import globals from "globals";

const DS = "Styling comes from @eventsnap/design-system. File a [ds] task in TASKS.md instead (docs/design-system-architecture.md, section 8).";

export default tseslint.config(
  { ignores: ["**/dist/**", "**/node_modules/**", "apps/design-system/**", "**/vite.config.ts"] },
  {
    files: ["apps/client/src/**/*.{ts,tsx}", "apps/guest/src/**/*.{ts,tsx}"],
    extends: [tseslint.configs.recommended],
    plugins: { react },
    languageOptions: { globals: globals.browser },
    settings: { react: { version: "18.3" } },
    rules: {
      // Layout goes in CSS Modules; nothing inline.
      "react/forbid-dom-props": ["error", { forbid: [{ propName: "style", message: `No inline styles. Put layout in a CSS Module. ${DS}` }] }],
      // Never restyle a component; wrap it in your own element to position it.
      "react/forbid-component-props": [
        "error",
        {
          forbid: [
            { propName: "className", message: `Don't style components. Wrap the component in an element to position it. ${DS}` },
            { propName: "style", message: `Don't style components. ${DS}` },
          ],
        },
      ],
      "no-restricted-imports": [
        "error",
        {
          patterns: [
            {
              regex: "^(?!@eventsnap/design-system/styles\\.css$)(?!.*\\.module\\.css$).*\\.(css|scss|sass|less)$",
              message: "Only CSS Modules (*.module.css) with layout rules are allowed in apps.",
            },
            { regex: "\\.module\\.(scss|sass|less)$", message: "Use plain CSS Modules (*.module.css)." },
            { regex: "^(styled-components|@emotion/.*|@stitches/.*|@vanilla-extract/.*|tailwindcss)$", message: `No CSS-in-JS or utility CSS. ${DS}` },
            { regex: "^@eventsnap/design-system/(?!styles\\.css$)", message: "Import from @eventsnap/design-system only." },
          ],
        },
      ],
      // Components never call fetch; requests live in src/api/.
      "no-restricted-globals": ["error", { name: "fetch", message: "Call the API through hooks and functions in src/api/ (ADR 0006)." }],
    },
  },
  {
    files: ["apps/client/src/api/**/*.ts", "apps/guest/src/api/**/*.ts"],
    rules: { "no-restricted-globals": "off" },
  },
);
