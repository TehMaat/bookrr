import { lang, tr } from "@/lib/i18n"

export type Location = {
  clientId: number
  clientName: string
  savePath: string
  state: string
  progress: number
  ratio: number
  tags: string
  category: string
  addedOn: number
  seenAt: string
}

export type Archive = {
  id: number
  diskId: number | null
  diskLabel: string
  diskSerial: string
  diskKind: string
  path: string
  notes: string
  createdAt: string
  /** "s3" when found in the disk's bucket: kept in sync with it, not edited by hand. */
  source: string
}

export type Adoption = {
  id: number
  adopterId: number
  adopterName: string
  notes: string
  createdAt: string
}

export type Alert = {
  id: number
  hash: string
  torrentName: string
  /** "s3": the torrent is no longer in the bucket of a cloud archive. */
  source: "sync" | "webhook" | "s3"
  clientName: string
  message: string
  createdAt: string
  resolvedAt: string | null
  resolution: string
}

export type TorrentStatus = "client" | "missing" | "archived" | "adopted" | "unknown"

/** Thresholds of the archive rule, from the settings. */
export type ArchiveRule = { minOthers: number; minCompleted: number; days: number }

/** How an upload still on a client stands against the archive rule. */
export type Archivability = {
  releaseId: number
  /** Seeders on the tracker, the user included. */
  seeders: number
  /** Clients of bookrr seeding it complete. */
  mine: number
  /** seeders − mine, never below zero. */
  others: number
  timesCompleted: number
  /** Last time the tracker gave these numbers. */
  trackerAt: string
  /** The thresholds are met now. */
  met: boolean
  /** Since when they are met without a break. */
  since: string | null
  /** Whole days since `since`. */
  days: number
  /** Met for at least the days of the rule: it can be taken off the clients. */
  archivable: boolean
  /** When it becomes archivable if the thresholds stay met. */
  readyAt: string | null
  rule: ArchiveRule
  /** The user keeps it on the clients: never archivable. */
  neverArchive: boolean
}

/** What the tracker counts of an upload. */
export type Peers = {
  releaseId: number
  seeders: number
  leechers: number
  timesCompleted: number
  /** Last time the tracker gave these numbers. */
  trackerAt: string
}

export type Torrent = {
  hash: string
  name: string
  size: number
  tags: string[]
  category: string
  tracker: string
  personalRelease: boolean
  manual: boolean
  notes: string
  /** TMDB id of the film typed by the user, 0 to use the one of the upload. */
  tmdbId: number
  firstSeenAt: string
  lastSeenAt: string | null
  updatedAt: string
  /** Last failed lookup of the hash on the UNIT3D tracker. */
  hashLookupAt: string | null
  hashLookupError: string
  /** Page of the torrent on the UNIT3D tracker, once found there. */
  trackerUrl: string
  /** The .torrent file downloaded from the tracker is saved in bookrr. */
  hasTorrentFile: boolean
  locations: Location[]
  archives: Archive[]
  adoptions: Adoption[]
  openAlert: Alert | null
  duplicate: boolean
  status: TorrentStatus
  /** Null when it is not one of the user's uploads still on a client. */
  archivable: Archivability | null
  /** Null when it is not one of the user's uploads still on the tracker. */
  peers: Peers | null
}

export type Disk = {
  id: number
  label: string
  kind: string
  serial: string
  model: string
  capacity: number
  place: string
  notes: string
  createdAt: string
  archiveCount: number
  archivedSize: number
  firmware: string
  health: string
  powerOnHours: number
  smartAt: string | null
  /** The S3 bucket behind a cloud archive, read by bookrr (never written). */
  s3: DiskS3 | null
}

export type DiskS3 = {
  endpoint: string
  region: string
  bucket: string
  /** Folder of the bucket that is scanned, ending with "/"; empty = the whole bucket. */
  prefix: string
  accessKey: string
  hasSecret: boolean
  scanAt: string | null
  scanError: string
  objects: number
  size: number
  /** Files and folders of the bucket that match no torrent. */
  unmatched: number
}

