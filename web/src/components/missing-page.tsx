import { createContext, useContext, useMemo, useState } from "react"
import {
  ArrowDown,
  Ban,
  Check,
  CheckCheck,
  ChevronLeft,
  ChevronRight,
  CircleHelp,
  Clapperboard,
  CloudOff,
  Eye,
  EyeOff,
  ExternalLink,
  FileUp,
  Gauge,
  Grid3x3,
  Layers,
  Library,
  List,
  ListPlus,
  ListTodo,
  Plus,
  RefreshCw,
  Search,
  Shuffle,
  ThumbsUp,
  Trash2,
  TriangleAlert,
  Tv,
  Undo2,
  Users,
  X,
} from "lucide-react"
import { toast } from "sonner"

import { MdbListLogo, SiteIcon, TmdbLogo } from "@/components/brand-icons"
import { ActionSeparator, IconAction } from "@/components/icon-action"
import { NavbarStats, StatCard } from "@/components/navbar-stats"
import { PlanStatusBadge } from "@/components/plan-page"
import { AddWithTorrentsDialog } from "@/components/plan-torrents"
import { PlanMovedAlert, usePlanMoved } from "@/components/plan-moved"
import { Alert as AlertBox, AlertDescription, AlertTitle } from "@/components/ui/alert"
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Skeleton } from "@/components/ui/skeleton"
import { Switch } from "@/components/ui/switch"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip"
import {
  api,
  type GapGroup,
  type GapKind,
  type GapListSource,
  type GapMarkInput,
  type GapMarkState,
  type GapPartState,
  type GapPrefs,
  type GapRef,
  type GapRow,
  type GapState,
  type GapThreshold,
  type GapUnit,
  type GapVersion,
  type MissingCheckState,
  type PlanEntry,
  type Quality,
} from "@/lib/api"
import { formatDate, formatRelative, resolutionShort } from "@/lib/format"
import { useAction, useMissingLists, useMissingSagas, useMissingSeries, usePlan } from "@/lib/queries"
import { cn } from "@/lib/utils"
import { t, tk, tn } from "@/lib/i18n"

const PAGE_SIZE = 30

export type MissingView = "series" | "sagas" | "lists"

/**
 * How a series, a saga or a collection is shown: one cell per season or film with its best version against the
 * minimum quality ("parts"), or one row per quality the user uploaded it in ("grid").
 */
type Layout = "parts" | "grid"

/** What changes between the series, the sagas and the collections. */
type KindText = {
  icon: React.ElementType
  /** Plural noun of the stat card and the pager: "Serie", "Saghe", "Collezioni". */
  noun: string
  /** Singular noun in the menus: "serie", "saga", "collezione". */
  one: string
  /** Name of the view by part: "Per stagione", "Per film". */
  byPart: string
  search: string
  /** The group on TMDB, for series and sagas. */
  tmdbUrl: (id: number) => string
  units: (n: number) => string
  mine: (n: number) => string
  /** Short label of a cell; prefix is the start of the name shared by every part. */
  cellLabel: (u: GapUnit, prefix: number) => string
  intro: string
  empty: string
  checking: string
  noMatch: string
  unverifiableTitle: string
  unverifiableHint: string
}

/** "La compagnia dell'anello (2001)": the name of a film without the start shared by the group. */
function filmLabel(u: GapUnit, prefix: number) {
  const name = u.name.slice(prefix)
  return u.airDate ? `${name} (${u.airDate.slice(0, 4)})` : name
}

const kinds: Record<GapKind, KindText> = {
  series: {
    icon: Tv,
    noun: t("Series"),
    one: t("series"),
    byPart: t("By season"),
    search: t("Search a series…"),
    tmdbUrl: (id) => `https://www.themoviedb.org/tv/${id}`,
    units: (n) => (n === 1 ? t("season out") : t("seasons out")),
    mine: () => t("uploaded by you"),
    cellLabel: (u) => `S${String(u.number).padStart(2, "0")}`,
    intro:
      t("For every series you uploaded at least one season pack of: the missing seasons and whether others uploaded them to the tracker. By season: the best version of each season, missing only when below the minimum quality. By quality: a row for each quality (type, resolution, HDR and audio languages) you uploaded it in. Single episodes don't count."),
    empty: t("No series among your uploads: season packs are needed (S01, S01-S05, Complete)."),
    checking: t("Checking your series…"),
    noMatch: t("No series match the filters."),
    unverifiableTitle: t("Series that can't be checked"),
    unverifiableHint:
      t("Series whose seasons are unknown: the TMDB id is missing on the tracker (and the TVDB one leads to no series on TMDB), or TMDB doesn't know it."),
  },
  saga: {
    icon: Clapperboard,
    noun: t("Sagas"),
    one: t("saga"),
    byPart: t("By film"),
    search: t("Search a saga or a film…"),
    tmdbUrl: (id) => `https://www.themoviedb.org/collection/${id}`,
    units: (n) => (n === 1 ? t("film out") : t("films out")),
    mine: () => t("uploaded by you"),
    cellLabel: filmLabel,
    intro:
      t("For every film you uploaded that belongs to a saga on TMDB: the other films of the saga that are missing and whether others uploaded them to the tracker. By film: the best version of each film, missing only when below the minimum quality. By quality: a row for each quality (type, resolution, HDR and audio languages) you uploaded the saga in. Films not out yet don't count."),
    empty: t("None of your films belongs to a saga on TMDB."),
    checking: t("Checking your films…"),
    noMatch: t("No sagas match the filters."),
    unverifiableTitle: t("Films that can't be checked"),
    unverifiableHint:
      t("Films not known to belong to a saga or not: the TMDB id is missing on the tracker (and the IMDb one leads to no film on TMDB), or TMDB doesn't know it."),
  },
  list: {
    icon: Library,
    noun: t("Collections"),
    one: t("collection"),
    byPart: t("By film"),
    search: t("Search a collection or a film…"),
    tmdbUrl: (id) => `https://www.themoviedb.org/movie/${id}`,
    units: (n) => (n === 1 ? t("film out") : t("films out")),
    mine: () => t("uploaded by you"),
    cellLabel: filmLabel,
    intro:
      t("For every collection you follow (a list of films on MDBList: a cinematic universe, a studio's animated films, a list of classics): the missing films and whether others uploaded them to the tracker, even if you uploaded none. By film: the best version of each film, missing only when below the minimum quality. By quality: a row for each quality you uploaded films of the collection in. Films not out yet don't count. Collections are independent of sagas: the choices made here only apply here."),
    empty: t("No collections: add one above with the link of an MDBList list."),
    checking: t("Checking your collections…"),
    noMatch: t("No collections match the filters."),
    unverifiableTitle: t("Lists not found"),
    unverifiableHint:
      t("Collections whose list is gone from MDBList (deleted or made private): fix the link or stop following them."),
  },
}

const phases: Record<MissingCheckState["phase"], string> = {
  "": "",
  series: "series",
  movies: "films",
  sagas: "sagas",
  lists: "collections",
}

type Look = { label: string; hint: string; icon: React.ElementType; className: string }

const looks = {
  mine: "border-transparent bg-primary text-primary-foreground",
  available: "border-emerald-500/40 bg-emerald-500/15 text-emerald-700 dark:text-emerald-300",
  other: "border-dashed border-amber-500/60 bg-amber-500/10 text-amber-800 dark:text-amber-200",
  absent: "border-destructive/40 text-destructive bg-transparent",
  banned: "border-dashed border-pink-500/50 bg-pink-500/10 text-pink-700 dark:text-pink-300",
}

/** States of a cell of the view by quality. */
const states: Record<GapState, Look> = {
  mine: { label: t("Mine"), hint: t("Uploaded by you in this quality"), icon: Check, className: looks.mine },
  available: {
    label: t("There, by others"),
    hint: t("Uploaded by others in the same quality"),
    icon: Users,
    className: looks.available,
  },
  banned: {
    label: t("Banned groups only"),
    hint: t("Uploaded by others in the same quality, but only by groups you banned: missing, with less priority"),
    icon: Ban,
    className: looks.banned,
  },
  other_quality: {
    label: t("Other quality only"),
    hint: t("It's on the tracker, but only in other qualities"),
    icon: Shuffle,
    className: looks.other,
  },
  absent: { label: t("Absent"), hint: t("Not on the tracker in any quality"), icon: X, className: looks.absent },
}

