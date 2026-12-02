import { cpSync, rmSync, mkdirSync, existsSync } from 'node:fs'
import { dirname } from 'node:path'

const src = '.output/public'
const dst = '../internal/web/static'

if (!existsSync(src)) {
  console.error('ERROR: .output/public is missing. Did "nuxt generate" run?')
  process.exit(1)
}

// The Docker/deploy UI stage has no pre-existing internal/web tree, so create
// the parent directory before copying (rmSync alone only removes a child).
mkdirSync(dirname(dst), { recursive: true })
rmSync(dst, { recursive: true, force: true })
cpSync(src, dst, { recursive: true })

if (!existsSync(`${dst}/index.html`)) {
  console.error('ERROR: copy finished but internal/web/static/index.html is missing')
  process.exit(1)
}

console.log(`Copied ${src} → ${dst}`)
