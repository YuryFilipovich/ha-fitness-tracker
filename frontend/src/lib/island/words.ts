import { duration, formatTotal } from '../exercises/log'
import { longDate, plural, shortDate } from '../progress'
import { distance } from '../units.svelte'
import { finds, levelOn, looks, plantNames, plantOf, plantSteps, type Building, type Island, type Plan, type Tower } from './island'
import type { Spot } from './scene'

export type About = {
  title: string
  lines: string[]
  /** The day that can be opened, or "". */
  date: string
  building?: Building
}

/** What can be said about something on the island on a day. */
export function aboutSpot(of: Spot['of'], plan: Plan, day: number): About {
  const date = plan.date(of.day)
  const made = plan.island.days[of.day]
  switch (of.type) {
    case 'mountains':
      return {
        title: 'The mountains',
        lines: ['Every repetition, and every two seconds of a hold, lifts them a little.', `${plural(Math.round(plan.strength(day)), 'point')} so far.`],
        date: '',
      }
    case 'plant': {
      const plant = plantOf(made)!
      const did =
        made.kind === 'run' ? `A run of ${distance(made.run)}.`
        : made.kind === 'strength' ? 'Exercises.'
        : made.kind === 'rest' ? 'A day off.'
        : made.steps ? `${plural(made.steps, 'step')}.` : 'An active day.'
      return { title: plant.name, lines: [longDate(date), did], date }
    }
    case 'building': {
      const b = of.building
      return { title: looks[b.look], lines: [`Built by ${b.name}, since ${shortDate(b.since)}.`, buildingText(b, plan.date(Math.floor(day)))], date: '', building: b }
    }
    case 'tower':
      return towerText(of.tower)
    case 'ship':
      return { title: 'A ship comes in', lines: [`${of.voyage.name}, finished on ${longDate(of.voyage.date)}.`], date: of.voyage.date }
    case 'find': {
      const { name, how } = finds[of.find.id]
      const dates = of.find.dates.filter((d) => d <= plan.date(Math.floor(day)))
      return { title: name, lines: [`${how}.`, `Found on ${longDate(date)}${dates.length > 1 ? `, and ${plural(dates.length - 1, 'more time')} since` : ''}.`], date }
    }
    case 'flag':
      return { title: 'The flag', lines: ['The island starts here.'], date: '' }
  }
}

function towerText(t: Tower): About {
  const floors = Math.floor(t.days / 7)
  if (!t.standing) return { title: 'An old lighthouse', lines: [`A streak of ${plural(t.days, 'day')}, from ${shortDate(t.from)} to ${shortDate(t.to)}.`, 'It stays here for good.'], date: '' }
  return {
    title: 'The lighthouse',
    lines: [`A streak of ${plural(t.days, 'day')} this year, ${floors ? plural(floors, 'floor') + ' high' : 'just started'}.`, `${plural(7 - (t.days % 7), 'more active day')} for the next floor.`],
    date: '',
  }
}

/** The size of a building and what the next one takes. */
export function buildingText(b: Building, date: string): string {
  const level = levelOn(b, date)
  if (b.levels[level]?.date) return `Size ${level} of ${b.levels.length} on that day.`
  const next = b.levels.find((l) => l.date === null)
  if (!next) return `Size ${level} of ${b.levels.length}, as big as it gets.`
  const left = next.at - b.amount
  // From ten minutes on in whole minutes, rounded up, so that they are enough.
  const more = b.unit === 'seconds' ? duration(left < 600 ? left : Math.ceil(left / 60) * 60) : formatTotal(left, b)
  return `Size ${level} of ${b.levels.length}. ${more} more for the next.`
}

/** What today has added, and what a little more would do. */
export function todayText(island: Island): { title: string; next: string } {
  const day = island.days[island.days.length - 1]
  const plant = day && plantOf(day)
  if (!plant) return { title: 'Nothing planted yet today', next: 'Any walk, run or exercise adds something.' }
  let next = 'It is as big as it gets.'
  if (day.kind === 'walk' && plant.size < plantSteps.length - 1)
    next = `${plural(plantSteps[plant.size + 1] - day.steps, 'more step')}: ${plantNames[plant.size + 1].toLowerCase()}`
  else if (day.kind === 'run' && plant.size < 3) next = 'A longer run grows more on the beach.'
  else if (day.kind === 'strength' && plant.size < 3) next = 'More exercise makes it taller.'
  else if (day.kind === 'rest') next = 'The sea is calm. Nothing is lost on a day off.'
  return { title: `${plant.name} today`, next }
}
export const daysUntil = (island: Island) => Math.round((Date.parse(`${island.year}-01-01`) - Date.parse(island.today)) / 86_400_000)
