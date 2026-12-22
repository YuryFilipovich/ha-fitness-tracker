import { api } from '../api'
import { newKey } from '../key'
import type { Race, Run } from './running'

/** Deletes a run or race and returns what puts it back. */
async function remove(path: string, entry: Record<string, unknown>): Promise<() => Promise<void>> {
  const { id, ...fields } = entry
  await api(`${path}/${id}`, { method: 'DELETE' })
  const key = newKey()
  return () => api(path, { method: 'POST', body: { key, ...fields } })
}

export const deleteRun = (person: number, run: Run) => remove(`api/people/${person}/runs`, { ...run })
export const deleteRace = (person: number, race: Race) => remove(`api/people/${person}/races`, { ...race })
