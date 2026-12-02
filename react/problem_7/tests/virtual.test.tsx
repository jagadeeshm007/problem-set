import { fireEvent, render, screen, within } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { buildOffsets, computeRange, findStartIndex, VirtualList } from '../src/virtual'

describe('computeRange', () => {
  const base = { viewportHeight: 300, rowHeight: 30, count: 10_000 }
  it('top of the list', () => {
    expect(computeRange({ ...base, scrollTop: 0, overscan: 0 })).toEqual({ start: 0, end: 10, offsetTop: 0, totalHeight: 300_000 })
    expect(computeRange({ ...base, scrollTop: 0, overscan: 3 })).toEqual({ start: 0, end: 13, offsetTop: 0, totalHeight: 300_000 })
  })
  it('middle, with a partially visible row', () => {
    expect(computeRange({ ...base, scrollTop: 615, overscan: 2 })).toEqual({ start: 18, end: 33, offsetTop: 540, totalHeight: 300_000 })
  })
  it('clamps at the bottom and beyond', () => {
    const r = computeRange({ ...base, scrollTop: 10_000_000, overscan: 2 })
    expect(r.end).toBe(10_000)
    expect(r.start).toBe(10_000 - 10 - 2)
  })
  it('empty and short lists', () => {
    expect(computeRange({ ...base, count: 0, scrollTop: 0 })).toEqual({ start: 0, end: 0, offsetTop: 0, totalHeight: 0 })
    expect(computeRange({ ...base, count: 4, scrollTop: 50, overscan: 5 })).toEqual({ start: 0, end: 4, offsetTop: 0, totalHeight: 120 })
  })
})

describe('variable heights', () => {
  it('prefix offsets and binary search', () => {
    const offsets = buildOffsets([10, 20, 30, 40])
    expect(offsets).toEqual([0, 10, 30, 60, 100])
    expect(findStartIndex(offsets, 0)).toBe(0)
    expect(findStartIndex(offsets, 9)).toBe(0)
    expect(findStartIndex(offsets, 10)).toBe(1)
    expect(findStartIndex(offsets, 59)).toBe(2)
    expect(findStartIndex(offsets, 99)).toBe(3)
    expect(findStartIndex(offsets, 500)).toBe(3)
  })
})

describe('<VirtualList>', () => {
  const items = Array.from({ length: 100_000 }, (_, i) => `event_${i}`)

  it('renders only the visible window of 100k rows', () => {
    render(<VirtualList items={items} rowHeight={20} height={200} overscan={2} label="events" renderRow={(s) => <span>{s}</span>} />)
    const list = screen.getByRole('list', { name: 'events' })
    const rows = within(list).getAllByRole('listitem')
    expect(rows.length).toBe(12)
    expect(rows[0]).toHaveTextContent('event_0')
    expect(rows[0]).toHaveAttribute('aria-rowindex', '1')
    const spacer = list.firstElementChild as HTMLElement
    expect(spacer.style.height).toBe('2000000px')
  })

  it('updates on scroll and positions rows absolutely', () => {
    render(<VirtualList items={items} rowHeight={20} height={200} overscan={1} label="events" renderRow={(s) => <span>{s}</span>} />)
    const list = screen.getByRole('list', { name: 'events' })
    fireEvent.scroll(list, { target: { scrollTop: 50_000 } })
    const rows = within(list).getAllByRole('listitem')
    expect(rows[0]).toHaveTextContent('event_2499')
    expect(rows[rows.length - 1]).toHaveTextContent('event_2510')
    expect(rows[1].style.position).toBe('absolute')
    expect(rows[1].style.top).toBe('50000px')
    expect(screen.queryByText('event_0')).not.toBeInTheDocument()
  })
})
