// Promo illustrations produced by scripts/optimize-promo.sh into /promo.
// Sizes must match the spec table in that script.
const SIZES: Record<string, [number, number]> = {
  'kb-hero': [1920, 960],
  'kb-hero-mobile': [1080, 720],
  'kb-table': [1600, 800],
  'kb-mico': [900, 450],
  'kb-korsan': [900, 450],
  'kb-karasakal': [900, 450],
  'kb-liman': [800, 400],
  'kb-acikdeniz': [800, 400],
  'kb-dutchman': [1600, 800],
  'kb-plank': [1600, 800],
  'yk-hero': [1920, 960],
  'yk-hero-mobile': [1080, 720],
  'home-hero': [1920, 960],
}

/** URL of an illustration; `small` picks the lighter variant. */
export function promo(name: keyof typeof SIZES | string, small = true): string {
  const s = SIZES[name]
  if (!s) return ''
  return `/promo/${name}-${small ? s[1] : s[0]}.webp`
}

/** Warm the browser cache so pop-ups never open with an empty image. */
export function preload(names: string[]) {
  for (const n of names) {
    const img = new Image()
    img.src = promo(n)
  }
}
