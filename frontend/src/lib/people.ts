import type { Units } from './units.svelte'

export type Person = {
  id: number
  name: string
  colour: string
  step_sensor: string
  distance_sensor: string
  sleep_sensor: string
  step_goal: number | null
  goal_year: number
  /** Whether this person wants to see anything about runs. */
  running: boolean
  distance_unit: Units['distance']
  weight_unit: Units['weight']
  /** Whether this person wants to mark rest, sick and holiday days. */
  days_off: boolean
  /** Whether this person wants an island that grows with the year. */
  island: boolean
}

export type Me = {
  user: { id: string; name: string } | null
  person_id: number | null
  time_zone: string
}

export type Sensor = { entity_id: string; name: string; state: string; unit: string; distance: boolean; sleep: boolean; weight: boolean; fat: boolean }

/** The sensors with every typed word somewhere in their name or entity id. */
export function matching(sensors: Sensor[], typed: string): Sensor[] {
  const words = typed.toLowerCase().split(/\s+/).filter(Boolean)
  return sensors.filter((s) => {
    const text = `${s.entity_id} ${s.name}`.toLowerCase()
    return words.every((w) => text.includes(w))
  })
}

const key = 'fitness-person'

/** The person chosen on this device, used when Home Assistant sends no login. */
export const phoneChoice = {
  get(): number | null {
    try {
      return Number(localStorage.getItem(key)) || null
    } catch {
      return null // local storage is not available
    }
  },
  set(id: number) {
    try {
      localStorage.setItem(key, String(id))
    } catch {
      // The app asks again next time.
    }
  },
}

function luminance(rgb: number[]): number {
  const [r, g, b] = rgb.map((v) => (v <= 10 ? v / 255 / 12.92 : ((v / 255 + 0.055) / 1.055) ** 2.4))
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}

/**
 * A person's colour for bars, lines and dots. White would vanish in the light look and
 * black in the dark one, so colours close to either are mixed with grey.
 */
export function visible(colour: string): string {
  const rgb = [1, 3, 5].map((i) => parseInt(colour.slice(i, i + 2), 16))
  const light = luminance(rgb)
  const [onWhite, onDark] = [1.05 / (light + 0.05), (light + 0.05) / 0.058]
  if (onWhite >= 1.5 && onDark >= 1.5) return colour
  return '#' + rgb.map((v) => Math.round((v + 128) / 2).toString(16).padStart(2, '0')).join('')
}
