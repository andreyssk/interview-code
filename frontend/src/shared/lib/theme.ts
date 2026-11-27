import { readStorage, writeStorage } from './storage'

export const themes = ['light', 'dark'] as const
export type Theme = (typeof themes)[number]

/** The theme currently applied to the page (themes are CSS variable sets keyed by <html data-theme>). */
export function currentTheme(): Theme {
  return document.documentElement.dataset.theme === 'light' ? 'light' : 'dark'
}

export function applyTheme(theme: Theme) {
  document.documentElement.dataset.theme = theme
  writeStorage('theme', theme)
}

/** Re-applies the saved theme at startup (index.html does the same before first paint to avoid a flash). */
export function restoreTheme() {
  const saved = readStorage('theme')
  // The former Apple light theme was saved as 'apple'.
  document.documentElement.dataset.theme = saved === 'light' || saved === 'apple' ? 'light' : 'dark'
}
