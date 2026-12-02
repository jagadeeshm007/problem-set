import { act, fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { CartBadge, ClearButton } from '../src/CartBadge'
import { formatINR, selectCount, selectTotal, useCart } from '../src/cartStore'

const tea = { id: 'tea', name: 'Masala Chai', price: 4900 }
const samosa = { id: 'samosa', name: 'Samosa', price: 2500 }

beforeEach(() => {
  act(() => useCart.getState().clear())
})

describe('store actions', () => {
  it('adds, merges, updates and removes', () => {
    const s = useCart.getState
    s().add(tea)
    s().add(tea, 2)
    s().add(samosa)
    expect(s().items).toEqual([{ ...tea, qty: 3 }, { ...samosa, qty: 1 }])
    s().setQty('tea', 5)
    expect(selectCount(s())).toBe(6)
    expect(selectTotal(s())).toBe(5 * 4900 + 2500)
    s().setQty('samosa', 0)
    expect(s().items.map((i) => i.id)).toEqual(['tea'])
    s().remove('tea')
    expect(s().items).toEqual([])
  })

  it('never mutates previous state', () => {
    useCart.getState().add(tea)
    const before = useCart.getState().items
    useCart.getState().add(tea)
    expect(before[0].qty).toBe(1)
    expect(useCart.getState().items).not.toBe(before)
  })

  it('persists to localStorage under "cart"', () => {
    useCart.getState().add(samosa, 2)
    const saved = JSON.parse(localStorage.getItem('cart') ?? '{}')
    expect(saved.state.items).toEqual([{ ...samosa, qty: 2 }])
  })
})

describe('formatINR', () => {
  it('uses Indian grouping', () => {
    expect(formatINR(123456)).toBe('₹1,234.56')
    expect(formatINR(1234567800)).toBe('₹1,23,45,678.00')
    expect(formatINR(0)).toBe('₹0.00')
  })
})

describe('components', () => {
  it('CartBadge shows count and total', () => {
    render(<CartBadge />)
    expect(screen.getByLabelText('cart')).toHaveTextContent('0 items · ₹0.00')
    act(() => useCart.getState().add(tea))
    expect(screen.getByLabelText('cart')).toHaveTextContent('1 item · ₹49.00')
    act(() => useCart.getState().add(samosa, 2))
    expect(screen.getByLabelText('cart')).toHaveTextContent('3 items · ₹99.00')
  })

  it('ClearButton clears and does not re-render on item changes', () => {
    const renders = vi.fn()
    render(<ClearButton onRender={renders} />)
    act(() => useCart.getState().add(tea))
    act(() => useCart.getState().add(samosa))
    expect(renders).toHaveBeenCalledTimes(1)
    fireEvent.click(screen.getByRole('button', { name: 'Clear cart' }))
    expect(useCart.getState().items).toEqual([])
  })
})
