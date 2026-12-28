// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
import { describe, expect, it } from 'bun:test'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

const TOKENS = fileURLToPath(new URL('../index.css', import.meta.url))
const css = readFileSync(TOKENS, 'utf8')

/** First top-level block for `selector`, with its balanced closing brace. */
function block(selector: string): string {
  const start = css.indexOf(`${selector} {`)
  if (start < 0) throw new Error(`missing ${selector} block in index.css`)
  let depth = 0
  for (let i = css.indexOf('{', start); i < css.length; i++) {
    if (css[i] === '{') depth++
    else if (css[i] === '}' && --depth === 0) return css.slice(start, i + 1)
  }
  throw new Error(`unclosed ${selector} block in index.css`)
}

function customProperties(source: string): Set<string> {
  return new Set(source.match(/--[\w-]+(?=\s*:)/g) ?? [])
}

// `.glyph-light` is an island that can sit inside `.dark`, so every themed
// token `.dark` rebinds must also be rebound there; otherwise body text,
// shadcn card/sidebar surfaces, topology FX and chart series keep dark values.
describe('glyph-light island tokens', () => {
  const dark = customProperties(block('.dark'))
  const light = customProperties(block('.glyph-light'))
  const themed = [...dark].filter(
    (token) => token.startsWith('--app-') || token.startsWith('--topo-') || token.startsWith('--9x-chart-'),
  )

  it('has a non-empty themed token set to compare', () => {
    expect(themed.length).toBeGreaterThan(0)
  })

  it('rebinds every themed token that .dark rebinds', () => {
    expect(themed.filter((token) => !light.has(token))).toEqual([])
  })
})
