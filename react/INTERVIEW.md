# React Interview Bank (React 19, TanStack, Zustand)

<details><summary>1. What triggers a re-render? How do you prevent unnecessary ones? → P2, P7</summary>

State/props/context changes in that component or a parent. Prevent them with granular state, store selectors (Zustand), memoizing expensive
children (`memo`, `useMemo`, `useCallback`, or the React Compiler), stable references, and moving state down or lifting content up.
</details>

<details><summary>2. Server state vs client state → P2, P3</summary>

Server state is a cache of remote data (stale, shared, needs refetch/dedupe/retry): use TanStack Query. Client state is UI-owned (filters, modals,
cart before checkout): use useState/Zustand/URL. Mixing them causes sync bugs.
</details>

<details><summary>3. staleTime vs gcTime in TanStack Query → P3</summary>

staleTime: how long data counts as fresh (no refetch on mount/focus). gcTime: how long unused cache entries stay in memory before garbage collection.
</details>

<details><summary>4. Implement an optimistic update correctly → P3</summary>

onMutate: cancelQueries, snapshot, set optimistic data, return the snapshot; onError: restore it; onSettled: invalidate. Cancel first, or an
in-flight refetch overwrites your optimistic state.
</details>

<details><summary>5. useEffect pitfalls → P6</summary>

Missing deps (stale closures), effects for derived state (compute during render instead), no cleanup (leaks, races), fetching without
abort/ignore flags, effects running twice in StrictMode dev (exposes missing cleanup).
</details>

<details><summary>6. Controlled vs uncontrolled forms; why react-hook-form? → P4</summary>

Controlled = React state per keystroke (simple, can be slow for big forms). RHF registers uncontrolled inputs and reads them via refs:
fewer re-renders, plus schema validation through resolvers (Zod).
</details>

<details><summary>7. How does list virtualization work? → P7</summary>

Render only the rows in the viewport (+ overscan) inside a spacer with the full height; position rows absolutely by offset; compute the range
from scrollTop. Variable heights need prefix sums plus measurement (ResizeObserver).
</details>

<details><summary>8. Keys: why not use the index?</summary>

Keys identify items across renders. Index keys break when items are inserted, removed or reordered: state and DOM get attached to the wrong item.
</details>

<details><summary>9. React 19: what's new that matters? </summary>

Actions (`useActionState`, form actions), `useOptimistic`, `use()` for promises/context, ref as a prop, document metadata,
the React Compiler (automatic memoization), Server Components in frameworks like Next.js.
</details>

<details><summary>10. Accessibility basics interviewers check → P4, P5</summary>

Semantic elements, labels tied to inputs, `aria-invalid` + `role="alert"` for errors, `aria-sort` on sortable headers, keyboard operability,
focus management, and tests that query by role/label.
</details>