/** Bucket settings sent by the form; no secretKey keeps the stored one. */
export type S3Input = {
  endpoint: string
  region: string
  bucket: string
  prefix: string
  accessKey: string
  secretKey?: string
}

export type DiskInput = Partial<Omit<Disk, "s3">> & { s3: S3Input | null }

/** A file or folder of a bucket that matches no torrent. */
export type BucketEntry = { path: string; name: string; size: number; files: number; modifiedAt: string | null }
export type ScanResult = { added: number; removed: number; alerts: number; disk: Disk }

export type SmartInfo = {
  model: string
  serial: string
  firmware: string
  capacity: number
  kind: string
  health: string
  powerOnHours: number
}

/** Target of a SMART import: a disk id, a new disk, or (by default) the disk with the same serial. */
export type SmartTarget = { id?: number; newLabel?: string; dryRun?: boolean }
export type SmartResult = { created: boolean; disk: Disk; smart: SmartInfo }

export type Adopter = {
  id: number
  name: string
  contact: string
  notes: string
  createdAt: string
  adoptedCount: number
  adoptedSize: number
}

export type Client = {
  id: number
  name: string
  url: string
  username: string
  hasPassword: boolean
  skipTlsVerify: boolean
  enabled: boolean
  lastSyncAt: string | null
  lastError: string
  torrentCount: number
  createdAt: string
}

/** A tracker torrent that may be the one a torrent without hash refers to. */
export type TrackerCandidate = {
  id: string
  name: string
  size: number
  createdAt: string
  detailsLink: string
  /** Share of words in common with the torrent name, 0-100. */
  score: number
  /** Same release written differently: title, formats and group agree. */
  match: boolean
}

/** Status of an upload on the tracker: the status of the linked torrent, or "untracked" when bookrr doesn't know it. */
export type ReleaseStatus = TorrentStatus | "untracked"

/** One of the user's uploads on the UNIT3D tracker. */
export type TrackerRelease = {
  id: number
  name: string
  category: string
  type: string
  typeId: number
  resolution: string
  resolutionId: number
  size: number
  seeders: number
  leechers: number
  timesCompleted: number
  tmdbId: number
  imdbId: number
  tvdbId: number
  personalRelease: boolean
  createdAt: string
  detailsLink: string
  /** Info hash computed from the .torrent; empty until it is downloaded. */
  hash: string
  hashError: string
  hasTorrentFile: boolean
  seenAt: string
  /** No longer among the uploads on the tracker (deleted or replaced). */
  removedAt: string | null
  updatedAt: string
  /** Hash of the linked torrent of bookrr, empty if none. */
  torrentHash: string
  status: ReleaseStatus
  /** Null when the linked torrent is on no client. */
  archivable: Archivability | null
}

export type ReleasesState = {
  running: boolean
  lastRunAt: string | null
  lastResult: string
  lastError: string
  nextRunAt: string | null
  username: string
  pending: number
}

export type Releases = {
  /** A UNIT3D tracker is configured. */
  enabled: boolean
  state: ReleasesState | null
  /** Last time the uploads were read in full. */
  syncedAt: string | null
  releases: TrackerRelease[]
  /** Personal releases of bookrr missing from the uploads on the tracker. */
  notOnTracker: { hash: string; name: string; tracker: string }[]
}

/** The login (#119): whether one is set and whether this browser is in. */
export type AuthInfo = {
  enabled: boolean
  /** "env" (environment variables), "app" (saved) or "" (none); only for who is logged in. */
  source: "" | "env" | "app"
  loggedIn: boolean
  username?: string
  /** Logged in with a session of this browser, that "Log out" closes. */
  session: boolean
}

/** Fired when the server answers 401: the session ended, the login page is shown again. */
export const LOGGED_OUT = "bookrr:logged-out"

