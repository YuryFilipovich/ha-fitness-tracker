import type { Page } from '@playwright/test'

/**
 * What lies over the page without a solid background of its own, so that the text behind
 * it shows through. Marks and labels inside a drawing are not meant: they have no z-index.
 */
export const seeThrough = (page: Page) =>
  page.evaluate(() => {
    const canvas = document.createElement('canvas')
    canvas.width = canvas.height = 1
    const paint = canvas.getContext('2d', { willReadFrequently: true })!
    const solid = (colour: string) => {
      paint.clearRect(0, 0, 1, 1)
      paint.fillStyle = colour
      paint.fillRect(0, 0, 1, 1)
      return paint.getImageData(0, 0, 1, 1).data[3] === 255
    }
    // A frame counts as solid when something solid fills it.
    const filled = (e: Element): boolean => {
      if (solid(getComputedStyle(e).backgroundColor)) return true
      const box = e.getBoundingClientRect()
      return [...e.children].some((c) => {
        const inner = c.getBoundingClientRect()
        return inner.left <= box.left && inner.top <= box.top && inner.right >= box.right && inner.bottom >= box.bottom && filled(c)
      })
    }
    const found: string[] = []
    if (!solid(getComputedStyle(document.body).backgroundColor)) found.push('the page itself')
    for (const e of document.body.querySelectorAll<HTMLElement>('*')) {
      const style = getComputedStyle(e)
      const over =
        e.matches('dialog[open], :popover-open') ||
        style.position === 'fixed' ||
        ((style.position === 'sticky' || style.position === 'absolute') && Number(style.zIndex) > 0)
      if (!over || !e.checkVisibility({ opacityProperty: true, visibilityProperty: true }) || !e.getClientRects().length) continue
      let opacity = 1
      for (let at: Element | null = e; at; at = at.parentElement) opacity *= Number(getComputedStyle(at).opacity)
      if (!filled(e) || opacity < 1) found.push(`${e.tagName.toLowerCase()}.${[...e.classList].join('.')} "${e.innerText?.slice(0, 40)}" ${style.backgroundColor}, opacity ${opacity}`)
    }
    // The list of a select, where the browser lets the page draw it.
    for (const e of document.querySelectorAll('select')) {
      if (!CSS.supports('appearance', 'base-select')) break
      const list = getComputedStyle(e, '::picker(select)')
      if (list.appearance !== 'base-select' || !solid(list.backgroundColor)) found.push(`the list of select ${e.id || e.ariaLabel}`)
    }
    for (const e of document.querySelectorAll('datalist')) found.push(`datalist ${e.id}, which Android draws without a background`)
    return found
  })
