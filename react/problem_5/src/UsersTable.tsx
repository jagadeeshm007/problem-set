// TanStack Table v9 (headless): sorting + global search + pagination.
// v9 changed the API: `useTable` (not useReactTable) and EXPLICIT feature registration with tableFeatures().
// Read node_modules/@tanstack/react-table/skills/getting-started/SKILL.md (shipped with the package).
import { useTable } from '@tanstack/react-table'

export type User = { name: string; email: string; city: string; signups: number }

/** Requirements (tested):
 *  - <table> with header cells Name, Email, City, Signups. Each header is a <button> that toggles sorting
 *    (asc → desc → asc…); the <th> has aria-sort "ascending" | "descending" | "none"
 *  - an input labelled "Search" filters across all columns (case-insensitive substring)
 *  - 5 rows per page; "Previous"/"Next" buttons disabled at the ends; text "Page X of Y" (Y >= 1)
 *  - changing the search goes back to page 1
 *  Note: numeric columns sort DESCENDING first by default in TanStack Table. Set `sortDescFirst: false`.
 *  Keep `features` and `columns` at MODULE scope (stable references), not inside the component. */
export function UsersTable({ users }: { users: User[] }) {
  // TODO: implement
  void useTable
  void users
  return <table />
}
