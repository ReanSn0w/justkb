import catalog from '../../internal/palette/colors.json'
import { contrastTextColor } from './color'

export const palette = catalog
export const defaultColor = palette[0]!.light.accent
export function colorFamily(value: string) {
  return palette.find(
    (item) => item.key === value.toLowerCase() || item.light.accent === value.toLowerCase(),
  )
}
export function labelStyle(value: string) {
  const family = colorFamily(value)
  return family
    ? {
        backgroundColor: `light-dark(${family.light.soft}, ${family.dark.soft})`,
        color: `light-dark(${family.light.text}, ${family.dark.text})`,
      }
    : { backgroundColor: value, color: contrastTextColor(value) }
}
export function swatchStyle(value: string) {
  const family = colorFamily(value)
  return family
    ? {
        backgroundColor: `light-dark(${family.light.accent}, ${family.dark.accent})`,
        color: 'light-dark(#ffffff, #141d29)',
      }
    : { backgroundColor: value, color: contrastTextColor(value) }
}
