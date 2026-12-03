/**
 * How large the window's content is, in the same steps VS Code uses.
 *
 * Level 0 is the size the interface was designed at. Each step multiplies by
 * 1.2, so one step up is 120% and one step down is about 83%. Zooming in
 * stops at 8, about 430%, where the window no longer fits a screen. Zooming
 * out goes past VS Code's own floor of −8 (about 23%) down to −16, about 5%,
 * so a large display can still shrink the whole layout.
 *
 * THE LEVEL IS THE PREFERENCE, NOT THE FACTOR. A stored 2 still means "two
 * steps up" if the formula is ever tuned. A hand-edited fraction, or a level
 * outside the range, is refused: it must not become a size the keyboard
 * cannot step back to, and it must not look like a choice nobody made.
 */

export const MIN_UI_ZOOM_LEVEL = -16
export const MAX_UI_ZOOM_LEVEL = 8
export const DEFAULT_UI_ZOOM_LEVEL = 0

/** The factor the window should apply for a level. 1 is 100%. */
export function uiZoomFactor(level: number): number {
  return 1.2 ** clampUiZoomLevel(level)
}

/** The same factor, as the percentage a status bar shows. */
export function uiZoomPercent(level: number): number {
  return Math.round(uiZoomFactor(level) * 100)
}

/** The nearest level inside the range, or the default when the value is not a number. */
export function clampUiZoomLevel(level: number): number {
  if (!Number.isFinite(level)) return DEFAULT_UI_ZOOM_LEVEL
  return Math.min(MAX_UI_ZOOM_LEVEL, Math.max(MIN_UI_ZOOM_LEVEL, Math.round(level)))
}

/**
 * Reads a stored level back, or undefined when it is not one.
 *
 * Out of range is a refusal rather than a clamp: a 100 written by a future
 * build, or by hand, must not silently become 8 and look like a choice.
 */
export function readUiZoomLevel(raw: unknown): number | undefined {
  if (typeof raw !== 'number' || !Number.isInteger(raw)) return undefined
  if (raw < MIN_UI_ZOOM_LEVEL || raw > MAX_UI_ZOOM_LEVEL) return undefined
  return raw
}