export type Info = {
  version: string
  releaseTag: string
  syncInterval: string
  s3ScanInterval: string
  webhookTokenRequired: boolean
  /** A UNIT3D tracker is configured to find missing info hashes. */
  unit3d: boolean
  /** How often the uploads on the tracker are read. */
  releasesInterval: string
}

/** Options changed from the web UI. */
export type Settings = {
  /** Address of bookrr from other devices, used in the disk QR codes; empty = the browser's address. */
  publicUrl: string
  /** An upload is archivable with at least this many other seeders… */
  archiveMinSeeders: number
  /** …and completed downloads… */
  archiveMinCompleted: number
  /** …for this many days in a row (0 = at once). */
  archiveDays: number
}

/** Group of the options of the configuration, as shown in the settings. */
export type ConfigGroup = "general" | "unit3d" | "arr" | "lists"

/** An option of the configuration that can be set from the web UI, unless its environment variable is set. */
export type ConfigOption = {
  /** The environment variable. */
  key: string
  group: ConfigGroup
  label: string
  default: string
  help: string
  /** Never sent back: only set says whether it has a value. */
  secret: boolean
  /** On or off: shown as a switch. */
  bool: boolean
  /** As typed in the UI, or the environment's when locked; always "" for secrets. */
  value: string
  set: boolean
  /** Set in the environment: shown, not changeable. */
  locked: boolean
}

/** A value for each option changed: null keeps it (a secret not retyped), "" goes back to the default. */
export type ConfigValues = Record<string, string | null>

/** Services whose connection can be tried from the settings. */
export type ConfigService = "unit3d" | "radarr" | "sonarr" | "scrob" | "yamtrack"

/** The list of the archived films and seasons in a program (#122, #124). */
export type FilmList = {
  service: string
  /** The name of the program. */
  label: string
  /** The name of the list. */
  list: string
  /** Confirmed: the list follows the archives. Before, nothing is sent. */
  active: boolean
  /** Films and seasons bookrr put in the list. */
  titles: number
  /** Archived seasons waiting for a new confirmation: the list was started with the films alone. */
  newSeasons: number
  state: {
    running: boolean
    /** Changes of the round going on: made, and in all. */
    done: number
    total: number
    lastRunAt: string | null
    lastResult: string
    lastError: string
    /** Titles the program did not take. */
    refused: { tmdbId: number; season: number; name: string; error: string }[]
    /** Titles the program does not know, left out of the list. */
    unknown: ArchivedTitle[]
  }
}

/** A film, with season -1, or a season of a series. */
export type ArchivedTitle = { tmdbId: number; season: number; names: string[] }

/** What a round would do now: reading it changes nothing. */
export type FilmListPreview = {
  list: string
  /** False when confirming creates the list. */
  exists: boolean
  add: ArchivedTitle[]
  /**
   * Titles the user does not track in a program that lists only those it
   * knows: with tracks they are added to it, otherwise skipped.
   */
  untracked: ArchivedTitle[]
  tracks: boolean
  present: ArchivedTitle[]
  remove: ArchivedTitle[]
  /** Archived torrents left out; fixable: typing the TMDB id puts it right. */
  excluded: { hash: string; name: string; category: string; fixable: boolean; reason: string }[]
  /** Films and seasons of the list put there by someone else: never touched. */
  others: number
}

export type SyncState = {
  running: boolean
  lastRunAt: string | null
  lastResult: string
  nextRunAt: string | null
}

/** How the copy on the disk stands against the torrent: same size, smaller, larger, or no size to compare. */
export type ListingCheck = "complete" | "incomplete" | "larger" | "unknown"

/** The film of Radarr a torrent brought in. */
export type ArrMovie = {
  id: number
  title: string
  year: number
  hasFile: boolean
  /** The file Radarr has now is the one imported from the torrent (false when upgraded since). */
  sameFile: boolean
  /** How it was found: the history of the downloads, the name or the size of the file, or chosen by hand. */
  via: "history" | "name" | "size" | "hand"
  slug: string
  /** The film in Radarr's interface; "" when unknown. */
  url: string
  /** The file Radarr has now. */
  fileSize: number
  filePath: string
}

