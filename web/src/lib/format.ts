import { locale, t } from "@/lib/i18n"
const units = ["B", "KB", "MB", "GB", "TB", "PB"]

export function formatBytes(n: number): string {
  if (!n || n <= 0) return "—"
  let i = 0
  let v = n
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024
    i++
  }
  return `${v.toFixed(v >= 100 || i === 0 ? 0 : v >= 10 ? 1 : 2)} ${units[i]}`
}

/** Parses "4 TB", "500gb", "1.5 T" or a plain byte count. */
export function parseBytes(s: string): number {
  const m = s.trim().match(/^([\d.,]+)\s*([kmgtp]?)(i?b)?$/i)
  if (!m) return 0
  const v = parseFloat(m[1].replace(",", "."))
  const exp = ["", "k", "m", "g", "t", "p"].indexOf(m[2].toLowerCase())
  return Math.round(v * 1024 ** Math.max(exp, 0))
}

const dateFmt = new Intl.DateTimeFormat(locale(), { dateStyle: "short", timeStyle: "short" })

export function formatDate(s: string | null | undefined): string {
  if (!s) return "—"
  const d = new Date(s)
  return isNaN(d.getTime()) ? s : dateFmt.format(d)
}

const dayFmt = new Intl.DateTimeFormat(locale(), { dateStyle: "short" })

/** Only the day, as "13/11/2026". */
export function formatDay(s: string | null | undefined): string {
  if (!s) return "—"
  const d = new Date(s)
  return isNaN(d.getTime()) ? s : dayFmt.format(d)
}

const rtf = new Intl.RelativeTimeFormat(locale(), { numeric: "auto" })

export function formatRelative(s: string | null | undefined): string {
  if (!s) return t("never")
  const diff = (new Date(s).getTime() - Date.now()) / 1000
  const abs = Math.abs(diff)
  if (abs < 60) return rtf.format(Math.round(diff), "second")
  if (abs < 3600) return rtf.format(Math.round(diff / 60), "minute")
  if (abs < 86400) return rtf.format(Math.round(diff / 3600), "hour")
  return rtf.format(Math.round(diff / 86400), "day")
}

const states: Record<string, string> = {
  uploading: t("Seeding"),
  stalledUP: t("Seeding (stalled)"),
  forcedUP: t("Forced seeding"),
  queuedUP: t("Queued (seed)"),
  pausedUP: t("Paused"),
  stoppedUP: t("Stopped"),
  checkingUP: t("Checking"),
  downloading: t("Downloading"),
  stalledDL: t("Download stalled"),
  forcedDL: t("Forced download"),
  queuedDL: t("Queued"),
  pausedDL: t("Paused (incomplete)"),
  stoppedDL: t("Stopped (incomplete)"),
  checkingDL: t("Checking"),
  metaDL: t("Metadata"),
  forcedMetaDL: t("Metadata"),
  checkingResumeData: t("Checking"),
  moving: t("Moving"),
  missingFiles: t("Missing files"),
  error: t("Error"),
}

export function formatState(s: string): string {
  return states[s] ?? s
}

const downloadStates = new Set([
  "downloading",
  "stalledDL",
  "forcedDL",
  "queuedDL",
  "pausedDL",
  "stoppedDL",
  "checkingDL",
  "metaDL",
  "forcedMetaDL",
])

/** True when the client hasn't finished downloading the torrent yet. */
export function isDownloading(l: { state: string; progress: number }): boolean {
  return downloadStates.has(l.state) || (l.progress < 1 && !isErrorState(l.state))
}

/** qBittorrent's added_on is a unix timestamp in seconds. */
export function formatUnix(ts: number): string {
  return ts > 0 ? dateFmt.format(new Date(ts * 1000)) : "—"
}

export function isErrorState(s: string): boolean {
  return s === "missingFiles" || s === "error"
}

const intFmt = new Intl.NumberFormat(locale())
const yearsFmt = new Intl.NumberFormat(locale(), { maximumFractionDigits: 1 })

/** Power-on hours, e.g. "28,734 h (3.3 years)". */
export function formatHours(h: number): string {
  if (!h || h <= 0) return "—"
  const years = h / (24 * 365)
  return years >= 0.1 ? t("{hours} h ({years} years)", { hours: intFmt.format(h), years: yearsFmt.format(years) }) : `${intFmt.format(h)} h`
}

/** Badge variant for a SMART health status (PASSED, OK, Good, FAILED, Caution…). */
export function healthVariant(h: string): "success" | "destructive" | "warning" {
  if (/pass|^ok|good|buon/i.test(h)) return "success"
  if (/fail|bad|cattiv/i.test(h)) return "destructive"
  return "warning"
}

/** A minimum resolution as a badge: "1080p" → "FHD", "2160p" → "4K"; "" when none. */
export function resolutionShort(resolution: string) {
  switch (resolution) {
    case "480p":
    case "576p":
      return "SD"
    case "720p":
      return "HD"
    case "1080p":
      return "FHD"
    case "2160p":
      return "4K"
    case "4320p":
      return "8K"
    default:
      return resolution
  }
}

/** Whether two addresses are the same, as the server compares them: a saved password or key goes only to its own address. */
export function sameAddress(a: string, b: string): boolean {
  const norm = (s: string) => s.trim().replace(/\/+$/, "").toLowerCase()
  return norm(a) === norm(b)
}
