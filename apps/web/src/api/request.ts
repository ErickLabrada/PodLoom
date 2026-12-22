import { API_URL } from './auth'

// getToken returns the current access token; renew refreshes the session
// and returns the new token, or null when the user has to sign in again.
export type ApiClient = {
  getToken: () => string
  renew: () => Promise<string | null>
}

export class ApiError extends Error {
  readonly status: number

  constructor(status: number, message: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

export const errorMessage = (e: unknown) => (e instanceof ApiError ? e.message : 'Something went wrong. Try again.')

export const LINK_ERROR = 'Enter a full link starting with http:// or https://.'
export const isLink = (text: string) => /^https?:\/\/[^\s/]+/i.test(text.trim())

// The API answers errors with a short plain-text message.
async function toError(res: Response): Promise<ApiError> {
  if (res.status >= 500) return new ApiError(res.status, 'Something went wrong on our side. Try again in a moment.')
  const text = (await res.text()).trim().replace(/^invalid input:\s*/i, '')
  const message = text ? text.charAt(0).toUpperCase() + text.slice(1) : 'The request failed.'
  return new ApiError(res.status, message)
}

// Authenticated requests: retries once with a renewed token after a 401.
export function createRequester(client: ApiClient) {
  async function send(path: string, init: RequestInit = {}, token = client.getToken(), retried = false): Promise<Response> {
    const headers = new Headers(init.headers)
    headers.set('Authorization', `Bearer ${token}`)
    let res: Response
    try {
      res = await fetch(`${API_URL}${path}`, { ...init, headers })
    } catch {
      throw new ApiError(0, "Can't reach the server. Check your connection and try again.")
    }
    if (res.status === 401 && !retried) {
      const fresh = await client.renew()
      if (fresh) return send(path, init, fresh, true)
    }
    if (!res.ok) throw await toError(res)
    return res
  }

  async function data<T>(path: string, init: RequestInit = {}): Promise<T> {
    const res = await send(path, init)
    return ((await res.json()) as { Data: T }).Data
  }

  const json = (method: string, body: unknown): RequestInit => ({
    method,
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })

  return { send, data, json }
}
