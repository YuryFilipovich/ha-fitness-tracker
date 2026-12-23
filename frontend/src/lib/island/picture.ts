import { clock } from '../clock.svelte'
import type { Plan } from './island'
import { ink } from './pen'
import { isSouth, scene } from './scene'

/** The island on a day as a picture file, by daylight and with its name below. */
export function islandPicture(plan: Plan, day: number, colour: string, title: string, below: string): File {
  const [width, height] = [1600, 1200]
  const canvas = document.createElement('canvas')
  canvas.width = width
  canvas.height = height
  const g = canvas.getContext('2d')!
  const drawn = scene(plan, day, { width, height, zoom: 1, x: 0, y: 0 }, { day: 1, south: isSouth(clock.timeZone ?? '') }, colour)
  drawn.paint(g, 1)
  drawn.alive(g, 1, 3)
  g.setTransform(1, 0, 0, 1, 0, 0)
  const font = getComputedStyle(document.body).fontFamily
  g.font = `700 52px ${font}`
  const wide = Math.min(width - 160, Math.max(g.measureText(title).width, 360))
  g.fillStyle = 'rgb(255 255 255 / 0.92)'
  g.beginPath()
  g.roundRect((width - wide) / 2 - 48, height - 190, wide + 96, 140, 36)
  g.fill()
  g.fillStyle = ink
  g.textAlign = 'center'
  g.fillText(title, width / 2, height - 124, wide)
  g.font = `500 30px ${font}`
  g.fillText(below, width / 2, height - 78, wide)
  const bytes = atob(canvas.toDataURL('image/png').split(',')[1])
  return new File([Uint8Array.from(bytes, (c) => c.charCodeAt(0))], `Island ${plan.date(Math.max(0, Math.floor(day)))}.png`, { type: 'image/png' })
}
