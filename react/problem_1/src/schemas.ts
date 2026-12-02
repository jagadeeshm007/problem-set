// Zod 4 schemas: validate untrusted input at the boundary (forms, API responses, env vars)
// and get TypeScript types for free with z.infer.
import { z } from 'zod'

// TODO: signupSchema
//  - email: trimmed, lowercased, valid email
//  - password: min 8 chars, at least one digit ("Password needs a number")
//  - confirmPassword: must equal password; error message "Passwords don't match" on path ["confirmPassword"]
//  - age: coerced from strings ("21" -> 21), integer, >= 18
//  - plan: "free" | "pro" | "team", default "free"
//  - referralCode: optional; if present exactly 6 uppercase letters/digits
export const signupSchema = z.any()

export type Signup = z.infer<typeof signupSchema>

// TODO: paymentSchema, a discriminated union on "method":
//  { method: "card", last4: 4 digits }
//  { method: "upi", vpa: "handle@psp" (letters/digits/._- then @ then letters) }
//  { method: "netbanking", bank: "HDFC" | "ICICI" | "SBI" | "AXIS" }
export const paymentSchema = z.any()

// TODO: eventsResponseSchema for GET /api/events:
//  { events: [{ name: string (non-empty), count: integer >= 0, lastSeen: ISO datetime string -> Date }], nextCursor: string | null }
//  Unknown keys are stripped (Zod's default for objects).
export const eventsResponseSchema = z.any()

export type ParseResult<T> = { ok: true; data: T } | { ok: false; errors: Record<string, string> }

/** safeParse `input` with `schema`; on failure return errors keyed by dotted path ("events.0.count") -> first message. */
export function parseOrErrors<T>(schema: z.ZodType<T>, input: unknown): ParseResult<T> {
  // TODO: implement
  return { ok: false, errors: {} }
}
