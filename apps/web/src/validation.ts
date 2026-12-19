// Mirrors the API's rules so most mistakes are caught before a request.
export const USERNAME_PATTERN = /^[A-Za-z0-9._-]{3,32}$/
const EMAIL_PATTERN = /^[^\s@<>]+@[^\s@<>]+\.[^\s@<>]+$/
export const MIN_PASSWORD_LENGTH = 8
const MAX_PASSWORD_BYTES = 72

export function emailError(email: string): string | undefined {
  if (!email.trim()) return 'Enter an email address.'
  if (!EMAIL_PATTERN.test(email.trim())) return 'Enter a valid email address.'
}

export function usernameError(username: string): string | undefined {
  if (!USERNAME_PATTERN.test(username.trim())) return 'Use 3 to 32 letters, digits, dots, dashes or underscores.'
}

export function requiredError(value: string, what: string): string | undefined {
  if (!value.trim()) return `Enter the ${what}.`
}

export type PasswordErrors = { current?: string; next?: string; confirm?: string }

export function passwordErrors(current: string, next: string, confirm: string, currentLabel = 'your current password'): PasswordErrors {
  const errors: PasswordErrors = {}
  if (!current) errors.current = `Enter ${currentLabel}.`
  if (next.length < MIN_PASSWORD_LENGTH) errors.next = `Use at least ${MIN_PASSWORD_LENGTH} characters.`
  else if (new TextEncoder().encode(next).length > MAX_PASSWORD_BYTES) errors.next = 'Use at most 72 characters.'
  else if (current && next === current) errors.next = 'Choose a password different from the current one.'
  if (!errors.next && confirm !== next) errors.confirm = "Passwords don't match."
  return errors
}

export function hasErrors(errors: object): boolean {
  return Object.values(errors).some(Boolean)
}
