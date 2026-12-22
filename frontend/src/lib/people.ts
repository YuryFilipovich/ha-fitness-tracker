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
}

export type Me = {
  user: { id: string; name: string } | null
  person_id: number | null
  time_zone: string
}

export type Sensor = { entity_id: string; name: string; state: string; unit: string; distance: boolean; sleep: boolean }

const key = 'fitness-person'

/** The person chosen on this phone, used when Home Assistant sends no login. */
export const phoneChoice = {
  get(): number | null {
    return Number(localStorage.getItem(key)) || null
  },
  set(id: number) {
    localStorage.setItem(key, String(id))
  },
}
