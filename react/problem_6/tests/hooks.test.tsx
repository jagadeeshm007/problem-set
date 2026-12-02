import { act, renderHook, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { useDebounce, useFetch, useLocalStorage, usePrevious } from '../src/hooks'

afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

describe('useDebounce', () => {
  it('only emits after the value settles', () => {
    vi.useFakeTimers()
    const { result, rerender } = renderHook(({ v }) => useDebounce(v, 300), { initialProps: { v: 'a' } })
    expect(result.current).toBe('a')
    rerender({ v: 'ab' })
    act(() => vi.advanceTimersByTime(200))
    rerender({ v: 'abc' })
    act(() => vi.advanceTimersByTime(200))
    expect(result.current).toBe('a')
    act(() => vi.advanceTimersByTime(100))
    expect(result.current).toBe('abc')
  })
})

describe('useLocalStorage', () => {
  it('reads, writes and supports updaters', () => {
    localStorage.setItem('theme', JSON.stringify('dark'))
    const { result } = renderHook(() => useLocalStorage('theme', 'light'))
    expect(result.current[0]).toBe('dark')
    act(() => result.current[1]('light'))
    expect(localStorage.getItem('theme')).toBe('"light"')
    const counter = renderHook(() => useLocalStorage('count', 0))
    act(() => counter.result.current[1]((n) => n + 1))
    act(() => counter.result.current[1]((n) => n + 1))
    expect(counter.result.current[0]).toBe(2)
  })

  it('falls back on bad JSON and follows other tabs', () => {
    localStorage.setItem('prefs', '{oops')
    const { result } = renderHook(() => useLocalStorage('prefs', { compact: false }))
    expect(result.current[0]).toEqual({ compact: false })
    act(() => {
      localStorage.setItem('prefs', JSON.stringify({ compact: true }))
      window.dispatchEvent(new StorageEvent('storage', { key: 'prefs', newValue: JSON.stringify({ compact: true }) }))
    })
    expect(result.current[0]).toEqual({ compact: true })
  })
})

describe('useFetch', () => {
  it('goes idle -> loading -> success', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify({ dau: 1200 }), { status: 200 })))
    const { result, rerender } = renderHook(({ url }) => useFetch<{ dau: number }>(url), { initialProps: { url: null as string | null } })
    expect(result.current).toEqual({ status: 'idle' })
    rerender({ url: '/api/dau' })
    expect(result.current.status).toBe('loading')
    await waitFor(() => expect(result.current).toEqual({ status: 'success', data: { dau: 1200 } }))
  })

  it('reports HTTP errors', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => new Response('nope', { status: 502 })))
    const { result } = renderHook(() => useFetch('/api/x'))
    await waitFor(() => expect(result.current).toEqual({ status: 'error', error: 'HTTP 502' }))
  })

  it('aborts stale requests and ignores their results', async () => {
    const signals: AbortSignal[] = []
    const resolvers: Record<string, (r: Response) => void> = {}
    vi.stubGlobal('fetch', vi.fn((url: string, init?: RequestInit) => {
      signals.push(init!.signal!)
      return new Promise<Response>((resolve) => (resolvers[url] = resolve))
    }))
    const { result, rerender, unmount } = renderHook(({ url }) => useFetch<string>(url), { initialProps: { url: '/slow' } })
    rerender({ url: '/fast' })
    expect(signals[0].aborted).toBe(true)
    await act(async () => resolvers['/fast'](new Response(JSON.stringify('fast'))))
    await waitFor(() => expect(result.current).toEqual({ status: 'success', data: 'fast' }))
    await act(async () => resolvers['/slow'](new Response(JSON.stringify('slow'))))
    expect(result.current).toEqual({ status: 'success', data: 'fast' })
    unmount()
    expect(signals[1].aborted).toBe(true)
  })
})

describe('usePrevious', () => {
  it('lags one render behind', () => {
    const { result, rerender } = renderHook(({ v }) => usePrevious(v), { initialProps: { v: 1 } })
    expect(result.current).toBeUndefined()
    rerender({ v: 2 })
    expect(result.current).toBe(1)
    rerender({ v: 5 })
    expect(result.current).toBe(2)
  })
})
