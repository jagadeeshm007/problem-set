import { describe, expect, it } from 'vitest'
import { eventsResponseSchema, parseOrErrors, paymentSchema, signupSchema } from '../src/schemas'

const valid = {
  email: '  Jane.Doe@Example.COM ',
  password: 'hunter22x',
  confirmPassword: 'hunter22x',
  age: '29',
}

describe('signupSchema', () => {
  it('transforms, coerces and defaults', () => {
    const r = parseOrErrors(signupSchema, valid)
    expect(r).toEqual({
      ok: true,
      data: { email: 'jane.doe@example.com', password: 'hunter22x', confirmPassword: 'hunter22x', age: 29, plan: 'free' },
    })
  })

  it('reports field errors by path', () => {
    const r = parseOrErrors(signupSchema, { email: 'nope', password: 'short', confirmPassword: 'other', age: '16', plan: 'gold' })
    expect(r.ok).toBe(false)
    if (r.ok) return
    expect(Object.keys(r.errors).sort()).toEqual(['age', 'email', 'password', 'plan'])
  })

  it('checks the password rules and confirmation', () => {
    const noDigit = parseOrErrors(signupSchema, { ...valid, password: 'abcdefgh', confirmPassword: 'abcdefgh' })
    expect(noDigit.ok === false && noDigit.errors.password).toBe('Password needs a number')
    const mismatch = parseOrErrors(signupSchema, { ...valid, confirmPassword: 'hunter22y' })
    expect(mismatch.ok === false && mismatch.errors.confirmPassword).toBe("Passwords don't match")
  })

  it('validates the optional referral code', () => {
    expect(parseOrErrors(signupSchema, { ...valid, referralCode: 'AB12CD' }).ok).toBe(true)
    expect(parseOrErrors(signupSchema, { ...valid, referralCode: 'ab12cd' }).ok).toBe(false)
    expect(parseOrErrors(signupSchema, { ...valid, age: '18.5' }).ok).toBe(false)
  })
})

describe('paymentSchema', () => {
  it('accepts each variant', () => {
    expect(paymentSchema.safeParse({ method: 'card', last4: '4242' }).success).toBe(true)
    expect(paymentSchema.safeParse({ method: 'upi', vpa: 'jane.doe@okaxis' }).success).toBe(true)
    expect(paymentSchema.safeParse({ method: 'netbanking', bank: 'HDFC' }).success).toBe(true)
  })
  it('rejects wrong shapes for the chosen method', () => {
    expect(paymentSchema.safeParse({ method: 'card', vpa: 'x@y' }).success).toBe(false)
    expect(paymentSchema.safeParse({ method: 'upi', vpa: 'not-a-vpa' }).success).toBe(false)
    expect(paymentSchema.safeParse({ method: 'netbanking', bank: 'XYZ' }).success).toBe(false)
    expect(paymentSchema.safeParse({ method: 'cash' }).success).toBe(false)
  })
})

describe('eventsResponseSchema', () => {
  it('parses dates and strips unknown keys', () => {
    const r = parseOrErrors(eventsResponseSchema, {
      events: [{ name: 'signup', count: 12, lastSeen: '2026-12-01T10:00:00Z', internal: 'x' }],
      nextCursor: null,
      debug: true,
    })
    expect(r.ok).toBe(true)
    if (!r.ok) return
    const data = r.data as { events: { name: string; count: number; lastSeen: Date }[]; nextCursor: string | null }
    expect(data.events[0].lastSeen).toBeInstanceOf(Date)
    expect(data.events[0].lastSeen.toISOString()).toBe('2026-12-01T10:00:00.000Z')
    expect(data.events[0]).not.toHaveProperty('internal')
    expect(data).not.toHaveProperty('debug')
  })
  it('reports nested paths', () => {
    const r = parseOrErrors(eventsResponseSchema, {
      events: [{ name: 'ok', count: 1, lastSeen: '2026-12-01T10:00:00Z' }, { name: '', count: -1, lastSeen: 'yesterday' }],
      nextCursor: 'abc',
    })
    expect(r.ok).toBe(false)
    if (r.ok) return
    expect(Object.keys(r.errors).sort()).toEqual(['events.1.count', 'events.1.lastSeen', 'events.1.name'])
  })
})
