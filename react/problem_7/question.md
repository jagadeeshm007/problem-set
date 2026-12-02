# Problem 7 — List Virtualization from Scratch

**React Day 4 · Medium · ~1h15m**

## Why this one is for you
Your resume: *"a reusable virtualized rendering library for data grids of 10,000+ rows."* Expect: "How does it work? What's
overscan for? Variable row heights? Accessibility? Why not just paginate?" Rebuilding the core (range math + absolute
positioning + a spacer) makes the answers precise. Then compare with TanStack Virtual.

## Task — `src/virtual.tsx`
`computeRange` (fixed heights, with clamping and overscan), `buildOffsets` + `findStartIndex` (variable heights, binary search),
and the `<VirtualList>` component (spacer + absolutely positioned rows + scroll handling + `aria-rowindex`).

## Concepts
Windowing math · overscan (prevent blank flashes during fast scroll) · prefix sums + binary search · layout with a spacer element ·
`onScroll` + `requestAnimationFrame` throttling (stretch) · `content-visibility: auto` as a CSS-only alternative ·
accessibility (`aria-rowcount`/`aria-rowindex`; screen readers and find-in-page only see rendered rows)

## Interview drill
1. Why does dynamic row height make virtualization hard, and how does measuring with `ResizeObserver` help?
2. Virtualization vs pagination vs infinite scroll: UX, SEO, accessibility, and memory trade-offs.
3. Where does the time go when rendering 10k rows without virtualization? (React reconciliation, DOM nodes, layout/paint)

## Stretch
- Variable-height `<VirtualList>` using your `buildOffsets`/`findStartIndex`.
- Replace your component with `@tanstack/react-virtual` and compare APIs.
