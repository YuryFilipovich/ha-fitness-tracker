/**
 * The time zone of Home Assistant. Days follow it, also on a phone that is
 * somewhere else. Set once, before the screens open.
 */
export const clock = $state<{ timeZone: string | undefined }>({ timeZone: undefined })
