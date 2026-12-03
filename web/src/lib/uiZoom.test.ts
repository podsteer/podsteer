import { describe, expect, it } from 'vitest'

import {
  clampUiZoomLevel,
  DEFAULT_UI_ZOOM_LEVEL,
  MAX_UI_ZOOM_LEVEL,
  MIN_UI_ZOOM_LEVEL,
  readUiZoomLevel,
  uiZoomFactor,
  uiZoomPercent,
} from './uiZoom'

describe('window zoom', () => {
  it('is 100% at level 0, and each step is 20%', () => {
    expect(uiZoomFactor(0)).toBe(1)
    expect(uiZoomFactor(1)).toBeCloseTo(1.2)
    expect(uiZoomFactor(2)).toBeCloseTo(1.44)
    expect(uiZoomFactor(-1)).toBeCloseTo(1 / 1.2)
  })

  it('shrinks well past a quarter of the designed size', () => {
    // The first floor was VS Code's −8, about 23%. A large display still
    // wanted the layout smaller than that, so the floor is −16, about 5%.
    expect(uiZoomPercent(MIN_UI_ZOOM_LEVEL)).toBeLessThanOrEqual(6)
    expect(uiZoomFactor(MIN_UI_ZOOM_LEVEL)).toBeCloseTo(1.2 ** -16)
  })

  it('rounds to a whole step and stays inside the range', () => {
    expect(clampUiZoomLevel(1.4)).toBe(1)
    expect(clampUiZoomLevel(MIN_UI_ZOOM_LEVEL - 3)).toBe(MIN_UI_ZOOM_LEVEL)
    expect(clampUiZoomLevel(MAX_UI_ZOOM_LEVEL + 3)).toBe(MAX_UI_ZOOM_LEVEL)
    expect(clampUiZoomLevel(Number.NaN)).toBe(DEFAULT_UI_ZOOM_LEVEL)
  })

  it('refuses a stored value that is not a whole level in range', () => {
    expect(readUiZoomLevel(2)).toBe(2)
    expect(readUiZoomLevel(0)).toBe(0)
    expect(readUiZoomLevel(1.5)).toBeUndefined()
    expect(readUiZoomLevel(100)).toBeUndefined()
    expect(readUiZoomLevel('2')).toBeUndefined()
    expect(readUiZoomLevel(undefined)).toBeUndefined()
  })
})
