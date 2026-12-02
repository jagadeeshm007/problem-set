# Problem 5 — TanStack Table v9: Sorting, Search, Pagination (headless + accessible)

**React Day 3 · Medium · ~1h15m**

## Why this one is for you
You built data grids for 10,000+ rows. TanStack Table **v9** (2026) changed the API: `useTable` replaces `useReactTable`, and
features and row models are registered **explicitly** with `tableFeatures({...})`, which makes them tree-shakeable. Learning v9 now
puts you ahead. The package ships its own docs: `react/node_modules/@tanstack/react-table/skills/` and
`node_modules/@tanstack/table-core/skills/table-features/`.

## Task — `src/UsersTable.tsx`
Sorting with `aria-sort`, a global search input, and client pagination (5 per page), per the doc comment.

## Concepts
Headless UI (logic vs markup) · `tableFeatures({ rowSortingFeature, sortedRowModel: createSortedRowModel(), sortFns: {...},
columnFilteringFeature, globalFilteringFeature, filteredRowModel: createFilteredRowModel(), filterFns: {...}, rowPaginationFeature,
paginatedRowModel: createPaginatedRowModel() })` · `createColumnHelper` · `table.FlexRender` · `header.column.getToggleSortingHandler()` /
`getIsSorted()` · `table.setGlobalFilter` · `nextPage`/`previousPage`/`getCanNextPage`/`getPageCount` · stable inputs (module scope)

<details><summary>Hint — feature registration</summary>

```ts
import { createColumnHelper, createFilteredRowModel, createPaginatedRowModel, createSortedRowModel, columnFilteringFeature,
  filterFn_includesString, globalFilteringFeature, rowPaginationFeature, rowSortingFeature, sortFn_alphanumeric, sortFn_basic,
  tableFeatures, useTable } from '@tanstack/react-table'

const features = tableFeatures({
  rowSortingFeature, sortedRowModel: createSortedRowModel(), sortFns: { alphanumeric: sortFn_alphanumeric, basic: sortFn_basic },
  columnFilteringFeature, globalFilteringFeature, filteredRowModel: createFilteredRowModel(), filterFns: { includesString: filterFn_includesString },
  rowPaginationFeature, paginatedRowModel: createPaginatedRowModel(),
})
```
</details>

## Interview drill
1. What does "headless" buy you vs AG Grid or MUI DataGrid?
2. Client vs server sorting/filtering/pagination: where's the cutoff, and what changes (`manualPagination`, `rowCount`)?
3. 100k rows: what do you combine with the table? (virtualization, problem 7 / TanStack Virtual; server-side models)
