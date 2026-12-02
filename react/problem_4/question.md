# Problem 4 — Forms with react-hook-form + Zod (accessible, async)

**React Day 2 · Medium · ~1h**

## Why
Forms are where frontend bugs live: validation drift between client and server, double submits, inaccessible errors.
RHF + Zod gives you one schema, uncontrolled inputs (fast), and typed submit data.

## Task — `src/SignupForm.tsx`
The schema is given. Build the form to the spec in the doc comment. Tests drive it like a user would (`user-event`).

## Concepts
`useForm({ resolver: zodResolver(schema), defaultValues })` · `register` · `formState: { errors, isSubmitting, isSubmitSuccessful }` ·
`handleSubmit` with async handlers · `reset` · `aria-invalid` / `role="alert"` / `role="status"` · labels via `htmlFor`/`id` ·
Testing Library queries by role/label (how users perceive the UI)

## Interview drill
1. Controlled vs uncontrolled inputs: why is RHF fast on big forms?
2. How do you prevent double submission? (disabled + isSubmitting; idempotency keys on the server, your Go problem 21!)
3. How do you share the Zod schema between frontend and backend? (monorepo package, or generate from OpenAPI/JSON Schema)
