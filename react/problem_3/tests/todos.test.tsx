import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act, renderHook, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { type Todo, todosKey, useAddTodo, useTodos } from '../src/todos'

let server: Todo[]
let failNextPost = false
let postGate: Promise<void> = Promise.resolve()

function json(status: number, body: unknown) {
  return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })
}

beforeEach(() => {
  server = [{ id: '1', title: 'Write Dockerfile', done: true }]
  failNextPost = false
  postGate = Promise.resolve()
  vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
    if (url !== '/api/todos') return json(404, {})
    if (!init || !init.method || init.method === 'GET') return json(200, server)
    await postGate
    if (failNextPost) return json(500, { error: 'boom' })
    const { title } = JSON.parse(String(init.body))
    const todo = { id: String(server.length + 1), title, done: false }
    server = [...server, todo]
    return json(201, todo)
  }))
})

afterEach(() => vi.unstubAllGlobals())

function setup() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } })
  const wrapper = ({ children }: { children: ReactNode }) => <QueryClientProvider client={client}>{children}</QueryClientProvider>
  return { client, wrapper }
}

describe('useTodos', () => {
  it('loads the list', async () => {
    const { wrapper } = setup()
    const { result } = renderHook(() => useTodos(), { wrapper })
    expect(result.current.isPending).toBe(true)
    await waitFor(() => expect(result.current.data).toEqual(server))
  })

  it('surfaces HTTP errors', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => json(503, {})))
    const { wrapper } = setup()
    const { result } = renderHook(() => useTodos(), { wrapper })
    await waitFor(() => expect(result.current.isError).toBe(true))
    expect(result.current.error?.message).toBe('HTTP 503')
  })
})

describe('useAddTodo', () => {
  it('is optimistic, then syncs with the server', async () => {
    const { client, wrapper } = setup()
    const { result } = renderHook(() => ({ todos: useTodos(), add: useAddTodo() }), { wrapper })
    await waitFor(() => expect(result.current.todos.data).toHaveLength(1))

    let release!: () => void
    postGate = new Promise<void>((r) => (release = r))
    act(() => result.current.add.mutate('Write Helm chart'))

    await waitFor(() =>
      expect(client.getQueryData<Todo[]>(todosKey)?.map((t) => t.id)).toEqual(['1', 'temp-Write Helm chart']),
    )
    expect(vi.mocked(fetch)).toHaveBeenCalledWith('/api/todos', expect.objectContaining({
      method: 'POST', body: JSON.stringify({ title: 'Write Helm chart' }),
    }))

    release()
    await waitFor(() => expect(client.getQueryData<Todo[]>(todosKey)?.map((t) => t.id)).toEqual(['1', '2']))
  })

  it('rolls back on failure', async () => {
    const { client, wrapper } = setup()
    const { result } = renderHook(() => ({ todos: useTodos(), add: useAddTodo() }), { wrapper })
    await waitFor(() => expect(result.current.todos.data).toHaveLength(1))

    failNextPost = true
    let release!: () => void
    postGate = new Promise<void>((r) => (release = r))
    act(() => result.current.add.mutate('Doomed'))
    await waitFor(() => expect(client.getQueryData<Todo[]>(todosKey)).toHaveLength(2))
    release()
    await waitFor(() => expect(client.getQueryData<Todo[]>(todosKey)?.map((t) => t.title)).toEqual(['Write Dockerfile']))
  })
})