/** The episodes of a series of Sonarr a torrent brought in. */
export type ArrEpisodes = {
  seriesId: number
  title: string
  year: number
  slug: string
  /** The series in Sonarr's interface; "" when unknown. */
  url: string
  seasons: number[]
  episodes: number
  /** Episode files of the torrent Sonarr has now: deleted. */
  files: number[]
  /** Episodes no longer monitored. */
  unmonitor: number[]
  /** Episodes with another file now: left as they are. */
  upgraded: number
  /** Episode files of the whole series. */
  seriesFiles: number
}

/** A torrent found in the listing of a disk. */
export type ListingItem = {
  hash: string
  name: string
  personalRelease: boolean
  size: number
  diskSize: number
  files: number
  check: ListingCheck
  path: string
  /** How it was recognized: named like the torrent, by the sizes of its files (renamed by Radarr or Sonarr), or by its film's file in Radarr. */
  via: "name" | "size" | "radarr"
  /** Recognized by its files: big files of the torrent not on the disk. */
  missing: number
  /** Already recorded as archived on this disk. */
  archived: boolean
  /** An upload on the tracker that bookrr does not have: added to bookrr when confirmed (0 otherwise). */
  releaseId: number
  /** Other torrents of bookrr found at the same place, on no client: merged into this one when confirmed. */
  merge: { hash: string; name: string }[]
  locations: { clientId: number; clientName: string; savePath: string; progress: number }[]
  radarr: ArrMovie | null
  sonarr: ArrEpisodes | null
}

export type ListingPreview = {
  format: string
  root: string
  files: number
  size: number
  /** Every file has a size in the listing. */
  sized: boolean
  items: ListingItem[]
  unmatched: { path: string; name: string; files: number; size: number; sized: boolean }[]
  radarr: boolean
  sonarr: boolean
  radarrError: string
  sonarrError: string
}

export type ListingApplyItem = {
  hash: string
  clients: boolean
  radarr: boolean
  sonarr: boolean
  /** The film of Radarr chosen by hand. */
  radarrId?: number
}

export type ListingResult = {
  hash: string
  name: string
  steps: { what: string; ok: boolean; message: string }[]
}

export type ArchiveInput = { diskId: number | null; path: string; notes: string }
export type AdoptionInput = { adopterId: number; notes: string }

export type TorrentInput = {
  hash?: string
  name: string
  size?: number
  tags?: string[]
  category?: string
  personalRelease?: boolean
  notes?: string
  archive?: ArchiveInput
  adoption?: AdoptionInput
}

export type TorrentPatch = Partial<
  Pick<Torrent, "name" | "size" | "tags" | "category" | "personalRelease" | "notes" | "tmdbId">
>

export type ClientInput = {
  id?: number
  name: string
  url: string
  username: string
  password?: string
  skipTlsVerify: boolean
  enabled: boolean
}

export type ResolveInput = {
  resolution: string
  archive?: ArchiveInput
  adoption?: AdoptionInput
}

export type ImportRow = { row: number; hash: string; name: string; error?: string }
export type ImportResult = { rows: ImportRow[]; imported: number }

/** A log file in the data folder: one a day, more when a day passes the maximum size. */
export type LogFile = {
  name: string
  /** "2026-11-06", local time. */
  day: string
  /** 1 for the first file of the day, 2 for "bookrr-2026-11-06.2.log"… */
  part: number
  size: number
  modifiedAt: string
}

export type LogFiles = {
  /** False when the log files cannot be written: the messages only go to stderr. */
  enabled: boolean
  files: LogFile[]
  today: string
  dir: string
}

export type LogLevel = "DEBUG" | "INFO" | "WARN" | "ERROR"

/** A line of a log file. */
export type LogEntry = {
  /** Position of the line in the day: unique within it. */
  id: number
  time: string
  /** As slog writes it: "INFO", also "WARN+2". */
  level: string
  msg: string
  attrs: Record<string, unknown>
}

