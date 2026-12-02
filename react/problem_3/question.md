# Problem 3 — TanStack Query: Server State, Errors, Optimistic Updates

**React Day 2 · Medium · ~1h**

## Why
TanStack Query is on your resume, and your dashboards serve enterprise clients. The deep questions: query keys,
staleTime vs gcTime, retries, and especially **optimistic updates with rollback**, where most implementations have race bugs.

## Task — `src/todos.ts`
`fetchTodos`/`createTodo` (fetch + HTTP error handling), `useTodos` (useQuery), `useAddTodo` (useMutation with the exact
optimistic lifecycle in the doc comment). Tests stub `fetch` and pause the POST so they can observe the optimistic state.

## Concepts
Query keys · `staleTime` vs `gcTime` · `isPending` vs `isFetching` · `queryClient.cancelQueries`, `getQueryData`, `setQueryData`,
`invalidateQueries` · mutation lifecycle (`onMutate` → `onError`/`onSuccess` → `onSettled`) · context for rollback · why you cancel
in-flight queries before an optimistic write

<details><summary>Hint — the canonical pattern</summary>

```ts
onMutate: async (title) => {
  await qc.cancelQueries({ queryKey: todosKey })
  const previous = qc.getQueryData<Todo[]>(todosKey)
  qc.setQueryData<Todo[]>(todosKey, (old = []) => [...old, { id: `temp-${title}`, title, done: false }])
  return { previous }
},
onError: (_e, _v, ctx) => qc.setQueryData(todosKey, ctx?.previous),
onSettled: () => qc.invalidateQueries({ queryKey: todosKey }),
```
</details>

## Interview drill
1. Why shouldn't server data live in Zustand/Redux?
2. What happens if a background refetch lands *during* your optimistic update, without `cancelQueries`?
3. How would you paginate 10k-row analytics tables? (`useInfiniteQuery`, server pagination, `placeholderData: keepPreviousData`)
