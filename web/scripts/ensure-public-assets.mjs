import { copyFileSync, existsSync, mkdirSync, readdirSync, statSync } from 'node:fs'
import { basename, dirname, join, relative } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const clientDir = join(root, 'node_modules', '.cache', 'nuxt', '.nuxt', 'dist', 'client')
const publicDir = join(root, '.output', 'public')

function walkFiles(dir) {
  if (!existsSync(dir)) return []
  const result = []
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const full = join(dir, entry.name)
    if (entry.isDirectory()) {
      result.push(...walkFiles(full))
    } else if (entry.isFile()) {
      result.push(full)
    }
  }
  return result
}

function copyRecursive(srcDir, destDir) {
  for (const source of walkFiles(srcDir)) {
    const target = join(destDir, relative(srcDir, source))
    mkdirSync(dirname(target), { recursive: true })
    if (!existsSync(target) || statSync(target).size !== statSync(source).size) {
      copyFileSync(source, target)
    }
  }
}

if (!existsSync(clientDir)) {
  console.warn(`[assets] skip: Nuxt client dist not found at ${clientDir}`)
  process.exit(0)
}

mkdirSync(publicDir, { recursive: true })
copyRecursive(clientDir, publicDir)

const clientAssets = walkFiles(join(clientDir, '_nuxt')).map((file) => basename(file)).sort()
const publicAssets = new Set(walkFiles(join(publicDir, '_nuxt')).map((file) => basename(file)))
const missing = clientAssets.filter((name) => !publicAssets.has(name))

if (missing.length > 0) {
  console.error(`[assets] missing public Nuxt assets: ${missing.join(', ')}`)
  process.exit(1)
}

console.log(`[assets] Nuxt public assets verified: ${clientAssets.length} files`)
