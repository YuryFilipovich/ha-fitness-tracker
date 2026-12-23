import { distance, inDistance, units } from '../units.svelte'
import { plural, whole } from '../progress'

export type Measure = 'steps' | 'usual' | 'active_days' | 'exercise_days' | 'run_km'
export type Member = { id: number; name: string; colour: string }
export type Row = { person_id: number } & Record<Measure, number | null>
export type Period = { id: 'week' | 'last_week' | 'month'; from: string; to: string; rows: Row[] }
export type Participant = {
  person_id: number
  status: 'invited' | 'accepted'
  /** The score after each day; null if the measure cannot be used for this person. */
  course: number[] | null
}
export type Challenge = {
  id: number
  name: string
  mode: 'versus' | 'together'
  measure: Measure
  target: number | null
  from: string
  to: string
  state: 'upcoming' | 'running' | 'finished'
  created_by: number | null
  people: Participant[]
}
export type Household = {
  today: string
  joined: boolean
  may_change: boolean
  members: Member[]
  periods: Period[]
  challenges: Challenge[]
}

export const measures: Record<Measure, { name: string; about: string; icon: 'steps' | 'balance' | 'flame' | 'dumbbell' | 'running' }> = {
  steps: { name: 'Steps', about: 'All steps added up.', icon: 'steps' },
  usual: {
    name: 'Steps compared with usual',
    about: 'Fair for everyone: 100% means as many steps a day as this person usually walked in the 4 weeks before.',
    icon: 'balance',
  },
  active_days: { name: 'Active days', about: 'Days with the step target reached, an exercise or a run.', icon: 'flame' },
  exercise_days: { name: 'Exercise days', about: 'Days with an exercise or a run.', icon: 'dumbbell' },
  run_km: { name: 'Running', about: 'The distance of all runs.', icon: 'running' },
}

/** A score as a number in the chosen unit. Running is saved and sent in km. */
export const inShown = (value: number, measure: Measure) => (measure === 'run_km' ? inDistance(value * 1000) : value)

export function formatScore(value: number, measure: Measure): string {
  if (measure === 'steps') return whole(value)
  if (measure === 'usual') return `${Math.round(value)}%`
  if (measure === 'run_km') return distance(value * 1000)
  return plural(value, 'day')
}

/** A difference in words, such as "1,200 steps" or "4 points". Distances are in the chosen unit. */
function gap(value: number, measure: Measure): string {
  if (measure === 'steps') return plural(Math.round(value), 'step')
  if (measure === 'usual') return plural(Math.round(value), 'point')
  if (measure === 'run_km') return `${value.toLocaleString('en-GB', { maximumFractionDigits: 1 })} ${units.distance}`
  return formatScore(value, measure)
}

/** What is shown is what counts, so scores that look the same are level. */
const shown = (value: number, measure: Measure) =>
  measure === 'run_km' ? Math.round(inShown(value, measure) * 10) / 10 : Math.round(value)

export type Standing = { member: Member; score: number }

/** Everyone who accepted and has a score, best first. */
export function standings(c: Challenge, members: Member[]): Standing[] {
  return c.people
    .flatMap((p) => {
      const member = members.find((m) => m.id === p.person_id)
      const score = p.course?.at(-1)
      return p.status === 'accepted' && member && score !== undefined ? [{ member, score }] : []
    })
    .sort((a, b) => b.score - a.score)
}

/** What a shared challenge has reached. Running is added up in whole metres, so 0.1 + 0.2 km is 0.3 km. */
export function together(list: Standing[], measure: Measure): number {
  const add = (scale: number) => list.reduce((a, s) => a + Math.round(s.score * scale), 0) / scale
  return add(measure === 'run_km' ? 1000 : 1)
}

/** The shared total in words. A distance is rounded down, so that it never looks like a target that is still ahead. */
export function soFar(total: number, target: number, measure: Measure): string {
  if (measure !== 'run_km' || total >= target) return formatScore(total, measure)
  return gap(Math.floor(inShown(total, measure) * 10 + 1e-6) / 10, measure)
}

/** One line on how a challenge stands. */
export function verdict(c: Challenge, members: Member[]): string {
  const list = standings(c, members)
  if (c.state === 'upcoming') return ''
  if (c.mode === 'together') {
    const total = together(list, c.measure)
    if (total >= c.target!) return 'Target reached together!'
    const missing = inShown(c.target! - total, c.measure)
    // Rounded up, because "0 km to go" would be wrong until the target is reached.
    const left = `${gap(c.measure === 'run_km' ? Math.ceil(missing * 10 - 1e-6) / 10 : missing, c.measure)} to go`
    return c.state === 'finished' ? `Not reached this time, ${left.replace(' to go', '')} short.` : left
  }
  if (list.length < 2) {
    if (c.state === 'finished') return 'There was nobody to compare with.'
    const accepted = c.people.filter((p) => p.status === 'accepted')
    if (accepted.some((p) => p.course?.length === 0)) return 'The first scores appear tomorrow.'
    // Without earlier steps there will be no score. The card says for whom.
    if (accepted.length === c.people.length && accepted.length > 1 && accepted.filter((p) => p.course).length < 2) return 'There are not enough scores to compare.'
    return 'Waiting for a second score.'
  }
  const top = shown(list[0].score, c.measure)
  const leaders = list.filter((s) => shown(s.score, c.measure) === top)
  const names = leaders.map((s) => s.member.name).join(' and ')
  if (leaders.length > 1) return c.state === 'finished' ? `A draw between ${names}` : `${names} are level`
  const lead = gap(top - shown(list[1].score, c.measure), c.measure)
  return c.state === 'finished' ? `${names} won by ${lead}` : `${names} leads by ${lead}`
}