/** States of a cell of the view by part. */
const partStates: Record<GapPartState, Look> = {
  mine: { label: t("Yours"), hint: t("Uploaded by you, at least in the minimum quality"), icon: Check, className: looks.mine },
  available: {
    label: t("There, by others"),
    hint: t("Uploaded by others, at least in the minimum quality"),
    icon: Users,
    className: looks.available,
  },
  banned: {
    label: t("Banned groups only"),
    hint: t("Uploaded by others at least in the minimum quality, but only by groups you banned: missing, with less priority"),
    icon: Ban,
    className: looks.banned,
  },
  below: {
    label: t("Below the threshold"),
    hint: t("It's on the tracker, but only below the minimum quality"),
    icon: ArrowDown,
    className: looks.other,
  },
  absent: { label: t("Absent"), hint: t("Not on the tracker in any quality"), icon: X, className: looks.absent },
}

/** The user's choices, shown over the state. */
const marks: Record<Exclude<GapMarkState, "">, Look> = {
  accepted: {
    label: t("Good enough"),
    hint: t("You accepted a release by others: it doesn't count as missing"),
    icon: ThumbsUp,
    className: "border-sky-500/50 bg-sky-500/10 text-sky-800 dark:text-sky-200",
  },
  ignored: {
    label: t("Ignored"),
    hint: t("You ignored it: it doesn't count as missing"),
    icon: EyeOff,
    className: "border-dashed border-muted-foreground/40 bg-transparent text-muted-foreground",
  },
  complete: {
    label: t("Marked complete"),
    hint: t("You marked the collection complete: it doesn't count as missing"),
    icon: CheckCheck,
    className: "border-muted-foreground/30 bg-muted text-muted-foreground",
  },
}

const ANY = "any"

const noPrefs: GapPrefs = { type: "", resolution: "", lang: "", othersCount: false }

const noGroups: string[] = []

/** "Remux · 1080p · ITA", or "any". */
function thresholdLabel(item: GapThreshold) {
  return [item.type, item.resolution, item.lang].filter(Boolean).join(" · ") || t("any")
}

/**
 * The minimum quality of a series, saga or collection as a badge ("4K", "FHD"): filled when it has its own, outlined
 * when it follows the general one; the gauge when there is no minimum resolution. Opens the dialog to change it.
 */
function QualityAction({ s, one, onClick }: { s: GapGroup; one: string; onClick: () => void }) {
  const short = resolutionShort(s.threshold.resolution)
  const label = s.customThreshold
    ? t("Minimum quality of this {one}: {quality}", { one, quality: thresholdLabel(s.threshold) })
    : t("Minimum quality of this {one}: {quality} (the general one)", { one, quality: thresholdLabel(s.threshold) })
  return (
    <IconAction label={label} onClick={onClick} className={short ? "w-10" : undefined}>
      {short ? (
        <span
          className={cn(
            "inline-flex h-5 min-w-7 items-center justify-center rounded-[5px] border-[1.5px] px-1 text-[10px] leading-none font-extrabold tracking-wide",
            s.customThreshold ? "border-primary bg-primary text-primary-foreground" : "border-current",
          )}
        >
          {short}
        </span>
      ) : (
        <Gauge className={cn(s.customThreshold && "text-primary")} />
      )}
    </IconAction>
  )
}

/** "2160p Remux DV HDR": the quality without the languages, for the cells. */
function shortQuality(q: Quality) {
  return [q.resolution, q.type, ...q.hdr].filter(Boolean).join(" ")
}

/**
 * Length of the start the names of the films of a saga (or a collection) share up to a separator
 * ("Il Signore degli Anelli - "), to leave out of the cells; 0 if none.
 */
function sharedPrefix(names: string[]): number {
  if (names.length < 2) return 0
  let common = names[0]
  for (const n of names) while (!n.startsWith(common)) common = common.slice(0, -1)
  const end = common.match(/^.*(?: [-–] |: )/)?.[0].length ?? 0
  return names.every((n) => n.length > end) ? end : 0
}

/** "2160p WEB-DL" of a quality label "2160p WEB-DL DV HDR ITA ENG". */
function inGroup(label: string, group: string) {
  return group === "all" || label === group || label.startsWith(group + " ")
}

type Totals = { missing: number; available: number; otherQuality: number; absent: number; banned: number }

function totals(rows: GapRow[]): Totals {
  const item = { missing: 0, available: 0, otherQuality: 0, absent: 0, banned: 0 }
  for (const r of rows) {
    item.missing += r.missing
    item.available += r.available
    item.otherQuality += r.otherQuality
    item.absent += r.absent
    item.banned += r.banned
  }
  return item
}

/** Whether a group is shown by part: the layout asks for it and the group comes from a recent check. */
function byPart(s: GapGroup, layout: Layout) {
  return layout === "parts" && s.parts !== null
}

/** What is missing in a group, in the layout. */
function missingIn(s: GapGroup, layout: Layout) {
  return byPart(s, layout) ? s.partTotals.missing : totals(s.rows.filter((r) => !r.hidden)).missing
}

/** What is missing in a group, in the layout, leaving out what is there only by banned groups (less priority). */
function urgentIn(s: GapGroup, layout: Layout) {
  const item = byPart(s, layout) ? s.partTotals : totals(s.rows.filter((r) => !r.hidden))
  return item.missing - item.banned
}

/** The release group of a torrent, for the hints. */
function groupOf(r: GapRef) {
  return r.group || t("unknown group")
}

const layoutKey = (kind: GapKind) => `bookrr.missing.layout.${kind}`

/** The layout of each tab, remembered by the browser; by part unless chosen otherwise. */
function useLayouts() {
  const read = (kind: GapKind): Layout => {
    try {
      return localStorage.getItem(layoutKey(kind)) === "grid" ? "grid" : "parts"
    } catch {
      return "parts"
    }
  }
  const [layouts, setLayouts] = useState<Record<GapKind, Layout>>(() => ({
    series: read("series"),
    saga: read("saga"),
    list: read("list"),
  }))
  const set = (kind: GapKind, l: Layout) => {
    setLayouts((v) => ({ ...v, [kind]: l }))
    try {
      localStorage.setItem(layoutKey(kind), l)
    } catch {
      /* not remembered */
    }
  }
  return [layouts, set] as const
}

function Legend({ layout }: { layout: Layout }) {
  const all = [...Object.values(layout === "parts" ? partStates : states), ...Object.values(marks)]
  return (
    <div className="text-muted-foreground flex flex-wrap items-center gap-x-4 gap-y-1 text-xs">
      {all.map((st) => (
        <span key={st.label} className="flex items-center gap-1.5" title={st.hint}>
          <span className={cn("flex size-4 items-center justify-center rounded border", st.className)}>
            <st.icon className="size-3" />
          </span>
          {st.label}
        </span>
      ))}
    </div>
  )
}

/** A cell of either layout: a season or a film, how it stands, and the quality shown when there is one. */
/** The films of the release plan, by TMDB id. */
const Planned = createContext<Map<number, PlanEntry>>(new Map())

/** Where the films of a saga or list come from, in the plan. */
const planSource = (s: GapGroup) => ({ source: `${s.kind}:${s.key}`, sourceTitle: s.title })

/**
 * The TMDB ids of the films of a saga or list still missing and not chosen otherwise (ignored, a torrent of others
 * accepted); those others uploaded in the minimum quality are not missing for the tracker.
 */
function missingFilms(s: GapGroup): number[] {
  if (s.kind === "series") return []
  const ids = new Set<number>()
  if (s.parts) {
    for (const p of s.parts) {
      const u = s.units.find((x) => x.number === p.unit)
      if (u?.tmdbId && p.state !== "mine" && p.state !== "available" && !p.mark) ids.add(u.tmdbId)
    }
    return [...ids]
  }
  for (const u of s.units) {
    if (!u.tmdbId) continue
    const cells = s.rows.filter((r) => !r.hidden).map((r) => r.cells.find((c) => c.unit === u.number))
    const missing = (c?: GapRow["cells"][number]) => !!c && c.state !== "mine" && c.state !== "available" && !c.mark
    if (cells.length > 0 && cells.every(missing)) ids.add(u.tmdbId)
  }
  return [...ids]
}

function CellButton({
  kind,
  look,
  label,
  quality,
  unit,
  hint,
  own,
  onOpen,
}: {
  kind: GapKind
  look: Look
  label: string
  quality?: string
  unit: GapUnit
  hint?: React.ReactNode
  /** The part has a minimum quality of its own. */
  own?: boolean
  onOpen: () => void
}) {
  const plan = useContext(Planned)
  const planned = unit.tmdbId ? plan.get(unit.tmdbId) : undefined
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <button
          type="button"
          onClick={onOpen}
          className={cn(
            "flex h-8 min-w-12 items-center justify-center gap-1 rounded-md border px-1.5 text-xs font-medium tabular-nums transition-opacity hover:opacity-80",
            kind !== "series" && "max-w-80 min-w-0 px-2",
            look.className
          )}
          aria-label={`${unit.name}: ${look.label}`}
        >
          <look.icon className="size-3 shrink-0" />
          <span className="truncate">{label}</span>
          {quality && <span className="shrink-0 font-normal opacity-75">· {quality}</span>}
          {own && <Gauge className="size-3 shrink-0 opacity-75" aria-label={t("Minimum quality of its own")} />}
          {planned && <ListTodo className="size-3 shrink-0 opacity-75" aria-label={t("In the release plan")} />}
        </button>
      </TooltipTrigger>
      <TooltipContent className="max-w-xs">
        <div className="font-medium">
          {unit.name}
          {unit.airDate && <span className="font-normal opacity-80"> · {formatDate(unit.airDate)}</span>}
        </div>
        <div>{look.hint}</div>
        {hint && <div className="opacity-80">{hint}</div>}
        {planned && <div className="opacity-80">{t("In the release plan")}</div>}
        <div className="opacity-80">{t("Click for the tracker links and choices")}</div>
      </TooltipContent>
    </Tooltip>
  )
}

