# Problem 6 — Custom Hooks: Effects, Cleanup, Race Conditions

**React Day 3 · Medium · ~1h**

## Why
"Write a `useDebounce`" and "fix this fetch race condition" are standard frontend interview tasks. They test whether you
understand effect cleanup, stale closures, refs vs state, and AbortController.

## Task — `src/hooks.ts`
`useDebounce`, `useLocalStorage` (lazy init, bad-JSON fallback, cross-tab sync), `useFetch` (`useReducer` state machine +
abort + stale-result protection), `usePrevious`.

## Concepts
`useEffect` cleanup ordering · lazy `useState(() => ...)` · `useReducer` for explicit states (discriminated unions in TS) ·
`AbortController` · the `storage` event · `useRef` for mutable values that don't trigger renders · fake timers in tests

## Interview drill
1. Why does a debounced callback often capture stale state, and how does `useRef` / `useEffectEvent` help?
2. In React 18/19 StrictMode, effects run twice in dev. What does that catch?
3. When would you reach for TanStack Query instead of `useFetch`? (caching, dedupe, retries; almost always)
