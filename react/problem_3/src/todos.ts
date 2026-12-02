// TanStack Query v5: server state = cache + async lifecycle. Not the same thing as client state.
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

export type Todo = { id: string; title: string; done: boolean }

export const todosKey = ['todos'] as const

/** GET /api/todos -> Todo[]. Non-2xx -> throw Error(`HTTP ${status}`). */
export async function fetchTodos(): Promise<Todo[]> {
  // TODO: implement with fetch
  return []
}

/** POST /api/todos with JSON {title} -> the created Todo. Non-2xx -> throw Error(`HTTP ${status}`). */
export async function createTodo(title: string): Promise<Todo> {
  // TODO: implement with fetch (method, headers, body)
  return { id: '', title, done: false }
}

/** useQuery for the todo list (queryKey todosKey, staleTime 30s). */
export function useTodos() {
  // TODO: implement
  void useQuery
  return { data: undefined as Todo[] | undefined, isPending: true, isError: false, error: null as Error | null }
}

/** useMutation that adds a todo OPTIMISTICALLY:
 *  onMutate: cancel in-flight todos queries, snapshot the cache, append {id: `temp-${title}`, title, done: false},
 *            return the snapshot as context
 *  onError: roll the cache back to the snapshot
 *  onSettled: invalidate todosKey so the real list is refetched */
export function useAddTodo() {
  // TODO: implement
  void useMutation
  void useQueryClient
  return { mutate: (_title: string) => {}, mutateAsync: async (_title: string) => ({}) as Todo }
}