/** A cell opened: a part of a group, in a quality row or in the view by part (row null). */
type Opened = { group: string; unit: number; row: string | null }

/** Changes to the choices of the user on a kind of check. */
type MarkFn = (input: GapMarkInput, remove?: boolean) => void

function TorrentLinks({
  refs,
  accepted,
  onAccept,
  onUnaccept,
  onBan,
}: {
  refs: (GapRef | GapVersion)[]
  accepted: number
  onAccept?: (id: number) => void
  onUnaccept?: () => void
  /** Bans the release group of a torrent of others, or lets it back. */
  onBan?: (group: string, ban: boolean) => void
}) {
  if (refs.length === 0) return <p className="text-muted-foreground text-sm">{t("No torrents on the tracker.")}</p>
  return (
    <ul className="max-h-80 divide-y overflow-y-auto rounded-lg border">
      {refs.map((r) => (
        <li key={r.id} className="flex items-center gap-2 py-1.5 pr-1.5 pl-3">
          <div className="min-w-0 flex-1">
            <div className="truncate text-sm" title={r.name}>
              {r.name}
            </div>
            <div className="text-muted-foreground flex flex-wrap items-center gap-1.5 text-xs">
              {r.quality}
              {r.group && (
                <Badge variant="outline" className="px-1.5 py-0" title={t("Release group")}>
                  {r.group}
                </Badge>
              )}
              {r.mine && (
                <Badge variant="brand" className="px-1.5 py-0">
                  {t("yours")}
                </Badge>
              )}
              {r.banned && (
                <Badge variant="pink" className="px-1.5 py-0">
                  <Ban /> {t("banned group")}
                </Badge>
              )}
              {"meets" in r && !r.meets && (
                <Badge variant="warning" className="px-1.5 py-0">
                  {t("below threshold")}
                </Badge>
              )}
              {r.id === accepted && (
                <Badge variant="info" className="px-1.5 py-0">
                  <ThumbsUp /> {t("accepted")}
                </Badge>
              )}
            </div>
          </div>
          {!r.mine && r.group && onBan && (
            <Tooltip>
              <TooltipTrigger asChild>
                <Button
                  variant="ghost"
                  size="icon-sm"
                  className={cn(r.banned && "text-pink-600 dark:text-pink-400")}
                  aria-label={r.banned ? `Unban ${r.group}` : `Ban ${r.group}`}
                  onClick={() => onBan(r.group, !r.banned)}
                >
                  <Ban />
                </Button>
              </TooltipTrigger>
              <TooltipContent>
                {r.banned
                  ? t("Unban {group}: its releases count like the others again", { group: r.group })
                  : t("Ban {group}: its releases flag the part as missing, with less priority", { group: r.group })}
              </TooltipContent>
            </Tooltip>
          )}
          {!r.mine &&
            onAccept &&
            (r.id === accepted ? (
              <Button variant="ghost" size="sm" onClick={onUnaccept}>
                <Undo2 /> {t("Undo")}
              </Button>
            ) : (
              <Button variant="outline" size="sm" onClick={() => onAccept(r.id)}>
                <ThumbsUp /> {t("This one is fine")}
              </Button>
            ))}
          {r.url && (
            <Button variant="ghost" size="icon-sm" asChild>
              <a href={r.url} target="_blank" rel="noreferrer" aria-label={t("Open on the tracker")}>
                <ExternalLink />
              </a>
            </Button>
          )}
        </li>
      ))}
    </ul>
  )
}

