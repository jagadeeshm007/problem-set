// List virtualization from scratch: render only what's visible (+ overscan), so 100k rows stay fast.
import type { ReactNode } from 'react'

export type Range = { start: number; end: number; offsetTop: number; totalHeight: number }

/** Which rows to render for fixed-height rows.
 *  first visible = floor(scrollTop / rowHeight); last visible = the row containing (scrollTop + viewportHeight - 1)
 *  start = max(0, first - overscan); end = min(count, last + overscan + 1)   (end is EXCLUSIVE)
 *  offsetTop = start * rowHeight; totalHeight = count * rowHeight.  count 0 -> start = end = 0.
 *  Clamp scrollTop into [0, max(0, totalHeight - viewportHeight)] first. */
export function computeRange(args: { scrollTop: number; viewportHeight: number; rowHeight: number; count: number; overscan?: number }): Range {
  // TODO: implement
  return { start: 0, end: 0, offsetTop: 0, totalHeight: 0 }
}

/** Variable heights: given each row's height, return the prefix offsets (offsets[i] = top of row i,
 *  length count + 1) and find the first row whose bottom is below scrollTop with binary search. */
export function buildOffsets(heights: number[]): number[] {
  // TODO: implement
  return []
}

export function findStartIndex(offsets: number[], scrollTop: number): number {
  // TODO: implement (O(log n))
  return 0
}

/** <VirtualList>: a scroll container (role="list", aria-label = label) of fixed `height` px with an inner spacer of
 *  totalHeight px; rendered rows (role="listitem") are absolutely positioned at index * rowHeight.
 *  Re-computes the range on the container's scroll event (read e.currentTarget.scrollTop).
 *  Each listitem has aria-rowindex = index + 1 so assistive tech knows the position. */
export function VirtualList<T>(props: {
  items: T[]
  rowHeight: number
  height: number
  overscan?: number
  label: string
  renderRow: (item: T, index: number) => ReactNode
}) {
  // TODO: implement
  void props
  return <div role="list" aria-label={props.label} />
}
