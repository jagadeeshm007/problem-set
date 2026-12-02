# Problem 1 — Zod 4: Validate at the Boundary, Infer Types

**React Day 1 · Easy-Medium · ~45m**

## Why
TypeScript types vanish at runtime. Form input, API responses, URL params and env vars are all `unknown` until validated.
Zod gives you one source of truth for the runtime check *and* the static type (`z.infer`). It's also what
`react-hook-form` (problem 4) and tRPC/TanStack Router use.

## Task — `src/schemas.ts`
`signupSchema` (transform, coerce, default, refine with a custom path), `paymentSchema` (discriminated union, which you also used
for Indian payment methods), `eventsResponseSchema` (string → Date transform, unknown keys stripped), and `parseOrErrors`
(map `issues` to `{ "events.1.count": "message" }`).

## Concepts
`z.object/string/number/enum/array/union` · `.trim().toLowerCase()` · `z.email()` (Zod 4 top-level format) · `z.coerce.number()` ·
`.int().min()` · `.default()` · `.optional()` · `.refine` / `.check` with `path` · `z.discriminatedUnion` · `z.iso.datetime()` + `.transform` ·
`safeParse` · `issue.path` · `z.infer`

<details><summary>Hint — confirm password</summary>

```ts
z.object({ ... }).refine((d) => d.password === d.confirmPassword, { message: "Passwords don't match", path: ['confirmPassword'] })
```
</details>

## Interview drill
1. Why validate API *responses* when the backend "already validates"? (contract drift, partial outages, versioning)
2. `parse` vs `safeParse`: where do you want each to throw?
3. How do Zod types flow into forms, API clients and tRPC without duplication?
