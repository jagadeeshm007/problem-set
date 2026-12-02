// Zustand 5: a global cart store with actions, derived selectors and persistence.
import { create } from 'zustand'

export type Product = { id: string; name: string; price: number } // price in paise (integer!)
export type CartItem = Product & { qty: number }

export type CartState = {
  items: CartItem[]
  add: (p: Product, qty?: number) => void // adds qty (default 1); existing item -> increase qty
  setQty: (id: string, qty: number) => void // qty <= 0 removes the item
  remove: (id: string) => void
  clear: () => void
}

// TODO: create the store with `create<CartState>()(persist(..., { name: 'cart' }))`
// so it survives reloads (localStorage key "cart"). Never mutate state; return new arrays/objects.
export const useCart = create<CartState>()(() => ({
  items: [],
  add: () => {},
  setQty: () => {},
  remove: () => {},
  clear: () => {},
}))

// Selectors: pure functions of state. Components subscribe with useCart(selectCount) so they
// re-render only when THAT value changes.
export const selectCount = (s: CartState): number => {
  // TODO: total quantity
  return 0
}

export const selectTotal = (s: CartState): number => {
  // TODO: sum of price * qty (paise)
  return 0
}

/** Format paise as Indian rupees: 123456 -> "₹1,234.56" (use Intl.NumberFormat("en-IN")). */
export function formatINR(paise: number): string {
  // TODO: implement
  return ''
}
