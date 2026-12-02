// The messages of the server (#95): the texts the Go code sends to the interface, as errors of the
// API (writeError), as fields of what it returns (.Error, .Message, .Reason) or as errors (errors.New, fmt.Errorf) that reach it through err.Error(). The
// interface translates them with tr(); scripts/i18n-check.mjs fails if one has no Italian
// translation in src/lib/i18n/it.ts. The %s, %d, %v, %q and %w verbs, and the values joined with +,
// become the placeholders {a}, {b}, {c}... in the order they appear.

import fs from "node:fs"
import path from "node:path"
import { fileURLToPath } from "node:url"

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..", "..")
const GO_STR = String.raw`"(?:[^"\\]|\\.)*"`

function goFiles(dir) {
  return fs.readdirSync(dir, { withFileTypes: true }).flatMap((e) => {
    const p = path.join(dir, e.name)
    if (e.isDirectory()) return goFiles(p)
    return e.name.endsWith(".go") && !e.name.endsWith("_test.go") ? [p] : []
  })
}

const NAMES = "abcdefghij"

/** A Go format string with its verbs as placeholders. */
function fromFormat(s, start = 0) {
  let i = start
  const text = JSON.parse(s).replace(/%[-+# 0-9.]*[sdvqwxft]/g, () => `{${NAMES[i++]}}`)
  return { text, next: i }
}

/** An expression of string literals and values joined with +, as one text with placeholders. */
function fromConcat(expr) {
  const parts = []
  let rest = expr.trim()
  let i = 0
  const lit = new RegExp(`^${GO_STR}`)
  while (rest) {
    const m = lit.exec(rest)
    if (m) {
      parts.push(JSON.parse(m[0]))
      rest = rest.slice(m[0].length).trim()
    } else {
      // a value: up to the next + at depth 0
      let depth = 0
      let j = 0
      for (; j < rest.length; j++) {
        const c = rest[j]
        if (c === "(" || c === "[") depth++
        else if (c === ")" || c === "]") depth--
        else if (c === '"') {
          const q = lit.exec(rest.slice(j))
          if (q) j += q[0].length - 1
        } else if (c === "+" && depth === 0) break
      }
      parts.push(`{${NAMES[i++]}}`)
      rest = rest.slice(j).trim()
    }
    if (rest.startsWith("+")) rest = rest.slice(1).trim()
  }
  return parts.join("")
}

/** The arguments of the call whose ( is at src[open], split at the top-level commas. */
function callArgs(src, open) {
  const args = []
  let depth = 0
  let start = open + 1
  for (let j = open + 1; j < src.length; j++) {
    const c = src[j]
    if (c === '"' || c === "`") {
      const end = c === "`" ? src.indexOf("`", j + 1) : (new RegExp(`^${GO_STR}`).exec(src.slice(j))?.[0].length ?? 1) + j - 1
      j = end
    } else if (c === "(" || c === "[" || c === "{") depth++
    else if (c === ")" || c === "]" || c === "}") {
      if (depth === 0) {
        args.push(src.slice(start, j).trim())
        return args
      }
      depth--
    } else if (c === "," && depth === 0) {
      args.push(src.slice(start, j).trim())
      start = j + 1
    }
  }
  return args
}

// The summaries of a sync or a check are parts joined with ", " (or " · "): tr() translates them
// part by part. These parts, with the words that plural() chooses in internal/gaps, are written here;
// the others come from the Sprintf of the summaries.
const SUMMARY_PARTS = [
  "{a} collection", "{a} collections", "{a} saga", "{a} sagas", "{a} missing film", "{a} missing films",
  "{a} missing season", "{a} missing seasons",
]
const SUMMARY = new RegExp(String.raw`(?:append\(parts, |\[\]string\{|(?:result|res|s) (?::=|\+=) )fmt\.Sprintf\((${GO_STR})`, "g")

/** A format split into its parts, each with its own placeholders from {a}; the parts with a %s
 * (a word chosen by plural()) are in SUMMARY_PARTS. */
function summaryParts(format) {
  return JSON.parse(format)
    .split(", ")
    .filter((part) => part.trim() && !part.includes("%s"))
    .map((part) => fromFormat(JSON.stringify(part.trim())).text)
}

/** Every message of the server, with the file it comes from. */
export function serverMessages() {
  const out = new Map()
  const add = (text, file) => {
    if (/[a-zA-Z]{2}/.test(text.replace(/\{\w\}/g, "")) && !out.has(text)) out.set(text, path.relative(root, file))
  }
  for (const part of SUMMARY_PARTS) add(part, path.join(root, "internal", "gaps"))
  for (const f of [...goFiles(path.join(root, "internal")), ...goFiles(path.join(root, "cmd"))]) {
    const src = fs.readFileSync(f, "utf8")
    for (const m of src.matchAll(SUMMARY)) for (const part of summaryParts(m[1])) add(part, f)
    for (const m of src.matchAll(/\b(errors\.New|fmt\.Errorf)\(/g)) {
      const [first] = callArgs(src, m.index + m[0].length - 1)
      if (!first?.startsWith('"')) continue
      if (m[1] === "errors.New") add(fromConcat(first), f)
      else if (new RegExp(`^${GO_STR}$`).test(first)) add(fromFormat(first).text, f)
    }
    for (const m of src.matchAll(/\.(?:Error|Message|Reason) = (".*)$/gm)) add(fromConcat(m[1]), f)
    for (const m of src.matchAll(/writeError\(w, [^,]+, (.*)\)\s*$/gm)) {
      const arg = m[1].trim()
      const sprintf = new RegExp(`^fmt\\.Sprintf\\((${GO_STR})`).exec(arg)
      if (sprintf) add(fromFormat(sprintf[1]).text, f)
      else if (arg.startsWith('"')) add(fromConcat(arg), f)
    }
  }
  return out
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  for (const [text, file] of serverMessages()) console.log(`${file}\t${text}`)
}
