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

  it('colours the browser bar like the page', () => {
    document.head.innerHTML = '<meta name="theme-color" content="#000000">'
    document.documentElement.style.setProperty('--color-background', '#f7f7fb')
    applyTheme('light')
    expect(document.querySelector('meta[name="theme-color"]')).toHaveAttribute('content', '#f7f7fb')
  })
})
