/** An answer from the server that is not a success. `message` is for people. */
export class ApiError extends Error {
  constructor(
    readonly status: number,
    message: string,
  ) {
    super(message)
    this.name = 'ApiError'
  }
}

/**
 * Calls the app's own API. `path` is relative, such as "api/people", so that it
 * works under Home Assistant's changing address. Without a connection it
 * rejects with the browser's TypeError.
 */
export async function api<T>(
  path: string,
  { method = 'GET', body }: { method?: string; body?: unknown } = {},
): Promise<T> {
  const file = body instanceof Blob // sent as it is
  return read<T>(
    await fetch(path, {
      method,
      headers: body === undefined || file ? undefined : { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : file ? body : JSON.stringify(body),
    }),
  )
}

/**
 * Asks again for something the page already has. `tag` came with the earlier
 * answer, or is empty. Returns null if nothing changed since.
 */
export async function apiIfChanged<T>(path: string, tag: string): Promise<{ data: T; tag: string } | null> {
  const res = await fetch(path, { headers: tag ? { 'If-None-Match': tag } : undefined })
  if (res.status === 304) return null
  return { data: await read<T>(res), tag: res.headers.get('ETag') ?? '' }
}

async function read<T>(res: Response): Promise<T> {
  const text = await res.text()
  let data: unknown
  try {
    data = text ? JSON.parse(text) : undefined
  } catch {
    // Home Assistant itself answers in plain text or HTML, for example when the
    // app is stopped or the login has expired.
    data = undefined
  }
  if (!res.ok) {
    const message = (data as { error?: string } | undefined)?.error
    throw new ApiError(res.status, message ?? fallback(res.status))
  }
  return data as T
}

function fallback(status: number): string {
  if (status === 401) return 'The Home Assistant login has expired. Close this page and open it again.'
  if (status === 502 || status === 503) return 'The app is not running. Start it in Home Assistant.'
  return `Home Assistant answered with error ${status}.`
}

/** Turns any error from api() into a sentence to show. */
export function explain(err: unknown): string {
  if (err instanceof ApiError) return err.message
  if (err instanceof TypeError) return 'No connection to Home Assistant.'
  return 'Something went wrong.'
}
