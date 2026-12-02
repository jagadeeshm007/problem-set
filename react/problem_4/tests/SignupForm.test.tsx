import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { SignupForm } from '../src/SignupForm'

async function fillValid(user: ReturnType<typeof userEvent.setup>) {
  await user.type(screen.getByLabelText('Name'), '  Asha  ')
  await user.type(screen.getByLabelText('Email'), 'asha@example.in')
  await user.type(screen.getByLabelText('Password'), 'supersecret1')
  await user.type(screen.getByLabelText('Confirm password'), 'supersecret1')
  await user.selectOptions(screen.getByLabelText('Plan'), 'pro')
  await user.click(screen.getByLabelText('I accept the terms'))
}

describe('SignupForm', () => {
  it('shows accessible errors on an empty submit', async () => {
    const user = userEvent.setup()
    const onSubmit = vi.fn()
    render(<SignupForm onSubmit={onSubmit} />)
    await user.click(screen.getByRole('button', { name: 'Sign up' }))
    const alerts = await screen.findAllByRole('alert')
    const text = alerts.map((a) => a.textContent).join(' | ')
    expect(text).toContain('Name is too short')
    expect(text).toContain('Enter a valid email')
    expect(text).toContain('You must accept the terms')
    expect(screen.getByLabelText('Email')).toHaveAttribute('aria-invalid', 'true')
    expect(onSubmit).not.toHaveBeenCalled()
  })

  it('checks that passwords match', async () => {
    const user = userEvent.setup()
    render(<SignupForm onSubmit={vi.fn()} />)
    await fillValid(user)
    await user.clear(screen.getByLabelText('Confirm password'))
    await user.type(screen.getByLabelText('Confirm password'), 'different1')
    await user.click(screen.getByRole('button', { name: 'Sign up' }))
    expect(await screen.findByText("Passwords don't match")).toBeInTheDocument()
  })

  it('submits parsed values, disables while pending, then greets and resets', async () => {
    const user = userEvent.setup()
    let resolve!: () => void
    const onSubmit = vi.fn(() => new Promise<void>((r) => (resolve = r)))
    render(<SignupForm onSubmit={onSubmit} />)
    expect(screen.getByLabelText('Plan')).toHaveValue('free')
    await fillValid(user)
    await user.click(screen.getByRole('button', { name: 'Sign up' }))

    await waitFor(() => expect(onSubmit).toHaveBeenCalledTimes(1))
    expect(onSubmit.mock.calls[0][0]).toEqual({
      name: 'Asha', email: 'asha@example.in', password: 'supersecret1', confirm: 'supersecret1', plan: 'pro', terms: true,
    })
    expect(screen.getByRole('button', { name: 'Signing up…' })).toBeDisabled()

    resolve()
    expect(await screen.findByRole('status')).toHaveTextContent('Welcome, Asha!')
    expect(screen.getByLabelText('Name')).toHaveValue('')
    expect(screen.getByRole('button', { name: 'Sign up' })).toBeEnabled()
  })
})
