import { api, explain } from '../api'

type Saved = { allowed: boolean; css: string }

/** How long a trial lasts before it undoes itself, in seconds. */
const trialLength = 30

/**
 * The CSS of the person who uses this login or phone, whoever's profile is shown.
 *
 * Two things keep a mistake from locking someone out: new CSS is only saved after a
 * trial that ends by itself, and saved CSS is left out as soon as it hides something
 * marked with data-needed.
 */
class OwnCss {
  /** False when own CSS is switched off in the app's configuration in Home Assistant. */
  allowed = $state(true)
  saved = $state('')
  /** The text in the editor. It lives here so that it survives a change of tab. */
  draft = $state('')
  /** Seconds until the trial ends, or 0 without a trial. */
  left = $state(0)
  /** Whether saved CSS is left out because it hid something needed. */
  hidden = $state(false)
  /** Why the last trial was not kept. */
  problem = $state('')
  busy = $state(false)

  readonly applied = $derived(this.allowed && !this.hidden && this.left === 0 && this.saved !== '')

  #person: number | null = null
  #timer: ReturnType<typeof setInterval> | undefined
  #sheet: CSSStyleSheet | undefined

  /** Loads and applies a person's CSS. If that fails, the app keeps its own look. */
  async load(person: number | null) {
    this.#stop()
    this.#person = person
    this.#take({ allowed: true, css: '' })
    if (!person) return
    try {
      const got = await api<Saved>(`api/people/${person}/css`)
      if (this.#person === person) this.#take(got)
    } catch (err) {
      if (this.#person === person) this.problem = `Your own CSS could not be loaded. ${explain(err)}`
    }
  }

  /** Shows the draft for a while. */
  try() {
    this.#stop()
    this.problem = ''
    if (!this.#show(this.draft)) {
      this.problem = 'There is no complete CSS rule in this text, so nothing would change.'
      this.#showSaved()
      return
    }
    const end = Date.now() + trialLength * 1000
    this.left = trialLength
    this.#timer = setInterval(() => {
      this.left = Math.max(0, Math.ceil((end - Date.now()) / 1000))
      if (this.left === 0) this.undo()
    }, 250)
  }

  /** Ends the trial and goes back to what was saved. */
  undo() {
    this.#stop()
    this.#showSaved()
  }

  /** Saves the CSS on trial. The trial stays in view until the server has it. */
  async keep() {
    if (!reachable()) {
      this.undo()
      this.problem = 'Not saved: this CSS hides buttons that are needed to change it back.'
      return
    }
    clearInterval(this.#timer)
    await this.#save(this.draft)
  }

  /** Goes back to the app's own look for good. The text stays in the editor for now. */
  async reset() {
    const before = this.saved
    this.#stop()
    await this.#save('')
    if (!this.saved && !this.draft) this.draft = before
  }

  /** Checks saved CSS once the screen has settled. Returns the way to stop checking. */
  watch(): () => void {
    let failed = 0
    const timer = setInterval(() => {
      // In a hidden page, or behind an open window, nothing can be told.
      if (document.visibilityState !== 'visible' || !innerWidth || !innerHeight) return
      if (document.querySelector('dialog[open], [aria-modal="true"]')) return
      if (reachable()) return clearInterval(timer)
      // An animation at the start may need a moment.
      if (++failed < 4) return
      clearInterval(timer)
      this.hidden = true
      this.#showSaved()
    }, 400)
    return () => clearInterval(timer)
  }

  async #save(css: string) {
    const person = this.#person
    this.busy = true
    this.problem = ''
    try {
      const got = await api<Saved>(`api/people/${person}/css`, { method: 'PUT', body: { css } })
      if (this.#person === person) this.#take(got)
    } catch (err) {
      if (this.#person !== person) return
      this.#stop()
      this.problem = `Not saved. ${explain(err)}`
      this.#showSaved()
    } finally {
      this.busy = false
    }
  }

  #take({ allowed, css }: Saved) {
    this.#stop()
    this.allowed = allowed
    this.saved = this.draft = css
    this.hidden = false
    this.problem = ''
    this.#showSaved()
  }

  #showSaved() {
    this.#show(this.allowed && !this.hidden ? this.saved : '')
  }

  /** Returns the number of rules the browser understood. */
  #show(css: string): number {
    // A sheet made this way ignores @import. Everything else it could load is held
    // back by the Content-Security-Policy in index.html.
    if (!this.#sheet) {
      if (!css) return 0
      this.#sheet = new CSSStyleSheet()
      document.adoptedStyleSheets = [...document.adoptedStyleSheets, this.#sheet]
    }
    this.#sheet.replaceSync(css)
    return this.#sheet.cssRules.length
  }

  #stop() {
    clearInterval(this.#timer)
    this.left = 0
  }
}

export const ownCss = new OwnCss()

/** Whether everything marked with data-needed can be seen and clicked. */
function reachable(): boolean {
  const { scrollX, scrollY } = window
  const all = [...document.querySelectorAll<HTMLElement>('[data-needed]')]
  const ok =
    all.length > 0 &&
    all.every((el) => {
      // Safari has it since 17.4. What can be clicked is checked below either way.
      if (el.checkVisibility?.({ opacityProperty: true, visibilityProperty: true }) === false) return false
      el.scrollIntoView({ block: 'center', inline: 'center', behavior: 'instant' })
      const box = el.getBoundingClientRect()
      if (box.width < 8 || box.height < 8) return false
      const hit = document.elementFromPoint(box.x + box.width / 2, box.y + box.height / 2)
      return hit !== null && el.contains(hit)
    })
  window.scrollTo({ left: scrollX, top: scrollY, behavior: 'instant' })
  return ok
}
