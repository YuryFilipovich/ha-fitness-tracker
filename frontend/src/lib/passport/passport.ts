import type { Journey, Route } from '../journey/journey'
import { isScene, scenes, type Scene } from './names'
import { random } from './scenes'

export type Stamp = {
  /** The same for as long as the milestone is where it is. */
  id: string
  kind: 'start' | 'stop' | 'halfway' | 'end'
  name: string
  about: string
  /** Metres from the start. */
  at: number
  /** The day it was collected, or null while it is still ahead. */
  date: string | null
  scene: Scene
}

/** Words that say what a place looks like. The first line that fits wins. A letter such as "ł" is no part of a word for \b. */
const words: [Scene, RegExp][] = [
  ['mosque', /\b(mosques?|minarets?|madrasas?)\b/i],
  ['temple', /\b(temples?|shrines?|pagodas?)\b/i],
  ['castle', /\b(castles?|fortress|citadel|palaces?|zamek|schloss|burg|château)\b/i],
  ['church', /\b(cathedrals?|church(es)?|basilica|monastery|abbey|chapels?|katedra)\b|\bkościół/i],
  ['ruins', /\b(ruins?|romans?|aqueduct|amphitheatre|ancient)\b/i],
  ['vineyard', /\b(vineyards?|wines?|winery)\b/i],
  ['desert', /\b(deserts?|canyons?|dunes)\b/i],
  ['harbour', /\b(harbours?|harbors?|ports?|shipyards?|ferry|ferries)\b/i],
  ['sea', /\b(sea|ocean|beach(es)?|coast|cliffs?|lighthouse|bay|cape|morze)\b/i],
  ['lake', /\b(lakes?|reservoir|jezioro)\b/i],
  ['mountains', /\b(mountains?|peaks?|summit|alps|volcano|glacier|tatra|góry|mount|mt)\b/i],
  ['forest', /\b(forests?|woods?|woodland|national park|puszcza|wald)\b/i],
  ['river', /\b(rivers?|bridges?|canals?|waterfalls?|rzeka)\b/i],
  ['steppe', /\b(steppes?|nomads?)\b/i],
  ['oldtown', /\b(old town|market square|town hall|medieval|stare miasto)\b/i],
  ['city', /\b(capital|city|metropolis|skyscrapers?)\b/i],
  ['fields', /\b(fields?|farms?|villages?|windmills?)\b/i],
  ['hills', /\b(hills?|valley|uplands?)\b/i],
]
/** These are something else in an English sentence, such as "you can see the peaks", so they count only in a name. */
const inNames: [Scene, RegExp][] = [
  ['lake', /\bsee$/i],
  ['forest', /^las (?!vegas|palmas|cruces)/i],
]
const anywhere: Scene[] = ['hills', 'fields', 'river', 'oldtown', 'forest']
const outside: Scene[] = ['hills', 'fields', 'forest', 'river']

/** The picture for a place without a chosen one: from what is written about it, or else any that fits most places. */
export function guess(name: string, about = '', list = anywhere): Scene {
  const found = words.find(([, word]) => word.test(about)) ?? [...words, ...inNames].find(([, word]) => word.test(name))
  if (found) return found[0]
  return list[Math.floor(random(name)() * list.length)]
}
export const sceneOf = (s: { name: string; about: string; scene?: string }): Scene => (isScene(s.scene) ? s.scene : guess(s.name, s.about))
export const sceneName = (s: Scene) => scenes[s]

/**
 * Every stamp of a journey in the order of the way, also those still ahead. A route without
 * milestones has one for half of the way. Whoever left keeps what was reached until then.
 */
export function stamps(j: Pick<Journey, 'state' | 'from' | 'reached' | 'halfway' | 'left'>, route: Pick<Route, 'name' | 'length' | 'stops'>): Stamp[] {
  const until = (date: string | null | undefined) => (date && (j.left === null || date <= j.left) ? date : null)
  const last = route.stops.length - 1
  const list = route.stops.map((s, i): Stamp => ({
    id: `${s.at} ${s.name}`,
    kind: i === 0 ? 'start' : i === last ? 'end' : 'stop',
    name: s.name,
    about: s.about,
    at: s.at,
    date: until(i ? j.reached[i - 1] : j.state === 'upcoming' ? null : j.from),
    scene: sceneOf(s),
  }))
  if (last === 1)
    list.splice(1, 0, {
      id: 'half',
      kind: 'halfway',
      name: 'Halfway',
      about: '',
      at: route.length / 2,
      date: until(j.halfway),
      scene: guess(route.name + ' halfway', '', outside),
    })
  return list
}

/** Everyone who walks or walked, in no order that says who walked more. */
export function companions(j: Pick<Journey, 'kind' | 'people'>, person: number, nameOf: (id: number) => string): string[] {
  if (j.kind !== 'household') return [nameOf(person)]
  return j.people.filter((p) => p.status !== 'invited').map((p) => nameOf(p.person_id)).sort((a, b) => a.localeCompare(b))
}
export const listed = (names: string[]) => new Intl.ListFormat('en-GB').format(names)

/** Breaks a name into at most two lines that are about as long, and shortens what does not fit. */
export function lines(name: string, most: number): string[] {
  const cut = (text: string) => ([...text].length > most ? [...text].slice(0, most - 1).join('').trimEnd() + '…' : text)
  const parts = name.split(/ |(?<=-)/)
  if (name.length <= most * 0.62 || parts.length === 1) return [cut(name)]
  let best = [name, '']
  for (let i = 1; i < parts.length; i++) {
    const two = [parts.slice(0, i), parts.slice(i)].map((half) => half.join(' ').replaceAll('- ', '-'))
    if (Math.max(...two.map((t) => t.length)) < Math.max(...best.map((t) => t.length))) best = two
  }
  return best.map(cut)
}

const key = (journey: number) => `fitness-passport-${journey}`
/** The stamps this device has shown. Only new ones are pressed onto the page. */
export const shown = {
  get(journey: number): string[] | null {
    try {
      const saved = JSON.parse(localStorage.getItem(key(journey)) ?? 'null')
      return Array.isArray(saved) ? saved : null
    } catch {
      return null
    }
  },
  set(journey: number, ids: string[]) {
    try {
      localStorage.setItem(key(journey), JSON.stringify(ids))
    } catch {
      // They are pressed again next time.
    }
  },
}
