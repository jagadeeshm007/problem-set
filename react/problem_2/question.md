# Problem 2 — Zustand: Global State, Selectors, Persistence

**React Day 1 · Easy-Medium · ~45m**

## Why it matters
Zustand is a popular lightweight store. The interview follow-ups are about **re-render discipline** (selectors, stable
actions), immutability, persistence, and "when *not* to use a global store" (server state belongs in TanStack Query,
problem 3).

## Task
- `src/cartStore.ts`: actions (immutable updates), `persist` middleware (`localStorage` key `cart`), selectors, `formatINR`
- `src/CartBadge.tsx`: two components that subscribe with selectors. `ClearButton` must render **once** even as items change.

## Concepts
`create` + `persist`/`createJSONStorage` · `set((s) => ...)` immutable updates · selectors & equality ·
`useStore.getState()` outside React · money as integer paise · `Intl.NumberFormat('en-IN', {style:'currency', currency:'INR'})`

## Interview drill
1. Zustand vs Context vs Redux Toolkit: what problem does each solve, and how do re-renders differ?
2. Why does `useCart((s) => ({ count: ..., total: ... }))` cause infinite or extra re-renders, and how does `useShallow` fix it?
3. What should never go in a global client store? (server cache data, form state, URL state)
