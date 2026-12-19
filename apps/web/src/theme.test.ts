import { describe, expect, it } from 'vitest'
import { applyTheme, initialTheme, saveTheme, THEME_STORAGE_KEY } from './theme'

describe('theme', () => {
  it('defaults to dark when nothing was saved', () => {
    expect(initialTheme()).toBe('dark')
  })

  it('uses the saved choice', () => {
    localStorage.setItem(THEME_STORAGE_KEY, 'light')
    expect(initialTheme()).toBe('light')
  })

  it('ignores unknown saved values', () => {
    localStorage.setItem(THEME_STORAGE_KEY, 'neon')
    expect(initialTheme()).toBe('dark')
  })

  it('applies the theme to the document and saves it', () => {
    applyTheme('light')
    saveTheme('light')
    expect(document.documentElement.dataset.theme).toBe('light')
    expect(localStorage.getItem(THEME_STORAGE_KEY)).toBe('light')
  })
})
