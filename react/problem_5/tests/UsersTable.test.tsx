import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { type User, UsersTable } from '../src/UsersTable'

const cities = ['Hyderabad', 'Pune', 'Chennai', 'Bengaluru']
const users: User[] = Array.from({ length: 12 }, (_, i) => ({
  name: `User ${String(i + 1).padStart(2, '0')}`,
  email: `user${i + 1}@example.in`,
  city: cities[i % 4],
  signups: (i * 37) % 50,
}))

const bodyRows = () => within(screen.getAllByRole('rowgroup')[1]).getAllByRole('row')
const firstCell = () => within(bodyRows()[0]).getAllByRole('cell')[0].textContent

describe('UsersTable', () => {
  it('renders headers and the first page', () => {
    render(<UsersTable users={users} />)
    for (const h of ['Name', 'Email', 'City', 'Signups']) {
      expect(screen.getByRole('button', { name: h })).toBeInTheDocument()
    }
    expect(bodyRows()).toHaveLength(5)
    expect(screen.getByText('Page 1 of 3')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Previous' })).toBeDisabled()
  })

  it('paginates', async () => {
    const user = userEvent.setup()
    render(<UsersTable users={users} />)
    await user.click(screen.getByRole('button', { name: 'Next' }))
    await user.click(screen.getByRole('button', { name: 'Next' }))
    expect(screen.getByText('Page 3 of 3')).toBeInTheDocument()
    expect(bodyRows()).toHaveLength(2)
    expect(screen.getByRole('button', { name: 'Next' })).toBeDisabled()
    await user.click(screen.getByRole('button', { name: 'Previous' }))
    expect(screen.getByText('Page 2 of 3')).toBeInTheDocument()
  })

  it('sorts by a column with aria-sort', async () => {
    const user = userEvent.setup()
    render(<UsersTable users={users} />)
    const th = screen.getByRole('button', { name: 'Signups' }).closest('th')!
    expect(th).toHaveAttribute('aria-sort', 'none')

    await user.click(screen.getByRole('button', { name: 'Signups' }))
    expect(th).toHaveAttribute('aria-sort', 'ascending')
    expect(within(bodyRows()[0]).getAllByRole('cell')[3]).toHaveTextContent('0')

    await user.click(screen.getByRole('button', { name: 'Signups' }))
    expect(th).toHaveAttribute('aria-sort', 'descending')
    const max = Math.max(...users.map((u) => u.signups))
    expect(within(bodyRows()[0]).getAllByRole('cell')[3]).toHaveTextContent(String(max))

    await user.click(screen.getByRole('button', { name: 'Name' }))
    expect(firstCell()).toBe('User 01')
  })

  it('searches across columns and resets to page 1', async () => {
    const user = userEvent.setup()
    render(<UsersTable users={users} />)
    await user.click(screen.getByRole('button', { name: 'Next' }))
    await user.type(screen.getByLabelText('Search'), 'hYdErAbAd')
    expect(bodyRows()).toHaveLength(3)
    expect(screen.getByText('Page 1 of 1')).toBeInTheDocument()
    await user.clear(screen.getByLabelText('Search'))
    await user.type(screen.getByLabelText('Search'), 'user12@')
    expect(bodyRows()).toHaveLength(1)
    expect(firstCell()).toBe('User 12')
  })

  it('handles an empty dataset', () => {
    render(<UsersTable users={[]} />)
    expect(screen.getByText('Page 1 of 1')).toBeInTheDocument()
  })
})
