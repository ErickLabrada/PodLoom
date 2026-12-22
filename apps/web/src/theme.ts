export type Theme = 'dark' | 'light'

export const THEME_STORAGE_KEY = 'podloom-theme'

export function initialTheme(): Theme {
  return localStorage.getItem(THEME_STORAGE_KEY) === 'light' ? 'light' : 'dark'
}

export function applyTheme(theme: Theme) {
  document.documentElement.dataset.theme = theme
  // The browser's own bar on phones.
  const background = getComputedStyle(document.documentElement).getPropertyValue('--color-background').trim()
  if (background) document.querySelector('meta[name="theme-color"]')?.setAttribute('content', background)
}

export function saveTheme(theme: Theme) {
  localStorage.setItem(THEME_STORAGE_KEY, theme)
}
