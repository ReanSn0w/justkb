import { expect, it } from 'vitest'
import { palette, colorFamily, labelStyle, swatchStyle } from './palette'
import { contrastRatio } from './color'
it('has fourteen stable families with readable themed roles', () => {
  expect(palette).toHaveLength(14)
  expect(new Set(palette.map((f) => f.light.accent)).size).toBe(14)
  for (const family of palette) {
    expect(colorFamily(family.light.accent.toUpperCase())?.key).toBe(family.key)
    for (const [theme, foreground] of [
      [family.light, '#ffffff'],
      [family.dark, '#141d29'],
    ] as const) {
      expect(contrastRatio(theme.soft, theme.text)).toBeGreaterThanOrEqual(4.5)
      expect(contrastRatio(theme.accent, foreground)).toBeGreaterThanOrEqual(4.5)
    }
  }
})
it('does not approximate or rewrite legacy values', () => {
  expect(colorFamily('#275da9')).toBeUndefined()
  expect(labelStyle('#123456')).toEqual({ backgroundColor: '#123456', color: '#FFFFFF' })
})

it('previews the exact label fill and text for every family and legacy value', () => {
  for (const value of [...palette.map((f) => f.light.accent), '#123456']) {
    expect(swatchStyle(value)).toEqual(labelStyle(value))
  }
})
