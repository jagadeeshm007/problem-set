// Custom hooks that come up in React interviews: they test effects, cleanup, refs and closures.
import { useEffect, useReducer, useRef, useState } from 'react'

/** Returns `value` after it has stopped changing for `delayMs`. Clears the pending timer on change/unmount. */
export function useDebounce<T>(value: T, delayMs: number): T {
  // TODO: implement
  void useEffect
  void useState
  return value
}

/** Like useState but synced to localStorage (JSON). Reads the initial value lazily; falls back to
 *  `initial` if the key is missing or holds invalid JSON. Also updates when ANOTHER tab changes the key
 *  (listen to the window "storage" event). The setter accepts a value or an updater function. */
export function useLocalStorage<T>(key: string, initial: T): [T, (v: T | ((prev: T) => T)) => void] {
  // TODO: implement
  return [initial, () => {}]
}

export type FetchState<T> =
  | { status: 'idle' }
  | { status: 'loading' }
  | { status: 'success'; data: T }
  | { status: 'error'; error: string }

/** Fetch JSON from `url` (null = idle) using a useReducer state machine.
 *  When url changes or the component unmounts, ABORT the in-flight request (AbortController) and never
 *  dispatch results of an aborted/stale request. Non-2xx -> error "HTTP <status>". */
export function useFetch<T>(url: string | null): FetchState<T> {
  // TODO: implement
  void useReducer
  return { status: 'idle' }
}

/** The value from the previous render (undefined on the first render). */
export function usePrevious<T>(value: T): T | undefined {
  // TODO: implement
  void useRef
  return undefined
}
