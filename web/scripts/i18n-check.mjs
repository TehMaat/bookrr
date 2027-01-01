// Translation check (#95), run by `npm run lint`: every text passed to t(), tk() or tn() in src/,
// and every message of the server (scripts/server-messages.mjs, translated by tr()), must have its
// Italian translation in src/lib/i18n/it.ts, with the same {placeholders}.

import fs from "node:fs"
import path from "node:path"
import { fileURLToPath } from "node:url"

import { serverMessages } from "./server-messages.mjs"

const src = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..", "src")
const STR = String.raw`"((?:[^"\\]|\\.)*)"`
const CALLS = [new RegExp(String.raw`(?<![\w.])(?:t|tk)\(\s*${STR}`, "g"), new RegExp(String.raw`(?<![\w.])tn\([^"]*?,\s*${STR}\s*,\s*${STR}`, "g")]

function files(dir) {
  return fs.readdirSync(dir, { withFileTypes: true }).flatMap((e) => {
    const p = path.join(dir, e.name)
    if (e.isDirectory()) return e.name === "i18n" ? [] : files(p)
    return /\.(ts|tsx)$/.test(e.name) && !p.endsWith(path.join("lib", "i18n.ts")) ? [p] : []
  })
}

export function used() {
  const out = new Map()
  for (const f of files(src)) {
    const text = fs.readFileSync(f, "utf8")
    for (const re of CALLS) {
      for (const m of text.matchAll(re)) {
        for (const s of m.slice(1)) if (s !== undefined) out.set(JSON.parse(`"${s}"`), path.relative(src, f))
      }
    }
  }
  return out
}

export function dictionary() {
  const text = fs.readFileSync(path.join(src, "lib", "i18n", "it.ts"), "utf8")
  const out = new Map()
  for (const m of text.matchAll(new RegExp(String.raw`^\s*${STR}\s*:\s*${STR},?\s*$`, "gm"))) {
    out.set(JSON.parse(`"${m[1]}"`), JSON.parse(`"${m[2]}"`))
  }
  return out
}

const ph = (s) => [...s.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort().join(",")
const it = dictionary()
if (process.argv[1] !== fileURLToPath(import.meta.url)) {
  // imported for its functions: no check
} else {
const missing = [...used(), ...serverMessages()].filter(([k]) => !it.has(k)).map(([k, f]) => `${f}: ${k}`)
const wrong = [...it].filter(([k, v]) => ph(k) !== ph(v)).map(([k]) => k)
// tr() makes a named group of each placeholder: twice the same name breaks every message of the server.
const twice = [...it.keys()].filter((k) => /\{(\w+)\}.*\{\1\}/s.test(k))
for (const m of missing) console.error(`missing Italian translation · ${m}`)
for (const w of wrong) console.error(`placeholders differ · ${w}`)
for (const k of twice) console.error(`placeholder repeated · ${k}`)
if (missing.length || wrong.length || twice.length) process.exit(1)
console.log(`i18n: ${it.size} Italian translations, none missing.`)
}