export type LogQuery = { day: string; level?: string; q?: string; after?: number }

export type LogResult = {
  /** Oldest first. */
  entries: LogEntry[]
  /** Position past the last line read: `after` of the next read, for the new lines only. */
  next: number
  /** More lines matched than are returned: only the last ones are. */
  truncated: boolean
}

export class ApiError extends Error {
  status: number
  data: unknown
  constructor(status: number, message: string, data?: unknown) {
    super(message)
    this.status = status
    this.data = data
  }
}

// The fields in which the server writes a message for the user: translated with tr() (#95).
const MESSAGE_KEYS = new Set(["error", "errors", "message", "reason", "result", "lastResult", "lastError"])

/** Translates in place the messages of the server in a response. */
function translateMessages(value: unknown): unknown {
  if (lang() === "en" || !value || typeof value !== "object") return value
  if (Array.isArray(value)) {
    value.forEach(translateMessages)
    return value
  }
  const obj = value as Record<string, unknown>
  for (const [k, v] of Object.entries(obj)) {
    if (MESSAGE_KEYS.has(k) && typeof v === "string") obj[k] = tr(v)
    else if (MESSAGE_KEYS.has(k) && Array.isArray(v)) obj[k] = v.map((x) => (typeof x === "string" ? tr(x) : translateMessages(x)))
    else if (v && typeof v === "object") translateMessages(v)
  }
  return value
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const text = typeof body === "string"
  // A form (files) sets its own content type.
  const form = body instanceof FormData
  const res = await fetch(path, {
    method,
    headers: body !== undefined && !form ? { "Content-Type": text ? "text/plain" : "application/json" } : undefined,
    body: body !== undefined ? (text || form ? (body as string | FormData) : JSON.stringify(body)) : undefined,
  })
  if (res.status === 401 && !path.startsWith("/api/auth")) window.dispatchEvent(new Event(LOGGED_OUT))
  if (!res.ok) {
    let msg = `HTTP ${res.status}`
    let data: unknown
    try {
      data = translateMessages(await res.json())
      if (data && typeof data === "object" && "error" in data && data.error) msg = String(data.error)
    } catch {
      /* not JSON */
    }
    throw new ApiError(res.status, msg, data)
  }
  if (res.status === 204) return undefined as T
  return translateMessages(await res.json()) as T
}

const enc = encodeURIComponent

