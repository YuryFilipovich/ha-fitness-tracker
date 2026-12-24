/**
 * What a postcard can show. The words are also asked from an AI assistant and checked in
 * backend/internal/journey/milestones.go; keep both lists the same.
 *
 * They are apart from the drawings in scenes.ts, because Today needs journey.ts but no drawing.
 */
export const scenes = {
  mountains: 'Mountains',
  hills: 'Hills',
  fields: 'Fields',
  vineyard: 'Vineyard',
  forest: 'Forest',
  lake: 'Lake',
  river: 'River',
  sea: 'Sea',
  harbour: 'Harbour',
  oldtown: 'Old town',
  city: 'Big city',
  castle: 'Castle',
  church: 'Church',
  ruins: 'Ancient ruins',
  desert: 'Desert',
  steppe: 'Steppe',
  temple: 'Temple',
  mosque: 'Mosque',
} as const
export type Scene = keyof typeof scenes
export const isScene = (word: string | undefined): word is Scene => !!word && Object.hasOwn(scenes, word)
