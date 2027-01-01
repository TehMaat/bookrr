// Takes the screenshots of the documentation from a running demo
// (go run ./scripts/demo), into docs/img/screenshot/<lang>/. Needs Playwright with
// Chromium: npx playwright install chromium, if it is not installed yet.
//
//	node scripts/demo/screenshots.mjs [http://127.0.0.1:8080] [en|it]
// Without a language, both. Files are named <page>-light.png or <page>-dark.png.
import { mkdirSync } from "node:fs"
import { createRequire } from "node:module"
import { dirname, join } from "node:path"
import { fileURLToPath } from "node:url"

const require = createRequire(import.meta.url)
const { chromium } = require("playwright")

const base = process.argv[2] ?? "http://127.0.0.1:8080"
const langs = process.argv[3] ? [process.argv[3]] : ["en", "it"]
const docs = join(dirname(fileURLToPath(import.meta.url)), "../../docs/img/screenshot")
// The interface texts the script clicks, in the language of the shot (web/src/lib/i18n/it.ts).
const it = (await import("../../web/scripts/i18n-check.mjs")).dictionary()
let lang = "en"
let out = ""
const tx = (text) => (lang === "it" ? (it.get(text) ?? text) : text)

const get = async (path) => (await fetch(base + path)).json()
const sleep = (ms) => new Promise((r) => setTimeout(r, ms))

// The demo is ready once the uploads on the tracker were read.
for (let i = 0; ; i++) {
  const releases = await get("/api/releases")
  if (releases.syncedAt && !releases.state?.running) break
  if (i === 0) console.log("waiting for the demo to read the tracker…")
  await sleep(3000)
}

const browser = await chromium.launch()
const shoot = async (name, hash, { dark = false, width = 1440, height = 900, act } = {}) => {
  const page = await browser.newPage({ viewport: { width, height }, colorScheme: dark ? "dark" : "light" })
  await page.addInitScript((l) => {
    localStorage.setItem("bookrr-theme", "system")
    localStorage.setItem("bookrr-lang", l)
  }, lang)
  await page.goto(`${base}/#${hash}`)
  await page.waitForLoadState("networkidle")
  await sleep(600)
  if (act) await act(page)
  await sleep(400)
  await page.screenshot({ path: join(out, `${name}-${dark ? "dark" : "light"}.png`) })
  await page.close()
  console.log(name)
}

for (lang of langs) {
  out = join(docs, lang)
  mkdirSync(out, { recursive: true })
  console.log(`— ${lang}`)
  await shoot("torrents", "torrents")
  await shoot("alerts", "alerts")
  await shoot("resolve", "alerts", { act: (p) => p.getByRole("button", { name: tx("Set location") }).last().click() })
}

// The open alert shows on every page: handled, the other pages are clearer.
const disks = await get("/api/disks")
for (const a of await get("/api/alerts?open=1")) {
  await fetch(`${base}/api/alerts/${a.id}/resolve`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ resolution: "Moved to Archive 02 · /Series", archive: { diskId: disks.find((d) => d.label === "Archive 02")?.id ?? null, path: "/Series", notes: "" } }),
  })
}

for (lang of langs) {
  out = join(docs, lang)
  console.log(`— ${lang}`)
  await shoot("torrents", "torrents", { dark: true })
  await shoot("torrent-details", "torrents", {
    act: (p) => p.getByText("Starfall.Courier.2019", { exact: false }).first().click(),
  })
  await shoot("releases", "torrents/uploads")
  await shoot("disks", "disks")
  await shoot("disk-archives", "disks/1")
  await shoot("clients", "clients")
  await shoot("settings", "torrents", { act: (p) => p.getByRole("button", { name: tx("Settings") }).click() })
  // Only the preview: nothing is sent to the demo's Yamtrack.
  await shoot("film-lists", "torrents", {
    height: 1740,
    act: async (p) => {
      await p.getByRole("button", { name: tx("Settings") }).click()
      await p.getByRole("tab", { name: tx("Archived lists") }).click()
      const yamtrack = p.getByRole("region", { name: "Yamtrack" })
      await yamtrack.getByRole("button", { name: tx("Preview") }).click()
      await yamtrack.getByRole("button", { name: tx("Create the list and start") }).waitFor()
    },
  })
  await shoot("logs", "logs")
  await shoot("mobile", "disks/1", { width: 390, height: 844 })

  // A listing of Archive 01 pasted on its page: only the preview, nothing is archived.
  const gb = 2 ** 30
  const listing = [
    [61 * gb, "Films/Starfall.Courier.2019.2160p.UHD.BluRay.REMUX.DV.HDR.HEVC.TrueHD.7.1.ITA.ENG-NOVA/Starfall.Courier.2019.2160p.UHD.BluRay.REMUX.DV.HDR.HEVC.TrueHD.7.1.ITA.ENG-NOVA.mkv"],
    // Copied from Radarr's library: renamed, recognized by its size.
    [29 * gb, "Films/The Quiet Orchard (2016)/The Quiet Orchard (2016) Remux-1080p.mkv"],
    [7 * gb, "Films/Paper.Lanterns.2021.1080p.AMZN.WEB-DL.DDP5.1.H.264.ITA.ENG-NOVA/Paper.Lanterns.2021.1080p.AMZN.WEB-DL.DDP5.1.H.264.ITA.ENG-NOVA.mkv"],
    [40 * gb, "Series/Harbor.Lights.S01.2160p.ATVP.WEB-DL.DDP5.1.Atmos.DV.H.265.ITA.ENG-NOVA/part1.mkv"],
    [21 * gb, "Series/Velvet.Static.S01.1080p.WEB-DL.DDP5.1.H.264.ITA.ENG-NOVA/season.mkv"],
    [2 * gb, "Misc/holiday-videos/2019.mp4"],
  ]
    .map(([size, path]) => `${size} ${path}`)
    .join("\n")
  await shoot("disk-listing", "disks/1", {
    height: 1000,
    act: async (p) => {
      await p.getByRole("button", { name: tx("Read a listing") }).click()
      await p.locator("textarea").fill(listing)
      await p.getByRole("button", { name: tx("Analyze") }).click()
      await p.getByText(lang === "it" ? "selezionati" : "selected").waitFor()
      await p.getByRole("button", { name: tx("Keep the files") }).click()
    },
  })
}

// The login (#119), last: from here on the API wants it.
const login = { username: "admin", password: "demo-password" }
const json = { "Content-Type": "application/json" }
await fetch(`${base}/api/auth/user`, { method: "PUT", headers: json, body: JSON.stringify(login) })
for (lang of langs) {
  out = join(docs, lang)
  console.log(`— ${lang}`)
  await shoot("login", "torrents", { width: 1024, height: 640 })
  await shoot("access", "torrents", {
    act: async (p) => {
      await p.locator("#login-user").fill(login.username)
      await p.locator("#login-password").fill(login.password)
      await p.getByRole("button", { name: tx("Log in") }).click()
      await p.getByRole("button", { name: tx("Settings") }).click()
      await p.getByRole("tab", { name: tx("Access") }).click()
    },
  })
}
await fetch(`${base}/api/auth/user`, {
  method: "DELETE",
  headers: { ...json, Authorization: "Basic " + btoa(`${login.username}:${login.password}`) },
  body: JSON.stringify({ currentPassword: login.password }),
})

await browser.close()
