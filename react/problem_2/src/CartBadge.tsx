import { useCart } from './cartStore'

/** Shows the item count and total, e.g. <span aria-label="cart">3 items · ₹1,234.56</span>.
 *  "1 item" (singular) and "0 items". Subscribe with SELECTORS, not the whole store. */
export function CartBadge({ onRender }: { onRender?: () => void }) {
  onRender?.()
  // TODO: implement
  void useCart
  return <span aria-label="cart" />
}

/** Renders ONLY the clear button. It must not re-render when items change:
 *  select just the `clear` action (actions are stable). */
export function ClearButton({ onRender }: { onRender?: () => void }) {
  onRender?.()
  // TODO: implement
  return <button type="button">Clear cart</button>
}
