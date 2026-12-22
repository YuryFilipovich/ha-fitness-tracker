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

/**
 * A typed whole number such as 5000, "5,000" or "5 000 000", null for an empty
 * field, or NaN. "10.5" is no whole number, and must not be read as 105.
 */
export function typedWhole(text: string): number | null {
  const t = text.trim()
  if (t === '') return null
  return /^(\d+|\d{1,3}([\s.,]\d{3})+)$/.test(t) ? Number(t.replace(/\D/g, '')) : NaN
}