export const api = {
  info: () => request<Info>("GET", "/api/info"),

  auth: () => request<AuthInfo>("GET", "/api/auth"),
  login: (username: string, password: string) => request<AuthInfo>("POST", "/api/auth/login", { username, password }),
  logout: () => request<void>("POST", "/api/auth/logout"),
  /** Sets the login, or changes user and password (currentPassword then needed). */
  setUser: (u: { username: string; password: string; currentPassword?: string }) => request<AuthInfo>("PUT", "/api/auth/user", u),
  removeUser: (currentPassword: string) => request<void>("DELETE", "/api/auth/user", { currentPassword }),

  torrents: () => request<Torrent[]>("GET", "/api/torrents"),
  createTorrent: (t: TorrentInput) => request<Torrent>("POST", "/api/torrents", t),
  /** Resolves with the per-row check also when some rows are rejected (HTTP 422). */
  importTorrents: (items: TorrentInput[], dryRun: boolean) =>
    request<ImportResult>("POST", "/api/torrents/import", { items, dryRun }).catch((err) => {
      if (err instanceof ApiError && err.status === 422) return err.data as ImportResult
      throw err
    }),
  updateTorrent: (hash: string, p: TorrentPatch) => request<Torrent>("PATCH", `/api/torrents/${enc(hash)}`, p),
  deleteTorrent: (hash: string) => request<void>("DELETE", `/api/torrents/${enc(hash)}`),
  /** Marks uploads the user keeps on the clients, never archivable; never false undoes it. */
  neverArchive: (hashes: string[], never: boolean) =>
    request<{ updated: number }>("POST", "/api/torrents/never-archive", { hashes, never }),
  /** Looks up on the UNIT3D tracker the hash of a torrent added without one; returns it under the new hash. */
  lookupHash: (hash: string) => request<Torrent>("POST", `/api/torrents/${enc(hash)}/lookup-hash`),
  trackerCandidates: (hash: string, q = "") =>
    request<TrackerCandidate[]>("GET", `/api/torrents/${enc(hash)}/tracker-candidates?q=${enc(q)}`),
  /** Gives the torrent the hash of the tracker torrent picked by the user; returns it under the new hash. */
  trackerMatch: (hash: string, id: string) => request<Torrent>("POST", `/api/torrents/${enc(hash)}/tracker-match`, { id }),
  torrentFileUrl: (hash: string) => `/api/torrents/${enc(hash)}/torrent-file`,

  logFiles: () => request<LogFiles>("GET", "/api/logs/files"),
  logs: (q: LogQuery) => {
    const p = new URLSearchParams({ day: q.day })
    if (q.level) p.set("level", q.level)
    if (q.q?.trim()) p.set("q", q.q.trim())
    if (q.after) p.set("after", String(q.after))
    return request<LogResult>("GET", `/api/logs?${p}`)
  },
  logFileUrl: (name: string) => `/api/logs/files/${enc(name)}`,
  removeFromClient: (hash: string, clientId: number, deleteFiles: boolean) =>
    request<Torrent>("DELETE", `/api/torrents/${enc(hash)}/locations/${clientId}?deleteFiles=${deleteFiles ? 1 : 0}`),
  addArchive: (hash: string, a: ArchiveInput) => request<Torrent>("POST", `/api/torrents/${enc(hash)}/archives`, a),
  updateArchive: (id: number, a: ArchiveInput) => request<void>("PUT", `/api/archives/${id}`, a),
  deleteArchive: (id: number) => request<void>("DELETE", `/api/archives/${id}`),
  addAdoption: (hash: string, a: AdoptionInput) => request<Torrent>("POST", `/api/torrents/${enc(hash)}/adoptions`, a),
  deleteAdoption: (id: number) => request<void>("DELETE", `/api/adoptions/${id}`),

  releases: () => request<Releases>("GET", "/api/releases"),
  /** Starts reading the uploads on the tracker now, in the background. */
  syncReleases: () => request<ReleasesState>("POST", "/api/releases/sync"),
  /** Adds the given uploads to bookrr as personal releases; with all, every unknown one. */
  addReleases: (ids: number[] | "all") =>
    request<{ added: number }>("POST", "/api/releases/add", ids === "all" ? { all: true } : { ids }),
  /**
   * Takes torrents out of the personal releases, removing the tag on the clients too; with all, every one not among
   * the uploads. errors lists the clients where the tag could not be removed.
   */
  unflagReleases: (hashes: string[] | "all") =>
    request<{ unflagged: number; errors: string[] }>(
      "POST",
      "/api/releases/unflag",
      hashes === "all" ? { all: true } : { hashes }
    ),

  alerts: (open = true) => request<Alert[]>("GET", `/api/alerts?open=${open ? 1 : 0}`),
  resolveAlert: (id: number, r: ResolveInput) => request<void>("POST", `/api/alerts/${id}/resolve`, r),
  /** Records the same destination for several alerts at once: all or none are resolved. */
  resolveAlerts: (ids: number[], r: ResolveInput) => request<void>("POST", "/api/alerts/resolve", { ids, ...r }),

  disks: () => request<Disk[]>("GET", "/api/disks"),
  createDisk: (d: DiskInput) => request<Disk>("POST", "/api/disks", d),
  updateDisk: (id: number, d: DiskInput) => request<Disk>("PUT", `/api/disks/${id}`, d),
  deleteDisk: (id: number) => request<void>("DELETE", `/api/disks/${id}`),
  /** Reads the first page of the bucket; with id, the stored secret key is used if none is given. */
  testS3: (b: S3Input & { id?: number }) =>
    request<{ ok: boolean; error?: string; objects?: number; more?: boolean }>("POST", "/api/disks/test-s3", b),
  scanDisk: (id: number) => request<ScanResult>("POST", `/api/disks/${id}/scan`),
  /** Finds the torrents in the listing of a disk (ls, find, dir, Get-ChildItem): nothing is changed. */
  previewListing: (id: number, listing: string, prefix: string) =>
    request<ListingPreview>("POST", `/api/disks/${id}/listing`, { listing, prefix }),
  /** Archives the torrents chosen on the disk, then removes them from the clients, Radarr and Sonarr. */
  /** Films of Radarr's library whose title (or year) holds every word of q. */
  searchRadarr: (q: string) => request<{ movies: ArrMovie[] }>("GET", `/api/radarr/movies?q=${encodeURIComponent(q)}`),
  applyListing: (id: number, listing: string, prefix: string, items: ListingApplyItem[], deleteFiles: boolean | null) =>
    request<{ results: ListingResult[] }>("POST", `/api/disks/${id}/listing/apply`, { listing, prefix, items, deleteFiles }),
  bucketEntries: (id: number) => request<BucketEntry[]>("GET", `/api/disks/${id}/bucket-entries`),
  importSmart: (report: string, t: SmartTarget = {}) => {
    const q = new URLSearchParams()
    if (t.id) q.set("id", String(t.id))
    if (t.newLabel !== undefined) {
      q.set("new", "1")
      q.set("label", t.newLabel)
    }
    if (t.dryRun) q.set("dryRun", "1")
    return request<SmartResult>("POST", `/api/disks/smart?${q}`, report)
  },

  adopters: () => request<Adopter[]>("GET", "/api/adopters"),
  createAdopter: (a: Partial<Adopter>) => request<Adopter>("POST", "/api/adopters", a),
  updateAdopter: (id: number, a: Partial<Adopter>) => request<Adopter>("PUT", `/api/adopters/${id}`, a),
  deleteAdopter: (id: number) => request<void>("DELETE", `/api/adopters/${id}`),

  clients: () => request<Client[]>("GET", "/api/clients"),
  createClient: (c: ClientInput) => request<Client>("POST", "/api/clients", c),
  updateClient: (id: number, c: ClientInput) => request<Client>("PUT", `/api/clients/${id}`, c),
  deleteClient: (id: number) => request<void>("DELETE", `/api/clients/${id}`),
  testClient: (c: ClientInput) =>
    request<{
      ok: boolean
      error?: string
      version?: string
      torrents?: number
    }>("POST", "/api/clients/test", c),

  config: () => request<{ options: ConfigOption[] }>("GET", "/api/config"),
  /** Saves the options and starts again, without restarting bookrr, the services whose options changed. */
  saveConfig: (values: ConfigValues) => request<{ options: ConfigOption[] }>("PUT", "/api/config", { values }),
  testConfig: (service: ConfigService, values: ConfigValues) =>
    request<{ ok: boolean; message?: string; error?: string }>("POST", "/api/config/test", { service, values }),

  filmLists: () => request<{ lists: FilmList[] }>("GET", "/api/film-lists"),
  previewFilmList: (service: string) => request<FilmListPreview>("GET", `/api/film-lists/${service}/preview`),
  /** Confirms the list, the first time, and brings it up to date now. */
  /** Starts a list, or updates it; seasons adds them to one started with the films alone. */
  syncFilmList: (service: string, seasons: boolean) =>
    request<{ lists: FilmList[] }>("POST", `/api/film-lists/${service}/sync`, { seasons }),
  stopFilmList: (service: string) => request<{ lists: FilmList[] }>("DELETE", `/api/film-lists/${service}`),

  settings: () => request<Settings>("GET", "/api/settings"),
  /** Options left out keep their value. */
  saveSettings: (st: Partial<Settings>) => request<Settings>("PUT", "/api/settings", st),

  syncState: () => request<SyncState>("GET", "/api/sync"),
  syncNow: () => request<{ result: string }>("POST", "/api/sync"),
}
