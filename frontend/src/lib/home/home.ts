export type SensorsSetting = { on: boolean; list: { entity_id: string; name: string; state: string }[] }

export type Reminders = {
  /** The phone's action in Home Assistant, or '' for no reminders. */
  phone: string
  steps: boolean
  steps_at: string
  streak: boolean
  streak_at: string
  summary: boolean
}

export type Phone = { id: string; name: string }

/** `sensors` and `reminders` are only sent to the person they belong to. */
export type HomeSettings = {
  may_change: boolean
  sensors: SensorsSetting | null
  reminders: Reminders | null
  phones: Phone[] | null
  phones_error: string
}
