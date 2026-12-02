# CLAUDE.md: React track

Read `../CLAUDE.md` first. Specifics:

- One npm package at `react/` (`package.json` + lockfile). Vitest picks up `problem_*/tests/**/*.test.ts(x)`;
  `vitest.setup.ts` loads jest-dom matchers and cleans up DOM + localStorage after each test.
- Versions are newer than most training data: **TanStack Table v9** (`useTable`, `tableFeatures`, docs shipped in
  `node_modules/@tanstack/react-table/skills/`), Zod 4 (`z.email()`, `z.iso.datetime()`, `error` option), Vitest 5, TS 7,
  jest-dom 8, @hookform/resolvers 7. Read installed types/docs before suggesting APIs.
- Verify new tests in a tmpfs copy with `node_modules` (disk is nearly full); don't run `npm install` in the repo unless the user asks.

## Review rubric meanings
- **Idiomatic React**: derived state not duplicated, effects only for synchronization, stable references, keys, composition over props drilling.
- **Accessibility** (replaces concurrency): labels, roles, aria-* states, keyboard use; tests query by role/label.
- **Performance**: re-render discipline (selectors, memo where measured), virtualization for big lists, no waterfalls.
- **Types**: no `any` leaks, schema-inferred types, discriminated unions for state.

## Candidate new problems
TanStack Router with typed search params · React Server Components / Next.js App Router data fetching · Suspense + `use()` ·
`useInfiniteQuery` with a virtualized table (problems 3+5+7 combined) · a chart from ClickHouse-style aggregates (Recharts/visx) ·
WebSocket live updates with Query cache sync · Error boundaries + Sentry-style reporting.
