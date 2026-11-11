# Guest app

`pnpm --filter guest build` type-checks, builds with Vite, then runs `scripts/check-bundle.mjs`, which fails the build when the gzipped JavaScript in `dist/assets` exceeds the 150 KB budget (NFR-1). Override with `GUEST_JS_BUDGET_KB`.
