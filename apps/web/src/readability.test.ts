import { describe, expect, it } from 'vitest'
import css from './index.css?raw'

const theme = (name: string) => {
  const block = css.slice(css.indexOf(`:root[data-theme='${name}']`))
  return Object.fromEntries([...block.slice(0, block.indexOf('}')).matchAll(/--color-([\w-]+): (#[0-9a-f]{6})/g)].map((m) => [m[1], m[2]]))
}

function luminance(hex: string) {
  const [r, g, b] = [1, 3, 5].map((i) => {
    const c = parseInt(hex.slice(i, i + 2), 16) / 255
    return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4
  })
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}

function contrast(a: string, b: string) {
  const [light, dark] = [luminance(a), luminance(b)].sort((x, y) => y - x)
  return (light + 0.05) / (dark + 0.05)
}

describe('readability', () => {
  it.each(['dark', 'light'])('keeps text clear of its background in the %s theme', (name) => {
    const color = theme(name)
    for (const surface of ['background', 'card', 'muted']) {
      expect(contrast(color['muted-foreground'], color[surface]), `muted text on ${surface}`).toBeGreaterThanOrEqual(7)
      for (const text of ['destructive', 'accent-text']) expect(contrast(color[text], color[surface]), `${text} on ${surface}`).toBeGreaterThanOrEqual(4.5)
    }
  })

  it('has no text under 12px', () => {
    const sizes = [...css.matchAll(/(?:font-size|--text-\w+): ([\d.]+)rem/g)].map((m) => Number(m[1]) * 16)
    expect(sizes.length).toBeGreaterThan(0)
    expect(Math.min(...sizes)).toBeGreaterThanOrEqual(12)
  })

  it('breaks long words instead of letting them out of their place', () => {
    for (const place of ['.dialog', '.project-cell', '.user-cell-text', '.review-head']) {
      const rules = [...css.replace(/\r|\/\*[^]*?\*\//g, '').matchAll(/^([^\s@{}\n][^{}]*?) \{([^}]*)\}/gm)].filter((m) => m[1].split(/,\s*/).includes(place))
      expect(rules.map((m) => m[2]).join(''), place).toContain('overflow-wrap: anywhere')
    }
  })

  it('keeps tables and their hidden labels from widening the page', () => {
    expect(css.replace(/\r/g, '')).toMatch(/\.table-wrap \{\n  position: relative;/)
  })
})