/** The minimum quality: type, resolution and audio language. */
function ThresholdDialog({
  open,
  onOpenChange,
  title,
  description,
  initial,
  types,
  resolutions,
  onSave,
  onReset,
  resetLabel = t("Use the general one"),
}: {
  open: boolean
  onOpenChange: (o: boolean) => void
  title: string
  description: string
  initial: GapThreshold
  types: string[]
  resolutions: string[]
  onSave: (item: GapThreshold) => void
  onReset?: () => void
  resetLabel?: string
}) {
  const [item, setT] = useState(initial)
  const [prev, setPrev] = useState({ open, initial })
  if (prev.open !== open || prev.initial !== initial) {
    setPrev({ open, initial })
    if (open) setT(initial)
  }
  const pick = (field: keyof GapThreshold) => (v: string) => setT({ ...item, [field]: v === ANY ? "" : v })
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          <DialogDescription>{description}</DialogDescription>
        </DialogHeader>
        <div className="grid gap-3">
          <div className="grid gap-1.5">
            <Label>{t("Minimum type")}</Label>
            <Select value={item.type || ANY} onValueChange={pick("type")}>
              <SelectTrigger className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value={ANY}>{t("Any")}</SelectItem>
                {types.map((v) => (
                  <SelectItem key={v} value={v}>
                    
                    {t("{v} or better", { v })}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
          <div className="grid gap-1.5">
            <Label>{t("Minimum resolution")}</Label>
            <Select value={item.resolution || ANY} onValueChange={pick("resolution")}>
              <SelectTrigger className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value={ANY}>{t("Any")}</SelectItem>
                {[...resolutions].reverse().map((v) => (
                  <SelectItem key={v} value={v}>
                    
                    {t("{v} or higher", { v })}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
          <div className="grid gap-1.5">
            <Label htmlFor="threshold-lang">{t("Required audio language")}</Label>
            <Input
              id="threshold-lang"
              value={item.lang}
              maxLength={8}
              placeholder={t("Any (e.g. ITA)")}
              onChange={(e) => setT({ ...item, lang: e.target.value.toUpperCase() })}
            />
            <p className="text-muted-foreground text-xs">
              {t("Releases whose languages are unknown (or just MULTI) count as if they had it.")}
            </p>
          </div>
        </div>
        <DialogFooter>
          {onReset && (
            <Button variant="ghost" className="mr-auto" onClick={onReset}>
              {resetLabel}
            </Button>
          )}
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            {t("Cancel")}
          </Button>
          <Button onClick={() => onSave(item)}>{t("Save")}</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

function GroupCard({
  s,
  layout,
  group,
  onOpen,
  onMark,
  onThreshold,
}: {
  s: GapGroup
  layout: Layout
  /** The quality filter of the grid. */
  group: string
  onOpen: (o: Opened) => void
  onMark: MarkFn
  onThreshold: (s: GapGroup) => void
}) {
  const k = kinds[s.kind]
  const parts = byPart(s, layout)
  const prefix = s.kind !== "series" ? sharedPrefix(s.units.map((u) => u.name)) : 0
  const inFilter = s.rows.filter((r) => inGroup(r.quality.label, group))
  const rows = inFilter.filter((r) => !r.hidden)
  const hiddenRows = inFilter.filter((r) => r.hidden)
  const item = parts
    ? { missing: s.partTotals.missing, available: s.partTotals.available, banned: s.partTotals.banned }
    : (({ missing, available, banned }) => ({ missing, available, banned }))(totals(rows))
  const urgent = item.missing - item.banned
  const unitOf = (n: number) => s.units.find((u) => u.number === n)
  const planned = useContext(Planned)
  const toPlan = missingFilms(s).filter((id) => !planned.has(id))
  const addToPlan = useAction((ids: number[]) =>
    api.addPlanBulk(ids, planSource(s)).then((r) => {
      toast.success(
        tn(r.added.length, "{n} film added to the plan", "{n} films added to the plan"),
        r.errors.length ? { description: r.errors.join(" · ") } : undefined
      )
      return r
    })
  )
  return (
    <Card className="gap-3 py-4">
      <CardHeader className="px-4">
        <CardTitle className="flex flex-wrap items-center gap-2">
          <k.icon className="text-muted-foreground size-4" />
          <span>{s.title}</span>
          {s.year && <span className="text-muted-foreground font-normal">({s.year})</span>}
          {!parts && s.rows.length === 0 ? (
            <Badge variant="secondary">{t("None uploaded by you")}</Badge>
          ) : urgent > 0 ? (
            <Badge variant="warning">
              
              {t("{urgent} missing", { urgent })}
            </Badge>
          ) : item.banned > 0 ? null : s.completed ? (
            <Badge variant="secondary">
              <CheckCheck /> {t("Marked complete")}
            </Badge>
          ) : (
            <Badge variant="success">
              <Check /> {t("Complete")}
            </Badge>
          )}
          {item.banned > 0 && (
            <Badge variant="pink" title={t("Missing parts that are on the tracker only by groups you banned: less priority")}>
              <Ban /> {item.banned} {t("missing, banned only")}
            </Badge>
          )}
          {item.available > 0 && <Badge variant="success">{t("{available} by others", { available: item.available })}</Badge>}
          <span className="ml-auto flex items-center gap-0.5">
            {s.searchUrl && (
              <IconAction label={t("The {one} on the tracker", { one: k.one })} href={s.searchUrl}>
                <SiteIcon url={s.searchUrl} />
              </IconAction>
            )}
            {s.sourceUrl && (
              <IconAction label={t("The collection on MDBList")} href={s.sourceUrl}>
                <MdbListLogo />
              </IconAction>
            )}
            {s.tmdbId > 0 && (
              <IconAction label={t("The {one} on TMDB", { one: k.one })} href={k.tmdbUrl(s.tmdbId)}>
                <TmdbLogo />
              </IconAction>
            )}
            {s.kind !== "series" && toPlan.length > 0 && (
              <>
                <ActionSeparator />
                <Button
                  variant="outline"
                  size="sm"
                  className="mx-1"
                  disabled={addToPlan.isPending}
                  onClick={() => addToPlan.mutate(toPlan)}
                >
                  <ListPlus /> {t("Add to plan (")}{toPlan.length})
                </Button>
              </>
            )}
            <ActionSeparator />
            <IconAction
              label={s.completed ? t("Marked complete: unmark") : t("Mark as complete")}
              active={s.completed}
              onClick={() => onMark({ group: s.key, action: "complete" }, s.completed || undefined)}
            >
              <CheckCheck />
            </IconAction>
            <QualityAction s={s} one={k.one} onClick={() => onThreshold(s)} />
            <IconAction label={t("Hide this {one}", { one: k.one })} onClick={() => onMark({ group: s.key, action: "hide" })}>
              <EyeOff />
            </IconAction>
          </span>
        </CardTitle>
        <CardDescription>
          {s.units.length} {k.units(s.units.length)} · {s.mine.length} {k.mine(s.mine.length)}
          {s.customThreshold && <>  {t("· minimum quality of this {one}: {thresholdLabel}", { one: k.one, thresholdLabel: thresholdLabel(s.threshold) })}</>}
          {layout === "parts" && s.stale && <>  {t("· {toLowerCase} view after the next check", { toLowerCase: k.byPart.toLowerCase() })}</>}
        </CardDescription>
      </CardHeader>
      <CardContent className="grid gap-3 px-4">
        {parts ? (
          <div className="flex flex-wrap gap-1.5">
            {s.parts!.map((p) => {
              const unit = unitOf(p.unit)
              if (!unit) return null
              const look = p.mark ? marks[p.mark] : partStates[p.state]
              // An accepted torrent of others stands for the part.
              const shown = (p.mark === "accepted" && unit.versions.find((v) => v.id === p.accepted)) || p.best
              return (
                <CellButton
                  key={p.unit}
                  kind={s.kind}
                  look={look}
                  unit={unit}
                  label={k.cellLabel(unit, prefix)}
                  quality={shown ? shortQuality(shown.q) : undefined}
                  hint={
                    (shown || p.threshold) && (
                      <>
                        {shown &&
                          `${shown.mine ? t("Yours") : shown.banned ? t("By {group}, banned", { group: shown.group ?? "" }) : t("By others")}: ${shown.quality}${shown.group && !shown.banned ? ` · ${shown.group}` : ""}`}
                        {p.threshold && <div>{t("Minimum quality of its own: {thresholdLabel}", { thresholdLabel: thresholdLabel(p.threshold) })}</div>}
                      </>
                    )
                  }
                  own={!!p.threshold}
                  onOpen={() => onOpen({ group: s.key, unit: p.unit, row: null })}
                />
              )
            })}
          </div>
        ) : (
          rows.map((row) => (
            <div
              key={row.quality.key}
              className="group/row grid gap-1.5 md:grid-cols-[minmax(180px,240px)_1fr] md:items-start md:gap-3"
            >
              <div className="flex flex-wrap items-center gap-1 pt-1.5 text-sm">
                <span className="font-medium">{row.quality.label || t("Unknown quality")}</span>
                {row.missing > 0 && (
                  <span className="text-muted-foreground text-xs whitespace-nowrap">
                    
                    {t("· {missing} missing", { missing: row.missing })}
                  </span>
                )}
                <Tooltip>
                  <TooltipTrigger asChild>
                    <Button
                      variant="ghost"
                      size="icon-sm"
                      className="text-muted-foreground size-6 opacity-60 group-hover/row:opacity-100"
                      aria-label={t("Hide this quality")}
                      onClick={() => onMark({ group: s.key, action: "hide", quality: row.quality.key })}
                    >
                      <EyeOff className="size-3.5" />
                    </Button>
                  </TooltipTrigger>
                  <TooltipContent>{t("Hide this quality: it no longer counts")}</TooltipContent>
                </Tooltip>
              </div>
              <div className="flex flex-wrap gap-1.5">
                {row.cells.map((cell) => {
                  const unit = unitOf(cell.unit)
                  if (!unit) return null
                  const look = cell.mark ? marks[cell.mark] : states[cell.state]
                  return (
                    <CellButton
                      key={cell.unit}
                      kind={s.kind}
                      look={look}
                      unit={unit}
                      label={k.cellLabel(unit, prefix)}
                      hint={
                        cell.state === "other_quality"
                          ? cell.qualities.join(", ")
                          : cell.state === "banned"
                            ? [...new Set(cell.torrents.map(groupOf))].join(", ")
                            : undefined
                      }
                      onOpen={() => onOpen({ group: s.key, unit: cell.unit, row: row.quality.key })}
                    />
                  )
                })}
              </div>
            </div>
          ))
        )}
        {!parts && s.rows.length === 0 && (
          <p className="text-muted-foreground text-sm">
            
            {t("You haven't uploaded any film of this {one} yet: the rows by quality show up from the first one. The {view} view already shows what is on the tracker.", { one: k.one, view: k.byPart.toLowerCase() })}
          </p>
        )}
        {!parts && hiddenRows.length > 0 && (
          <div className="text-muted-foreground flex flex-wrap items-center gap-1.5 text-xs">
            <EyeOff className="size-3.5" />
            {hiddenRows.length === 1 ? t("Hidden quality:") : t("Hidden qualities:")}
            {hiddenRows.map((r) => (
              <Button
                key={r.quality.key}
                variant="outline"
                size="sm"
                className="h-6 px-2 text-xs"
                title={t("Show again")}
                onClick={() => onMark({ group: s.key, action: "hide", quality: r.quality.key }, true)}
              >
                <Eye /> {r.quality.label || t("Unknown quality")}
              </Button>
            ))}
          </div>
        )}
      </CardContent>
    </Card>
  )
}

/** A film of a saga or list in the release plan, or the buttons that add it (also with its .torrent files). */
function PlanPart({ s, tmdbId, title }: { s: GapGroup; tmdbId: number; title: string }) {
  const entry = useContext(Planned).get(tmdbId)
  const add = useAction(() => api.addPlan(String(tmdbId), "", planSource(s)), t("Film added to the plan"))
  const [withTorrents, setWithTorrents] = useState(false)
  if (entry)
    return (
      <div className="flex items-center gap-2 text-sm">
        <PlanStatusBadge status={entry.status} />
        <a href="#plan" className="text-muted-foreground text-xs hover:underline">
          {t("Open the plan")}
        </a>
      </div>
    )
  return (
    <div className="flex flex-wrap gap-2">
      <Button variant="outline" size="sm" disabled={add.isPending} onClick={() => add.mutate(undefined)}>
        <ListPlus /> {t("Add to the release plan")}
      </Button>
      <Button variant="outline" size="sm" disabled={add.isPending} onClick={() => setWithTorrents(true)}>
        <FileUp /> {t("Add with .torrent…")}
      </Button>
      <AddWithTorrentsDialog
        open={withTorrents}
        tmdbId={tmdbId}
        title={title}
        source={planSource(s)}
        onClose={() => setWithTorrents(false)}
      />
    </div>
  )
}

/** The dialog of a cell: its torrents, accepting one of others, ignoring it. */
function CellDialog({
  opened,
  all,
  onClose,
  onMark,
  onBan,
  onThreshold,
}: {
  opened: Opened | null
  all: GapGroup[]
  onClose: () => void
  onMark: MarkFn
  onBan: (group: string, ban: boolean) => void
  /** Edit the minimum quality of the part of its own (own: the current one, if any). */
  onThreshold: (s: GapGroup, unit: GapUnit, own: GapThreshold | null) => void
}) {
  const s = opened ? all.find((g) => g.key === opened.group) : undefined
  const unit = s?.units.find((u) => u.number === opened?.unit)
  const row = opened?.row != null ? s?.rows.find((r) => r.quality.key === opened.row) : undefined
  const cell = row?.cells.find((c) => c.unit === opened?.unit)
  const part = opened?.row == null ? s?.parts?.find((p) => p.unit === opened?.unit) : undefined
  const show = !!s && !!unit && (!!cell || !!part)

  let body: React.ReactNode = null
  if (show) {
    const mine = (cell ?? part)!.state === "mine"
    const mark = (cell ?? part)!.mark
    const accepted = (cell ?? part)!.accepted
    // The choice is made for this row, or for every row from the view by part.
    const scope = row ? row.quality.key : ""
    const markScope = cell ? cell.markQuality : ""
    const look = mark ? marks[mark] : cell ? states[cell.state] : partStates[part!.state]
    const set = (action: "accept" | "ignore", torrent?: number) =>
      onMark({ group: s.key, action, quality: scope, unit: unit.id, torrent })
    const unset = (action: "accept" | "ignore") => onMark({ group: s.key, action, quality: markScope, unit: unit.id }, true)
    const refs = cell ? cell.torrents : unit.versions
    const one = s.kind === "series" ? "season" : "film"
    body = (
      <>
        <DialogHeader>
          <DialogTitle>
            {s.title} · {unit.name}
          </DialogTitle>
          <DialogDescription>
            {look.hint}
            {row
              ? `${cell!.state === "other_quality" ? ": you wanted " : " · "}${row.quality.label}`
              : part!.threshold
                ? t(" · minimum quality of this {one}: {value}", { one, value: thresholdLabel(part!.threshold) })
                : t(" · minimum quality: {value}", { value: thresholdLabel(s.threshold) })}
          </DialogDescription>
        </DialogHeader>
        {cell?.state === "other_quality" && (
          <div className="flex flex-wrap gap-1">
            {cell.qualities.map((q) => (
              <Badge key={q} variant="warning">
                {q}
              </Badge>
            ))}
          </div>
        )}
        {mark && mark !== "complete" && cell && markScope === "" && (
          <p className="text-muted-foreground text-xs">{t("Choice made for all qualities, from the {kinds} view.", { kinds: kinds[s.kind].byPart.toLowerCase() })}</p>
        )}
        <TorrentLinks
          refs={refs}
          accepted={mark === "accepted" ? accepted : 0}
          onAccept={mine ? undefined : (id) => set("accept", id)}
          onUnaccept={() => unset("accept")}
          onBan={onBan}
        />
        {!mine && (
          <p className="text-muted-foreground text-xs">
            {row
              ? t("\"This one is fine\" and \"Ignore\" only apply to {quality}.", { quality: row.quality.label || t("this quality") })
              : t("\"This one is fine\" and \"Ignore\" apply to all qualities, also in the by-quality view.")}
          </p>
        )}
        {unit.tmdbId && !mine ? <PlanPart s={s} tmdbId={unit.tmdbId} title={unit.name} /> : null}
        <DialogFooter className="sm:justify-between">
          {unit.tmdbId ? (
            <Button variant="ghost" size="sm" asChild>
              <a href={`https://www.themoviedb.org/movie/${unit.tmdbId}`} target="_blank" rel="noreferrer">
                <ExternalLink /> {t("The film on TMDB")}
              </a>
            </Button>
          ) : (
            <span />
          )}
          {part && (
            <Button variant="outline" size="sm" className="sm:ml-auto" onClick={() => onThreshold(s, unit, part.threshold)}>
              <Gauge /> {t("Minimum quality of this")} {one}…
            </Button>
          )}
          {!mine &&
            (mark === "ignored" ? (
              <Button variant="outline" size="sm" onClick={() => unset("ignore")}>
                <Undo2 /> {t("Stop ignoring")}
              </Button>
            ) : (
              <Button variant="outline" size="sm" onClick={() => set("ignore")}>
                <EyeOff /> {t("Ignore: not missing")}
              </Button>
            ))}
        </DialogFooter>
      </>
    )
  }
  return (
    <Dialog open={show} onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="sm:max-w-2xl">{body}</DialogContent>
    </Dialog>
  )
}

/** The release groups the user banned, for every kind of check: add some, take some back. */
function BannedDialog({
  open,
  onOpenChange,
  groups,
  onSave,
  saving,
}: {
  open: boolean
  onOpenChange: (o: boolean) => void
  groups: string[]
  onSave: (groups: string[]) => void
  saving: boolean
}) {
  const [list, setList] = useState(groups)
  const [text, setText] = useState("")
  const [prev, setPrev] = useState({ open, groups })
  if (prev.open !== open || prev.groups !== groups) {
    setPrev({ open, groups })
    if (open) {
      setList(groups)
      setText("")
    }
  }
  // "FLUX, -Arc" → FLUX and Arc, once each whatever the case.
  const words = (item: string) => item.split(/[\s,;]+/).map((w) => w.replace(/^-+/, "")).filter(Boolean)
  const merge = (more: string[]) => {
    const seen = new Set(list.map((g) => g.toLowerCase()))
    const out = [...list]
    for (const w of more)
      if (!seen.has(w.toLowerCase())) {
        seen.add(w.toLowerCase())
        out.push(w)
      }
    return out
  }
  const add = (e: React.FormEvent) => {
    e.preventDefault()
    setList(merge(words(text)))
    setText("")
  }
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>{t("Banned groups")}</DialogTitle>
          <DialogDescription>
            {t("Releases by these groups are not enough: if a season or a film is on the tracker only by them, it stays missing but in pink, with less priority. The group is the part after the last \"-\" of the name. Applies to series, sagas and collections; your own releases never count as banned.")}
          </DialogDescription>
        </DialogHeader>
        <form onSubmit={add} className="flex gap-2">
          <Input
            value={text}
            onChange={(e) => setText(e.target.value)}
            placeholder={t("E.g. FLUX, YIFY")}
            aria-label={t("Groups to ban")}
            className="flex-1"
          />
          <Button type="submit" variant="outline" disabled={!text.trim()}>
            <Plus /> {t("Add")}
          </Button>
        </form>
        {list.length > 0 ? (
          <div className="flex flex-wrap gap-1.5">
            {list.map((g) => (
              <Badge key={g} variant="pink" className="gap-1 pr-1">
                <Ban /> {g}
                <button
                  type="button"
                  className="hover:bg-pink-500/20 rounded p-0.5"
                  aria-label={`Unban ${g}`}
                  onClick={() => setList(list.filter((x) => x !== g))}
                >
                  <X className="size-3" />
                </button>
              </Badge>
            ))}
          </div>
        ) : (
          <p className="text-muted-foreground text-sm">{t("No banned groups.")}</p>
        )}
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            {t("Cancel")}
          </Button>
          <Button disabled={saving} onClick={() => onSave(text.trim() ? merge(words(text)) : list)}>
            {t("Save")}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

/** The collections followed: add one from its address on MDBList, see whether it was checked, stop following it. */
function ListSources({
  sources,
  groups,
  enabled,
  disabledReason,
}: {
  sources: GapListSource[]
  groups: GapGroup[]
  enabled: boolean
  disabledReason: string
}) {
  const [url, setUrl] = useState("")
  const [removing, setRemoving] = useState<GapListSource | null>(null)
  const add = useAction((u: string) => api.addGapList(u))
  const remove = useAction((id: number) => api.removeGapList(id), t("Collection removed"))
  const byKey = new Map(groups.map((g) => [g.key, g]))

  const submit = (e: React.FormEvent) => {
    e.preventDefault()
    if (!url.trim()) return
    add.mutate(url.trim(), {
      onSuccess: (l) => {
        setUrl("")
        toast.success(`Collection "${l.title || l.path}" added`, {
          description: t("Checking it right away: its films show up shortly."),
        })
      },
    })
  }

  return (
    <Card className="gap-3">
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <Library className="text-muted-foreground size-4" /> {t("Followed collections (")}{sources.length})
        </CardTitle>
        <CardDescription>
          {t("Paste the link of a public MDBList list: made by you or by others, even copied from IMDb or Trakt. Every check reads it again, so if it changes on MDBList it changes here too.")}
        </CardDescription>
      </CardHeader>
      <CardContent className="grid gap-3">
        {enabled ? (
          <form onSubmit={submit} className="flex flex-wrap gap-2">
            <Input
              value={url}
              onChange={(e) => setUrl(e.target.value)}
              placeholder={t("https://mdblist.com/lists/user/list-name")}
              aria-label={t("Link of the list on MDBList")}
              className="min-w-[240px] flex-1"
            />
            <Button type="submit" disabled={add.isPending || !url.trim()}>
              <Plus /> {t("Add")}
            </Button>
          </form>
        ) : (
          <p className="text-muted-foreground text-sm">{disabledReason}</p>
        )}
        {sources.length > 0 && (
          <ul className="max-h-72 divide-y overflow-y-auto rounded-lg border">
            {sources.map((l) => {
              const g = byKey.get(`${l.source}:${l.path}`)
              const status = !g
                ? t("Waiting for the check")
                : g.status !== "ok"
                  ? t("List not found on MDBList")
                  : `${g.units.length} ${kinds.list.units(g.units.length)} · ${g.mine.length} ${kinds.list.mine(g.mine.length)}${g.hidden ? " · hidden" : ""}`
              return (
                <li key={l.id} className="flex items-center gap-2 py-1.5 pr-1.5 pl-3">
                  <div className="min-w-0 flex-1">
                    <div className="truncate text-sm font-medium">{l.title || l.path}</div>
                    <div
                      className={cn(
                        "truncate text-xs",
                        g && g.status !== "ok" ? "text-destructive" : "text-muted-foreground"
                      )}
                    >
                      {status}
                    </div>
                  </div>
                  <Button variant="ghost" size="icon-sm" asChild>
                    <a href={l.url} target="_blank" rel="noreferrer" aria-label={t("Open on MDBList")}>
                      <ExternalLink />
                    </a>
                  </Button>
                  <Button variant="ghost" size="icon-sm" aria-label={t("Stop following")} onClick={() => setRemoving(l)}>
                    <Trash2 />
                  </Button>
                </li>
              )
            })}
          </ul>
        )}
      </CardContent>
      <AlertDialog open={removing !== null} onOpenChange={(o) => !o && setRemoving(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{t("Stop following \"")}{removing?.title || removing?.path}"?</AlertDialogTitle>
            <AlertDialogDescription>
              {t("Its results and the choices made on its films (accepted, ignored, minimum quality) go away. The list on MDBList stays as it is.")}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{t("Cancel")}</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive hover:bg-destructive/90 text-white"
              onClick={() => removing && remove.mutate(removing.id)}
            >
              {t("Stop following")}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </Card>
  )
}

/** The list of one kind: stats, filters, the cards, the hidden and the unverifiable ones. */
function GapList({
  kind,
  all,
  running,
  checkedAt,
  prefs,
  bannedGroups,
  types,
  resolutions,
  layout,
  onLayout,
  onCheck,
  header,
  empty,
}: {
  kind: GapKind
  all: GapGroup[]
  running: boolean
  checkedAt: string | null | undefined
  prefs: GapPrefs
  /** Release groups the user banned, for every kind. */
  bannedGroups: string[]
  types: string[]
  resolutions: string[]
  layout: Layout
  onLayout: (l: Layout) => void
  onCheck?: () => void
  /** Shown under the introduction. */
  header?: React.ReactNode
  /** What to say when there is nothing at all, in place of the usual. */
  empty?: string
}) {
  const k = kinds[kind]
  const [query, setQuery] = useState("")
  const [onlyMissing, setOnlyMissing] = useState(true)
  const [group, setGroup] = useState("all")
  const [page, setPage] = useState(0)
  const [opened, setOpened] = useState<Opened | null>(null)
  const [showHidden, setShowHidden] = useState(false)
  // The minimum quality being edited: of every group (null key), of one, or of one of its parts (unit: GapUnit.id).
  const [editing, setEditing] = useState<{
    key: string | null
    unit?: number
    title: string
    initial: GapThreshold
    custom: boolean
  } | null>(null)

  const mark = useAction(({ input, remove }: { input: GapMarkInput; remove?: boolean }) =>
    remove ? api.removeGapMark(kind, input) : api.setGapMark(kind, input)
  )
  const savePrefs = useAction((p: GapPrefs) => api.saveMissingPrefs(kind, p))
  const onMark: MarkFn = (input, remove) => mark.mutate({ input, remove })
  const [editingBanned, setEditingBanned] = useState(false)
  const saveBanned = useAction((groups: string[]) => api.saveBannedGroups(groups))
  const onBan = (group: string, ban: boolean) =>
    saveBanned.mutate(
      ban ? [...bannedGroups, group] : bannedGroups.filter((g) => g.toLowerCase() !== group.toLowerCase()),
      { onSuccess: () => toast.success(ban ? `${group} banned` : `${group} unbanned`) }
    )

  const grid = layout === "grid"
  const verifiable = useMemo(() => all.filter((s) => s.status === "ok"), [all])
  const visibleGroups = useMemo(() => verifiable.filter((s) => !s.hidden), [verifiable])
  const hidden = useMemo(() => verifiable.filter((s) => s.hidden), [verifiable])
  const unverifiable = useMemo(() => all.filter((s) => s.status !== "ok"), [all])
  const stale = layout === "parts" && verifiable.some((s) => s.stale)
  const quality = grid ? group : "all"

  const groups = useMemo(() => {
    const set = new Map<string, number>()
    for (const s of visibleGroups)
      for (const r of s.rows) {
        const g = [r.quality.resolution, r.quality.type].filter(Boolean).join(" ")
        if (g) set.set(g, parseInt(r.quality.resolution) || 0)
      }
    return [...set.entries()].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0])).map(([g]) => g)
  }, [visibleGroups])

  const shown = useMemo(() => {
    const q = query.trim().toLowerCase()
    const matching = visibleGroups.filter((s) => {
      const rows = s.rows.filter((r) => inGroup(r.quality.label, quality))
      // A collection with none of the user's films has no rows: shown anyway, with every quality.
      const noRows = s.rows.length === 0 && quality === "all"
      if (rows.length === 0 && !noRows) return false
      if (onlyMissing && !(noRows && !byPart(s, layout))) {
        const missing = byPart(s, layout) ? s.partTotals.missing : totals(rows.filter((r) => !r.hidden)).missing
        if (missing === 0) return false
      }
      return (
        !q ||
        s.title.toLowerCase().includes(q) ||
        s.mine.some((m) => m.name.toLowerCase().includes(q)) ||
        (kind !== "series" && s.units.some((u) => u.name.toLowerCase().includes(q)))
      )
    })
    // Missing only what banned groups uploaded: less priority, after the others.
    const later = (s: GapGroup) => (urgentIn(s, layout) === 0 && missingIn(s, layout) > 0 ? 1 : 0)
    return matching.sort((a, b) => later(a) - later(b))
  }, [visibleGroups, query, quality, onlyMissing, kind, layout])

  const stats = useMemo(() => {
    const item = visibleGroups
      .map((s) => {
        if (byPart(s, layout)) {
          const p = s.partTotals
          return { missing: p.missing, available: p.available, banned: p.banned, other: p.below, absent: p.absent }
        }
        const rows = s.rows.filter((r) => !r.hidden && inGroup(r.quality.label, quality))
        if (!s.rows.some((r) => inGroup(r.quality.label, quality))) return null
        const x = totals(rows)
        return { missing: x.missing, available: x.available, banned: x.banned, other: x.otherQuality, absent: x.absent }
      })
      .filter((x) => x !== null)
    return {
      groups: item.length,
      withMissing: item.filter((x) => x.missing > x.banned).length,
      available: item.reduce((n, x) => n + x.available, 0),
      banned: item.reduce((n, x) => n + x.banned, 0),
      other: item.reduce((n, x) => n + x.other, 0),
      absent: item.reduce((n, x) => n + x.absent, 0),
    }
  }, [visibleGroups, quality, layout])

  const pages = Math.max(1, Math.ceil(shown.length / PAGE_SIZE))
  const current = Math.min(page, pages - 1)
  const visible = shown.slice(current * PAGE_SIZE, (current + 1) * PAGE_SIZE)
  const reset = <T,>(fn: (v: T) => void) => (v: T) => {
    fn(v)
    setPage(0)
  }

  const statCards: { label: string; value: number; icon: React.ElementType; tone?: string }[] = [
    { label: k.noun, value: stats.groups, icon: Layers },
    { label: t("With missing"), value: stats.withMissing, icon: TriangleAlert, tone: "text-amber-600 dark:text-amber-400" },
    {
      label: grid ? t("By others, same quality") : t("By others, above threshold"),
      value: stats.available,
      icon: Users,
      tone: "text-emerald-600 dark:text-emerald-400",
    },
    { label: t("Banned groups only"), value: stats.banned, icon: Ban, tone: "text-pink-600 dark:text-pink-400" },
    {
      label: grid ? t("Other quality only") : t("Below threshold"),
      value: stats.other,
      icon: grid ? Shuffle : ArrowDown,
      tone: "text-amber-600 dark:text-amber-400",
    },
    { label: t("Absent from the tracker"), value: stats.absent, icon: X, tone: "text-destructive" },
  ]

  const saveThreshold = (item: GapThreshold) => {
    if (!editing) return
    if (editing.key === null) savePrefs.mutate({ ...prefs, ...item }, { onSuccess: () => setEditing(null) })
    else
      mark.mutate(
        { input: { group: editing.key, action: "threshold", unit: editing.unit, threshold: item } },
        { onSuccess: () => setEditing(null) }
      )
  }

  return (
    <div className="grid gap-4">
      <p className="text-muted-foreground text-sm">{k.intro}</p>
      {header}

      <NavbarStats>
        {statCards.map((s) => (
          <StatCard key={s.label} label={s.label} value={s.value} icon={s.icon} tone={s.tone} />
        ))}
      </NavbarStats>

      <div className="flex flex-wrap items-center gap-2">
        <div className="bg-muted inline-flex rounded-lg p-0.5">
          <Button
            variant={grid ? "ghost" : "outline"}
            size="sm"
            className={cn("h-7", !grid && "bg-background")}
            onClick={() => reset(onLayout)("parts")}
          >
            <List /> {k.byPart}
          </Button>
          <Button
            variant={grid ? "outline" : "ghost"}
            size="sm"
            className={cn("h-7", grid && "bg-background")}
            onClick={() => reset(onLayout)("grid")}
          >
            <Grid3x3 /> {t("By quality")}
          </Button>
        </div>
        <div className="relative min-w-[200px] flex-1">
          <Search className="text-muted-foreground absolute top-1/2 left-2.5 size-4 -translate-y-1/2" />
          <Input value={query} onChange={(e) => reset(setQuery)(e.target.value)} placeholder={k.search} className="pl-8" />
        </div>
        {grid ? (
          <Select value={group} onValueChange={reset(setGroup)}>
            <SelectTrigger className="w-[200px]">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">{t("All qualities")}</SelectItem>
              {groups.map((g) => (
                <SelectItem key={g} value={g}>
                  {g}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        ) : (
          <Button
            variant="outline"
            onClick={() =>
              setEditing({ key: null, title: t("Minimum quality"), initial: prefs, custom: false })
            }
          >
            <Gauge /> {t("Minimum:")} {thresholdLabel(prefs)}
          </Button>
        )}
        <Button variant="outline" onClick={() => setEditingBanned(true)} title={t("Groups whose releases are not enough")}>
          <Ban /> {t("Banned groups")}{bannedGroups.length > 0 && `: ${bannedGroups.length}`}
        </Button>
        <div className="flex items-center gap-2 px-1">
          <Switch
            id={`others-count-${kind}`}
            checked={prefs.othersCount}
            disabled={savePrefs.isPending}
            onCheckedChange={(v) => savePrefs.mutate({ ...prefs, othersCount: v })}
          />
          <Label htmlFor={`others-count-${kind}`} className="whitespace-nowrap" title={t("What others uploaded doesn't count as missing")}>
            {t("Count others' uploads")}
          </Label>
        </div>
        <div className="flex items-center gap-2 px-1">
          <Switch id={`missing-only-${kind}`} checked={onlyMissing} onCheckedChange={reset(setOnlyMissing)} />
          <Label htmlFor={`missing-only-${kind}`} className="whitespace-nowrap">
            {t("Only with missing")}
          </Label>
        </div>
      </div>

      {stale && (
        <AlertBox>
          <RefreshCw />
          <AlertTitle>{t("A new check is needed")}</AlertTitle>
          <AlertDescription>
            <span>
              {t("These results come from a check made before the")} {k.byPart.toLowerCase()} {t("view: until the next check they are shown by quality.")}{" "}
              {onCheck && (
                <Button variant="link" className="h-auto p-0" onClick={onCheck}>
                  {t("Check now")}
                </Button>
              )}
            </span>
          </AlertDescription>
        </AlertBox>
      )}

      <Legend layout={layout} />

      {visible.length === 0 && (
        <Card>
          <CardContent className="text-muted-foreground py-10 text-center text-sm">
            {all.length === 0
              ? empty
                ? empty
                : running
                ? k.checking
                : checkedAt
                  ? k.empty
                  : t("No check yet: start one with Check now, or wait for the nightly one.")
              : k.noMatch}
          </CardContent>
        </Card>
      )}
      {visible.map((s) => (
        <GroupCard
          key={s.key}
          s={s}
          layout={layout}
          group={quality}
          onOpen={setOpened}
          onMark={onMark}
          onThreshold={(g) =>
            setEditing({
              key: g.key,
              title: t("Minimum quality: {title}", { title: g.title }),
              initial: g.customThreshold ? g.threshold : prefs,
              custom: g.customThreshold,
            })
          }
        />
      ))}
      {pages > 1 && (
        <div className="text-muted-foreground flex items-center justify-end gap-1 text-xs">
          <span className="mr-auto">
            {shown.length} {k.noun.toLowerCase()}
          </span>
          <Button variant="ghost" size="icon-sm" disabled={current === 0} onClick={() => setPage(current - 1)}>
            <ChevronLeft />
          </Button>
          <span className="tabular-nums">
            {current + 1} / {pages}
          </span>
          <Button variant="ghost" size="icon-sm" disabled={current >= pages - 1} onClick={() => setPage(current + 1)}>
            <ChevronRight />
          </Button>
        </div>
      )}

      {hidden.length > 0 && (
        <Card className="gap-3">
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <EyeOff className="text-muted-foreground size-4" /> {t("Hidden (")}{hidden.length})
              <Button variant="ghost" size="sm" className="ml-auto" onClick={() => setShowHidden(!showHidden)}>
                {showHidden ? t("Close") : t("Show the list")}
              </Button>
            </CardTitle>
            <CardDescription>{t("They count neither in the numbers above nor among the missing.")}</CardDescription>
          </CardHeader>
          {showHidden && (
            <CardContent>
              <ul className="max-h-72 divide-y overflow-y-auto rounded-lg border">
                {hidden.map((s) => (
                  <li key={s.key} className="flex items-center gap-2 px-3 py-1.5 text-sm">
                    <span className="min-w-0 flex-1 truncate">
                      {s.title}
                      {s.year && <span className="text-muted-foreground"> ({s.year})</span>}
                    </span>
                    {missingIn(s, layout) > 0 && (
                      <span className="text-muted-foreground text-xs">
                        
                        {t("{missingIn} missing", { missingIn: missingIn(s, layout) })}
                      </span>
                    )}
                    <Button variant="outline" size="sm" onClick={() => onMark({ group: s.key, action: "hide" }, true)}>
                      <Eye /> {t("Show")}
                    </Button>
                  </li>
                ))}
              </ul>
            </CardContent>
          )}
        </Card>
      )}

      {unverifiable.length > 0 && (!grid || group === "all") && (
        <Card className="gap-3">
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <CircleHelp className="text-muted-foreground size-4" /> {k.unverifiableTitle} ({unverifiable.length})
            </CardTitle>
            <CardDescription>{k.unverifiableHint}</CardDescription>
          </CardHeader>
          <CardContent>
            <ul className="max-h-72 divide-y overflow-y-auto rounded-lg border">
              {unverifiable.map((s) => (
                <li key={s.key} className="grid gap-0.5 px-3 py-2">
                  <div className="flex flex-wrap items-center gap-2 text-sm font-medium">
                    {s.title}
                    <span className="text-muted-foreground text-xs font-normal">{s.note}</span>
                  </div>
                  {s.mine.map((m) => (
                    <a
                      key={m.id}
                      href={m.url}
                      target="_blank"
                      rel="noreferrer"
                      className="text-muted-foreground truncate text-xs hover:underline"
                      title={m.name}
                    >
                      {m.name}
                    </a>
                  ))}
                </li>
              ))}
            </ul>
          </CardContent>
        </Card>
      )}

      <CellDialog
        opened={opened}
        all={all}
        onClose={() => setOpened(null)}
        onMark={onMark}
        onBan={onBan}
        onThreshold={(g, unit, own) => {
          setOpened(null)
          setEditing({
            key: g.key,
            unit: unit.id,
            title: t("Minimum quality: {title} · {name}", { title: g.title, name: unit.name }),
            initial: own ?? g.threshold,
            custom: !!own,
          })
        }}
      />
      <BannedDialog
        open={editingBanned}
        onOpenChange={setEditingBanned}
        groups={bannedGroups}
        saving={saveBanned.isPending}
        onSave={(groups) => saveBanned.mutate(groups, { onSuccess: () => setEditingBanned(false) })}
      />
      <ThresholdDialog
        open={editing !== null}
        onOpenChange={(o) => !o && setEditing(null)}
        title={editing?.title ?? ""}
        description={
          editing?.key === null
            ? kind === "series"
              ? t("Below this quality a season counts as missing, even if you uploaded it. Applies to {noun} without a minimum quality of their own.", { noun: k.noun.toLowerCase() })
              : t("Below this quality a film counts as missing, even if you uploaded it. Applies to {noun} without a minimum quality of their own.", { noun: k.noun.toLowerCase() })
            : editing?.unit
              ? t(kind === "series" ? tk("Only for this season, instead of the minimum quality of the {one} ({quality}): e.g. the shorts of a saga you don't want in Remux.") : tk("Only for this film, instead of the minimum quality of the {one} ({quality}): e.g. the shorts of a saga you don't want in Remux."), { one: k.one, quality: thresholdLabel(all.find((g) => g.key === editing.key)?.threshold ?? prefs) })
              : t("Only for this {one}, instead of the general minimum quality ({value}).", { one: k.one, value: thresholdLabel(prefs) })
        }
        initial={editing?.initial ?? prefs}
        types={types}
        resolutions={resolutions}
        onSave={saveThreshold}
        resetLabel={editing?.unit ? t("Use the one of the {one}", { one: k.one }) : undefined}
        onReset={
          editing?.key && editing.custom
            ? () =>
                mark.mutate(
                  { input: { group: editing.key!, action: "threshold", unit: editing.unit }, remove: true },
                  { onSuccess: () => setEditing(null) }
                )
            : undefined
        }
      />
    </div>
  )
}

/** Missing seasons of the series and films of the sagas and the collections, one tab each, with the shared check. */
export function MissingPage({ view, onView }: { view: MissingView; onView: (v: MissingView) => void }) {
  const series = useMissingSeries()
  const moved = usePlanMoved()
  const sagas = useMissingSagas()
  const lists = useMissingLists()
  const check = useAction(() => api.checkMissing())
  const plan = usePlan()
  const planned = useMemo(() => new Map((plan.data?.entries ?? []).map((e) => [e.tmdbId, e as PlanEntry])), [plan.data])

  const current = view === "series" ? series : view === "sagas" ? sagas : lists
  const data = current.data
  // The same check fills both tabs.
  const state = data?.state
  const running = !!state?.running || check.isPending
  const seriesAll = useMemo(() => series.data?.series ?? [], [series.data])
  const sagasAll = useMemo(() => sagas.data?.sagas ?? [], [sagas.data])
  const listsAll = useMemo(() => lists.data?.lists ?? [], [lists.data])
  const [layouts, setLayout] = useLayouts()
  // Those missing only what banned groups uploaded are left out: less priority.
  const missingOf = (all: GapGroup[], kind: GapKind) =>
    all.filter((g) => g.status === "ok" && !g.hidden && urgentIn(g, layouts[kind]) > 0).length

  const run = () =>
    check.mutate(undefined, {
      onSuccess: () =>
        toast.success(t("Check started"), {
          description: t("Seasons, sagas and collections from TMDB and MDBList and torrents from the tracker are being read in the background."),
        }),
    })

  if (series.isLoading || sagas.isLoading || lists.isLoading) return <Skeleton className="h-48 w-full" />
  const failed = series.error ?? sagas.error ?? lists.error
  if (failed)
    return (
      <Card>
        <CardContent className="text-destructive py-6 text-center text-sm">{t("Loading failed: {message}", { message: failed.message })}</CardContent>
      </Card>
    )

  if (data && !data.enabled && seriesAll.length === 0 && sagasAll.length === 0 && listsAll.length === 0)
    return (
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <CloudOff className="size-4" /> {t("Missing seasons and films check not enabled")}
          </CardTitle>
          <CardDescription>
            
            {t("{disabledReason} From then on, every night bookrr checks the series you uploaded at least one season of, the sagas you uploaded at least one film of and the collections you follow.", { disabledReason: data.disabledReason })}
          </CardDescription>
        </CardHeader>
      </Card>
    )

  const phase = state?.phase ? phases[state.phase] : ""

  return (
    <Planned.Provider value={planned}>
      <Tabs value={view} onValueChange={(v) => onView(v as MissingView)} className="gap-4">
        <div className="flex flex-wrap items-center gap-2">
          <TabsList>
            <TabsTrigger value="series">
              <Tv /> {t("TV series")}
              {missingOf(seriesAll, "series") > 0 && (
                <Badge variant="warning" className="ml-1 px-1.5">
                  {missingOf(seriesAll, "series")}
                </Badge>
              )}
            </TabsTrigger>
            <TabsTrigger value="sagas">
              <Clapperboard /> {t("Sagas")}
              {missingOf(sagasAll, "saga") > 0 && (
                <Badge variant="warning" className="ml-1 px-1.5">
                  {missingOf(sagasAll, "saga")}
                </Badge>
              )}
            </TabsTrigger>
            <TabsTrigger value="lists">
              <Library /> {t("Collections")}
              {missingOf(listsAll, "list") > 0 && (
                <Badge variant="warning" className="ml-1 px-1.5">
                  {missingOf(listsAll, "list")}
                </Badge>
              )}
            </TabsTrigger>
          </TabsList>
          <div className="ml-auto flex items-center gap-2">
            <Tooltip>
              <TooltipTrigger asChild>
                <span className="text-muted-foreground text-xs">
                  {running
                    ? state?.total
                      ? t("Checking: {phase} ({done}/{total})…", { phase, done: state.done, total: state.total })
                      : t("Checking…")
                    : t("Checked {when}", { when: formatRelative(data?.checkedAt) })}
                </span>
              </TooltipTrigger>
              <TooltipContent>
                {state?.lastResult || t("No check yet")}
                {data?.checkAt && t(" · every night at {checkAt}", { checkAt: data.checkAt })}
              </TooltipContent>
            </Tooltip>
            {data?.enabled && !moved && (
              <Button variant="outline" size="sm" disabled={running} onClick={run}>
                <RefreshCw className={cn(running && "animate-spin")} /> {t("Check now")}
              </Button>
            )}
          </div>
        </div>

        <PlanMovedAlert />
        {data && !data.enabled && !moved && (
          <AlertBox variant="warning">
            <CloudOff />
            <AlertTitle>{t("Check not enabled")}</AlertTitle>
            <AlertDescription>{t("These results are no longer updated. {disabledReason}", { disabledReason: data.disabledReason })}</AlertDescription>
          </AlertBox>
        )}
        {state?.lastError && (
          <AlertBox variant="destructive">
            <TriangleAlert />
            <AlertTitle>{t("Last check failed")}</AlertTitle>
            <AlertDescription>{state.lastError}</AlertDescription>
          </AlertBox>
        )}

        <TabsContent value="series">
          <GapList
            kind="series"
            all={seriesAll}
            running={running}
            checkedAt={series.data?.checkedAt}
            prefs={series.data?.prefs ?? noPrefs}
            bannedGroups={series.data?.bannedGroups ?? noGroups}
            types={series.data?.types ?? []}
            resolutions={series.data?.resolutions ?? []}
            layout={layouts.series}
            onLayout={(l) => setLayout("series", l)}
            onCheck={data?.enabled && !running ? run : undefined}
          />
        </TabsContent>
        <TabsContent value="sagas">
          <GapList
            kind="saga"
            all={sagasAll}
            running={running}
            checkedAt={sagas.data?.checkedAt}
            prefs={sagas.data?.prefs ?? noPrefs}
            bannedGroups={sagas.data?.bannedGroups ?? noGroups}
            types={sagas.data?.types ?? []}
            resolutions={sagas.data?.resolutions ?? []}
            layout={layouts.saga}
            onLayout={(l) => setLayout("saga", l)}
            onCheck={data?.enabled && !running ? run : undefined}
          />
        </TabsContent>
        <TabsContent value="lists">
          <GapList
            kind="list"
            all={listsAll}
            running={running}
            checkedAt={lists.data?.checkedAt}
            prefs={lists.data?.prefs ?? noPrefs}
            bannedGroups={lists.data?.bannedGroups ?? noGroups}
            types={lists.data?.types ?? []}
            resolutions={lists.data?.resolutions ?? []}
            layout={layouts.list}
            onLayout={(l) => setLayout("list", l)}
            onCheck={data?.enabled && !running ? run : undefined}
            header={
              <ListSources
                sources={lists.data?.sources ?? []}
                groups={listsAll}
                enabled={!!lists.data?.listsEnabled}
                disabledReason={lists.data?.listsDisabledReason ?? ""}
              />
            }
            empty={lists.data?.sources.length === 0 ? kinds.list.empty : undefined}
          />
        </TabsContent>
      </Tabs>
    </Planned.Provider>
  )
}
