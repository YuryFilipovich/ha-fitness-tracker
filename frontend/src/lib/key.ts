/**
 * A name for a new entry, so that saving it again after a lost answer does not add
 * it twice. crypto.randomUUID is missing when Home Assistant is opened over http.
 */
export const newKey = () =>
  Array.from(crypto.getRandomValues(new Uint8Array(12)), (b) => b.toString(16).padStart(2, '0')).join('')

/** A typed number, null for an empty field, or NaN. A comma works as a decimal point. */
export function typedNumber(text: string): number | null {
  const t = text.replace(/\s/g, '').replace(',', '.')
  return t === '' ? null : /^(\d+(\.\d*)?|\.\d+)$/.test(t) ? Number(t) : NaN
}
