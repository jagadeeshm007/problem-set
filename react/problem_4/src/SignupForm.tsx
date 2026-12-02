// react-hook-form + zod: schema-driven forms with good UX and accessibility.
import { zodResolver } from '@hookform/resolvers/zod'
import { useForm } from 'react-hook-form'
import { z } from 'zod'

export const formSchema = z
  .object({
    name: z.string().trim().min(2, 'Name is too short'),
    email: z.email('Enter a valid email'),
    password: z.string().min(8, 'At least 8 characters'),
    confirm: z.string(),
    plan: z.enum(['free', 'pro']),
    terms: z.literal(true, { error: 'You must accept the terms' }),
  })
  .refine((v) => v.password === v.confirm, { message: "Passwords don't match", path: ['confirm'] })

export type FormValues = z.infer<typeof formSchema>

/** Requirements (the tests check them):
 *  - labelled inputs: "Name", "Email", "Password", "Confirm password", a "Plan" <select> (free/pro, default free),
 *    a "I accept the terms" checkbox, and a "Sign up" submit button
 *  - validation via zodResolver(formSchema); messages appear in elements with role="alert" after submit,
 *    and the invalid input gets aria-invalid="true"
 *  - onSubmit receives the PARSED values (trimmed name); while the async onSubmit runs the button is disabled
 *    and reads "Signing up…"
 *  - after success, show "Welcome, <name>!" in a role="status" element and reset the form */
export function SignupForm({ onSubmit }: { onSubmit: (v: FormValues) => Promise<void> }) {
  // TODO: implement
  void useForm
  void zodResolver
  void onSubmit
  return <form />
}
