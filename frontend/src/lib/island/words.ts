import { addDays, duration, formatTotal } from '../exercises/log'
import { longDate, plural, shortDate, weekday } from '../progress'
import { distance } from '../units.svelte'
import { finds, levelOn, looks, plantNames, plantOf, plantSteps, rarities, rarityOf, starsOn, type Building, type Find, type Hunt, type Island, type Plan, type Tower } from './island'
import type { Spot } from './scene'

export type About = {
  title: string
  lines: string[]
  /** The day that can be opened, or "". */
  date: string
  building?: Building
  /** A find and how rare it is on that day, from 1 to 4. */
  find?: Find
  rarity?: number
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
      const { find } = of
      const now = plan.date(Math.floor(day))
      const stars = starsOn(find, now)
      const rarity = rarityOf(stars)
      const dug = plan.island.hunts.some((h) => h.find === find.id && h.done === date)
      return {
        title: finds[find.id].name,
        lines: [
          `${rarities[rarity - 1].name}, with ${starsText(stars)}. ${dug ? 'From a treasure' : 'Found'} on ${longDate(date)}.`,
          ...(day >= plan.island.days.length - 1 ? [`${finds[find.id].how}. ${nextStar(find)}`] : []),
        ],
        date, find, rarity,
      }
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

/** How many stars there are, and how many are missing to the next size. */
export function starsText(stars: number): string {
  const next = rarities[rarityOf(stars)]
  return next ? `${plural(stars, 'star')}, ${next.stars - stars} more for ${next.name.toLowerCase()}` : `all ${stars} stars`
}
/** What earns the next star, apart from a treasure. */
export function nextStar(f: Find): string {
  if (!f.next) return 'It is as rare as it gets.'
  if (f.id === 'statue') return `You are at ${f.count}%, and the next star comes at ${f.next}%.`
  return `${plural(f.next - f.count, finds[f.id].more)} for the next star.`
}

const typed = { strength: 'Do strength exercises', core: 'Do core exercises', cardio: 'Do cardio', stretch: 'Stretch or train your balance' }
/** Names what counts for a hunt, such as "Squats, Wall sit and 2 more count." */
export function countsText(names: string[]): string {
  if (!names.length) return ''
  const shown = names.slice(0, names.length > 4 ? 3 : 4)
  const last = names.length > shown.length ? `${names.length - shown.length} more` : shown.length > 1 ? shown.pop()! : ''
  return `${shown.join(', ')}${last ? ` and ${last}` : ''} ${names.length > 1 ? 'count' : 'counts'}.`
}

/** What a hunt asks for, how far it is, and what is left. Without `running`, nothing is said about runs. */
export function huntText(h: Hunt, running = true): { task: string; so: string } {
  const days = (n: number) => plural(n, 'day')
  const of = `${plural(h.amount, 'step')} so far`
  switch (h.kind) {
    case 'steps':
      return { task: `Walk ${plural(h.target, 'step')} this week`, so: `${of}, ${plural(Math.max(0, h.target - h.amount), 'step')} to go` }
    case 'big':
      return { task: `Walk ${plural(h.target, 'step')} in one day`, so: h.amount ? `Best day so far: ${plural(h.amount, 'step')}` : 'No steps yet this week' }
    case 'exercise':
      return { task: `${running ? 'Exercise or run' : 'Exercise'} on ${days(h.target)}`, so: `${h.amount} of ${days(h.target)} so far` }
    case 'strength':
    case 'core':
    case 'cardio':
    case 'stretch':
      return { task: `${typed[h.kind]} on ${days(h.target)}`, so: `${h.amount} of ${days(h.target)} so far` }
    case 'active':
      return { task: `Be active on ${days(h.target)}`, so: `${h.amount} of ${days(h.target)} so far` }
    case 'run':
      return { task: `Run ${distance(h.target)} this week`, so: `${distance(h.amount)} so far, ${distance(Math.max(0, h.target - h.amount))} to go` }
  }
}
/** Whether someone's finds can come from runs, which is so while Running is switched on. */
export const runs = (island: Island) => island.possible.includes('serpent')
/** The hunts of an island: the one of this week, and the treasures that wait to be opened. */
export function huntsNow(island: Island): { now: Hunt | undefined; ready: Hunt[]; next: string } {
  const now = island.hunts.find((h) => h.week <= island.today && island.today <= addDays(h.week, 6))
  const last = island.hunts[island.hunts.length - 1]
  const first = Array.from({ length: 7 }, (_, i) => `${island.year}-01-0${i + 1}`).find((d) => weekday(d) === 0)!
  const next = last ? addDays(last.week, 7) : first
  return { now, ready: island.hunts.filter((h) => h.done && !h.opened), next: addDays(next, 6) <= `${island.year}-12-31` ? next : '' }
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
