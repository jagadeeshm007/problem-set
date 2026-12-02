# React Track: 7 problems (familiarity, not a frontend bootcamp)

React 19 · TypeScript 7 · Zod 4 · Zustand 5 · TanStack Query 5 · TanStack Table 9 · react-hook-form 7 ·
Vitest 5 + Testing Library (jsdom). All tests run headless. No browser or dev server needed.

```bash
cd react
make setup          # npm install (~135 MB node_modules)
make test P=1       # or from the root: make test T=react P=1
make watch P=1      # re-run on save
make typecheck      # tsc --noEmit
```
Interview Q&A: [INTERVIEW.md](INTERVIEW.md)

| # | Problem | Library focus |
|---|---|---|
| 1 | [Zod 4: validate at the boundary](problem_1/question.md) | zod (transforms, coercion, discriminated unions, issue paths) |
| 2 | [Zustand cart store](problem_2/question.md) | zustand (selectors, persist, re-render discipline) |
| 3 | [TanStack Query: optimistic updates](problem_3/question.md) | @tanstack/react-query v5 |
| 4 | [Signup form](problem_4/question.md) | react-hook-form + zodResolver, accessibility |
| 5 | [Data table with sorting/search/paging](problem_5/question.md) | @tanstack/react-table **v9** (new API) |
| 6 | [Custom hooks: debounce, storage, abortable fetch](problem_6/question.md) | effects, cleanup, races |
| 7 | [List virtualization from scratch](problem_7/question.md) | windowing math (your 10k-row grid) |
