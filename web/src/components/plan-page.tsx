import { useMemo, useState } from "react"
import { useQuery } from "@tanstack/react-query"
import {
  CircleArrowUp,
  Clapperboard,
  Lightbulb,
  CircleCheck,
  CircleDashed,
  CalendarClock,
  Disc3,
  ListTodo,
  Loader2,
  Plus,
  Search,
  SearchX,
  StickyNote,
  Trash2,
  TriangleAlert,
  Hammer,
  Ban,
  HardDriveDownload,
} from "lucide-react"
import { toast } from "sonner"

import { SiteIcon } from "@/components/brand-icons"
import { ActionSeparator, IconAction, rowActions } from "@/components/icon-action"
import { NavbarStats, StatCard } from "@/components/navbar-stats"
import { PlanDiscsDialog } from "@/components/plan-discs"
import { PlanMovedAlert, usePlanMoved } from "@/components/plan-moved"
import {
  LoadTorrentDialog,
  PlanTorrents,
  SendTorrentsDialog,
  TorrentLabelDialog,
  type TorrentAction,
} from "@/components/plan-torrents"
import { TorrentSheet } from "@/components/torrent-sheet"
import { TableCard } from "@/components/table-card"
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
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Textarea } from "@/components/ui/textarea"
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip"
import { api, type Alert, type PlanItem, type PlanLookup, type PlanStatus } from "@/lib/api"
import { formatDate, formatRelative } from "@/lib/format"
import { keys, useAction, usePlan } from "@/lib/queries"
import { cn } from "@/lib/utils"
import { MAX_VERSION, VERSIONS, versionLabel } from "@/lib/versions"
import { t } from "@/lib/i18n"

export const planStatuses: {
  value: PlanStatus
  label: string
  icon: React.ElementType
  tone: string
  /** The colors of the status badge of a row. */
  pill: string
}[] = [
  {
    value: "todo",
    label: t("To do"),
    icon: CircleDashed,
    tone: "text-sky-600 dark:text-sky-400",
    pill: "border-sky-500/30 bg-sky-500/10 text-sky-700 dark:text-sky-300",
  },
  {
    value: "doing",
    label: t("In progress"),
    icon: Hammer,
    tone: "text-amber-600 dark:text-amber-400",
    pill: "border-amber-500/35 bg-amber-500/10 text-amber-700 dark:text-amber-300",
  },
  {
    value: "downloaded",
    label: t("Downloaded"),
    icon: HardDriveDownload,
    tone: "text-violet-600 dark:text-violet-400",
    pill: "border-violet-500/30 bg-violet-500/10 text-violet-700 dark:text-violet-300",
  },
  {
    value: "done",
    label: t("Done"),
    icon: CircleCheck,
    tone: "text-emerald-600 dark:text-emerald-400",
    pill: "border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300",
  },
  { value: "dropped", label: t("Dropped"), icon: Ban, tone: "text-muted-foreground", pill: "bg-muted text-muted-foreground" },
]
const statusOf = (s: PlanStatus) => planStatuses.find((x) => x.value === s)!

type Filter = "open" | "available" | PlanStatus | "all"

const resolutionRank: Record<string, number> = { "2160p": 5, "1080p": 4, "1080i": 3, "720p": 2, "576p": 1, "480p": 1 }
const typeRank: Record<string, number> = { "Full Disc": 5, Remux: 5, Encode: 4, "WEB-DL": 3, WEBRip: 2, HDTV: 1 }

/** How good the best release found is: type first, then resolution (as Prowlarr's ranking). */
function bestRank(it: PlanItem) {
  const b = it.best
  if (!b?.resolution) return 0
  return (typeRank[b.type] ?? 0) * 10 + (resolutionRank[b.resolution] ?? 0)
}

const statusOrder: Record<PlanStatus, number> = { downloaded: 0, doing: 1, todo: 2, done: 3, dropped: 4 }

/** Resolution and type, as "2160p Remux". */
function grade(resolution: string, type: string) {
  return [resolution, type].filter(Boolean).join(" ")
}

const year = (date: string) => date.slice(0, 4)
/** "2027-05-01" as "01/05/2027". */
const day = (date: string) => date.split("-").reverse().join("/")
const tmdbUrl = (id: number) => `https://www.themoviedb.org/movie/${id}`
const posterUrl = (path: string) => `https://image.tmdb.org/t/p/w92${path}`

/** Where the film was added from, as "Saga: Matrix". */
function sourceLabel(it: { source: string; sourceTitle: string }) {
  if (!it.source) return ""
  const kind = it.source.startsWith("saga:") ? t("Saga") : it.source.startsWith("list:") ? t("Collection") : t("From")
  return `${kind}: ${it.sourceTitle || it.source}`
}

export function PlanPage({ onResolve }: { onResolve: (a: Alert) => void }) {
  const plan = usePlan()
  const data = plan.data
  const [filter, setFilter] = useState<Filter>("open")
  const moved = usePlanMoved()
  const [query, setQuery] = useState("")
  const [adding, setAdding] = useState(false)
  const [editing, setEditing] = useState<PlanItem | null>(null)
  const [versionOf, setVersionOf] = useState<PlanItem | null>(null)
  const [removing, setRemoving] = useState<PlanItem | null>(null)
  const [torrentAction, setTorrentAction] = useState<TorrentAction | null>(null)
  // The film whose full discs are shown, by id: its torrents stay current.
  const [discsOf, setDiscsOf] = useState<number | null>(null)
  // The torrent of the plan open in the sheet of the Torrents page.
  const [openHash, setOpenHash] = useState<string | null>(null)
  const torrents = useQuery({ queryKey: keys.torrents, queryFn: api.torrents, enabled: openHash !== null })
  const openTorrent = openHash ? (torrents.data?.find((item) => item.hash === openHash) ?? null) : null
  const update = useAction(({ id, status }: { id: number; status: PlanStatus }) => api.updatePlan(id, { status }))
  const remove = useAction((id: number) => api.deletePlan(id), t("Film removed from the plan"))
  const search = useAction((id: number) => api.searchPlan(id), t("Best version search started"))

  const all = useMemo(() => data?.entries ?? [], [data])
  const open = (it: PlanItem) => it.status === "todo" || it.status === "doing" || it.status === "downloaded"
  const counts: Record<Filter, number> = {
    open: all.filter(open).length,
    available: all.filter((it) => open(it) && it.best?.better).length,
    todo: all.filter((it) => it.status === "todo").length,
    doing: all.filter((it) => it.status === "doing").length,
    downloaded: all.filter((it) => it.status === "downloaded").length,
    done: all.filter((it) => it.status === "done").length,
    dropped: all.filter((it) => it.status === "dropped").length,
    all: all.length,
  }
  const visible = useMemo(() => {
    const q = query.trim().toLowerCase()
    return all
      .filter((it) => {
        switch (filter) {
          case "all":
            return true
          case "open":
            return open(it)
          case "available":
            return open(it) && !!it.best?.better
          default:
            return it.status === filter
        }
      })
      .filter(
        (it) =>
          !q ||
          [it.title, it.originalTitle, it.note, it.sourceTitle, String(it.tmdbId)].some((s) =>
            s.toLowerCase().includes(q),
          ),
      )
      .sort((a, b) => statusOrder[a.status] - statusOrder[b.status] || bestRank(b) - bestRank(a))
  }, [all, filter, query])

  const best = data?.best
  const stats: { key: Filter; label: string; icon: React.ElementType; tone?: string }[] = [
    { key: "open", label: t("To release"), icon: ListTodo, tone: "text-sky-600 dark:text-sky-400" },
    ...(data?.searchEnabled
      ? [
          {
            key: "available" as Filter,
            label: t("Found"),
            icon: CircleArrowUp,
            tone: "text-amber-600 dark:text-amber-400",
          },
        ]
      : []),
    { key: "doing", label: t("In progress"), icon: Hammer },
    {
      key: "downloaded",
      label: t("Downloaded"),
      icon: HardDriveDownload,
      tone: "text-violet-600 dark:text-violet-400",
    },
    { key: "done", label: t("Done"), icon: CircleCheck, tone: "text-emerald-600 dark:text-emerald-400" },
    { key: "all", label: t("All"), icon: ListTodo },
  ]

  return (
    <div className="grid gap-4">
      <NavbarStats>
        {stats.map((s) => (
          <StatCard
            key={s.key}
            label={s.label}
            value={counts[s.key]}
            icon={s.icon}
            tone={s.tone}
            active={filter === s.key}
            loading={plan.isLoading}
            onClick={() => setFilter(s.key)}
          />
        ))}
      </NavbarStats>

      <div className="flex flex-wrap items-center gap-2">
        <p className="text-muted-foreground max-w-3xl text-sm">
          {t("The films you want to release: add them by their TMDB, or from Missing. For each one bookrr searches Prowlarr for the best existing version up to a Remux (type first, then resolution); its full discs you search with the disc icon of the film. Load its .torrent (two for a merge) and download it on a client: the film becomes downloaded when complete, and done when you upload it to the tracker.")}
        </p>
        <Button className="ml-auto" disabled={!data?.enabled || moved} onClick={() => setAdding(true)}>
          <Plus /> {t("Add film")}
        </Button>
      </div>

      <PlanMovedAlert />
      {data && !data.enabled && (
        <AlertBox>
          <TriangleAlert />
          <AlertTitle>{t("You can't add films")}</AlertTitle>
          <AlertDescription>{data.disabledReason}</AlertDescription>
        </AlertBox>
      )}
      {data && data.enabled && !data.searchEnabled && (
        <AlertBox>
          <SearchX />
          <AlertTitle>{t("Max resolution not available")}</AlertTitle>
          <AlertDescription>{data.searchDisabledReason}</AlertDescription>
        </AlertBox>
      )}
      {best?.lastError && (
        <AlertBox variant="destructive">
          <TriangleAlert />
          <AlertTitle>{t("Last Prowlarr search failed")}</AlertTitle>
          <AlertDescription>{best.lastError}</AlertDescription>
        </AlertBox>
      )}

      <div className="relative max-w-sm">
        <Search className="text-muted-foreground absolute top-1/2 left-2.5 size-4 -translate-y-1/2" />
        <Input
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder={t("Search the plan…")}
          className="pl-8"
        />
      </div>

      {plan.isLoading ? (
        <Skeleton className="h-40 w-full" />
      ) : (
        <TableCard>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>{t("Film")}</TableHead>
                <TableHead>{t("Best version")}</TableHead>
                <TableHead>{t("Download")}</TableHead>
                <TableHead>{t("Status")}</TableHead>
                <TableHead className="w-0" />
              </TableRow>
            </TableHeader>
            <TableBody>
              {visible.length === 0 && (
                <TableRow>
                  <TableCell colSpan={5} className="text-muted-foreground py-10 text-center">
                    {all.length === 0
                      ? t("The plan is empty: add a film by its TMDB, or from Missing.")
                      : t("No films match the filters.")}
                  </TableCell>
                </TableRow>
              )}
              {visible.map((it) => (
                <TableRow
                  key={it.id}
                  // Everything at the top: a merge makes the row tall.
                  className={cn("group/row [&>td]:align-top", it.status === "dropped" && "opacity-60")}
                >
                  <TableCell className="max-w-0 min-w-[240px] whitespace-normal">
                    <div className="flex items-start gap-3">
                      {it.posterPath ? (
                        <img
                          src={posterUrl(it.posterPath)}
                          alt=""
                          loading="lazy"
                          className="h-14 w-10 shrink-0 rounded object-cover"
                        />
                      ) : (
                        <div className="bg-muted h-14 w-10 shrink-0 rounded" />
                      )}
                      <div className="min-w-0">
                        <a
                          href={tmdbUrl(it.tmdbId)}
                          target="_blank"
                          rel="noreferrer"
                          className="line-clamp-2 font-medium break-words hover:underline"
                          title={it.title}
                        >
                          {it.title}
                          {it.releaseDate && (
                            <span className="text-muted-foreground font-normal"> ({year(it.releaseDate)})</span>
                          )}
                        </a>
                        <div className="text-muted-foreground truncate text-xs">
                          {[it.originalTitle !== it.title && it.originalTitle, sourceLabel(it)]
                            .filter(Boolean)
                            .join(" · ")}
                        </div>
                        {it.note && (
                          <div className="text-muted-foreground truncate text-xs italic" title={it.note}>
                            {it.note}
                          </div>
                        )}
                        <PlanVersion it={it} onEdit={() => setVersionOf(it)} />
                        <TrackerHint it={it} />
                      </div>
                    </div>
                  </TableCell>
                  <TableCell>
                    <PlanBest it={it} searchEnabled={!!data?.searchEnabled} />
                  </TableCell>
                  <TableCell className="whitespace-normal">
                    <PlanTorrents it={it} onAction={setTorrentAction} onOpenTorrent={setOpenHash} />
                  </TableCell>
                  <TableCell>
                    <Select
                      value={it.status}
                      onValueChange={(v) => update.mutate({ id: it.id, status: v as PlanStatus })}
                    >
                      <SelectTrigger
                        size="sm"
                        aria-label={t("Status")}
                        className={cn(
                          "h-7 rounded-full px-2.5 font-medium shadow-none data-[size=sm]:h-7 [&_svg:not([class*='text-'])]:text-current",
                          statusOf(it.status).pill,
                        )}
                      >
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        {planStatuses.map((s) => (
                          <SelectItem key={s.value} value={s.value}>
                            <s.icon className={s.tone} /> {s.label}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                    {it.status === "done" && it.doneAt && (
                      <div className="text-muted-foreground mt-1 text-xs">{formatDate(it.doneAt)}</div>
                    )}
                    {it.status === "downloaded" && it.downloadedAt && (
                      <div className="text-muted-foreground mt-1 text-xs">{formatDate(it.downloadedAt)}</div>
                    )}
                  </TableCell>
                  <TableCell>
                    <div className={cn("flex items-center justify-end gap-0.5", rowActions)}>
                      {data?.searchEnabled && (
                        <>
                          <IconAction
                            label={it.searching ? t("Searching the best version…") : t("Search best version now")}
                            disabled={it.searching || search.isPending}
                            onClick={() => search.mutate(it.id)}
                          >
                            {it.searching ? <Loader2 className="animate-spin" /> : <Search />}
                          </IconAction>
                          <IconAction label={t("Search Full Discs")} onClick={() => setDiscsOf(it.id)}>
                            <Disc3 />
                          </IconAction>
                        </>
                      )}
                      <IconAction label={it.note ? t("Edit the note") : "Add a note"} active={!!it.note} onClick={() => setEditing(it)}>
                        <StickyNote />
                      </IconAction>
                      <IconAction
                        label={it.version !== null ? `Version: ${versionLabel(it.version)}` : t("Choose the version")}
                        active={it.version !== null}
                        onClick={() => setVersionOf(it)}
                      >
                        <Clapperboard />
                      </IconAction>
                      {/* "" without a tracker, for every film. */}
                      {it.trackerUrl && (
                        <IconAction label={t("The film on the tracker")} href={it.trackerUrl}>
                          <SiteIcon url={it.trackerUrl} />
                        </IconAction>
                      )}
                      <ActionSeparator />
                      <IconAction label={t("Remove from the plan")} danger onClick={() => setRemoving(it)}>
                        <Trash2 />
                      </IconAction>
                    </div>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </TableCard>
      )}

      {best && (
        <p className="text-muted-foreground text-xs">
          {t("Every film still to do is searched on Prowlarr when you add it and then every")} {best.recheck}{t(", with the daily max resolution search;")}{" "}
          {best.running
            ? t("searching: {done} of {total} films.", { done: best.done, total: best.total })
            : best.lastRunAt
              ? t("last search {when}: {result}.", { when: formatRelative(best.lastRunAt), result: best.lastResult })
              : t("no search yet.")}{" "}
          {t("Films not out yet are searched when they come out.")}
        </p>
      )}

      <AddPlanDialog open={adding} onOpenChange={setAdding} />
      <NoteDialog item={editing} onClose={() => setEditing(null)} />
      <VersionDialog item={versionOf} onClose={() => setVersionOf(null)} />
      <PlanDiscsDialog item={all.find((it) => it.id === discsOf) ?? null} onClose={() => setDiscsOf(null)} />
      <LoadTorrentDialog
        action={torrentAction?.kind === "load" ? torrentAction : null}
        onClose={() => setTorrentAction(null)}
      />
      <SendTorrentsDialog
        action={torrentAction?.kind === "send" ? torrentAction : null}
        onClose={() => setTorrentAction(null)}
      />
      <TorrentLabelDialog
        action={torrentAction?.kind === "label" ? torrentAction : null}
        onClose={() => setTorrentAction(null)}
      />
      <TorrentSheet torrent={openTorrent} onClose={() => setOpenHash(null)} onResolve={onResolve} />
      <AlertDialog open={removing !== null} onOpenChange={(o) => !o && setRemoving(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{t("Remove \"")}{removing?.title}{t("\" from the plan?")}</AlertDialogTitle>
            <AlertDialogDescription>
              {t("If you just want to remember you won't do it, mark it as \"Dropped\": it stays in the plan and is no longer searched.")}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{t("Cancel")}</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive hover:bg-destructive/90 text-white"
              onClick={() => removing && remove.mutate(removing.id)}
            >
              {t("Remove")}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}

/** The best release found with Prowlarr for a film of the plan, or why there is none yet. */
function PlanBest({ it, searchEnabled }: { it: PlanItem; searchEnabled: boolean }) {
  const b = it.best
  if (it.searching)
    return (
      <span className="text-muted-foreground inline-flex items-center gap-1 text-xs">
        <Loader2 className="size-3 animate-spin" /> {t("Searching…")}
      </span>
    )
  if (!b) {
    if (!it.released)
      return (
        <Badge variant="outline" className="text-muted-foreground">
          <CalendarClock /> {it.releaseDate ? t("Out on {value}", { value: day(it.releaseDate) }) : t("Release date unknown")}
        </Badge>
      )
    return <span className="text-muted-foreground text-xs">{searchEnabled ? t("To search") : "—"}</span>
  }
  const mine = grade(b.mine, b.mineType)
  if (b.checkedAt && !b.resolution)
    return (
      <Tooltip>
        <TooltipTrigger asChild>
          <Badge variant="outline" className="text-muted-foreground border-dashed">
            <SearchX /> {t("Not found")}
          </Badge>
        </TooltipTrigger>
        <TooltipContent>
          
          {t("Prowlarr found no release of this film with a known resolution (searched {formatRelative})", { formatRelative: formatRelative(b.checkedAt) })}
        </TooltipContent>
      </Tooltip>
    )
  const found = grade(b.resolution, b.type)
  const badge = (
    <Badge
      variant="outline"
      className={cn(
        b.better ? "border-amber-500/40 bg-amber-500/10 text-amber-700 dark:text-amber-300" : "text-muted-foreground",
      )}
    >
      {b.better ? <CircleArrowUp /> : <CircleCheck />} {found || mine}
    </Badge>
  )
  return (
    <div className="grid gap-0.5">
      <Tooltip>
        <TooltipTrigger asChild>
          {b.url ? (
            <a href={b.url} target="_blank" rel="noreferrer" className="w-fit">
              {badge}
            </a>
          ) : (
            <span className="w-fit">{badge}</span>
          )}
        </TooltipTrigger>
        <TooltipContent className="max-w-sm break-all">
          {b.name ? `${b.name}${b.indexer ? ` (${b.indexer})` : ""}` : t("You already have it in {mine}: no need to search", { mine })}
          {b.checkedAt && ` · searched ${formatRelative(b.checkedAt)}`}
        </TooltipContent>
      </Tooltip>
      {mine && (
        <span className="text-muted-foreground text-xs">{b.better ? t("yours: {mine}", { mine }) : t("you have the best")}</span>
      )}
    </div>
  )
}

/**
 * What is already on the tracker, under the title: your uploads and those of others, only when there are some. Amber
 * when others have the version you would release (type and resolution of the best found).
 */
function TrackerHint({ it }: { it: PlanItem }) {
  if (it.uploads.length === 0 && it.others.length === 0) return null
  const b = it.best
  const target = b?.resolution ? grade(b.resolution, b.type) : ""
  const same = (q: string) => !!target && (q === target || q.startsWith(`${target} `))
  const other = it.others.find((r) => same(r.quality)) ?? it.others[0]
  const clash = !!other && same(other.quality)
  return (
    <div className="mt-0.5 grid gap-0.5 text-xs">
      {it.uploads.length > 0 && (
        <Tooltip>
          <TooltipTrigger asChild>
            <a
              href={it.uploads[0].url || it.trackerUrl || undefined}
              target="_blank"
              rel="noreferrer"
              className="text-muted-foreground inline-flex min-w-0 items-start gap-1 hover:underline"
            >
              <CircleCheck className="mt-0.5 size-3 shrink-0 text-emerald-600 dark:text-emerald-400" />
              <span>{t("Yours on the tracker:")} {it.uploads.map((u) => u.quality || "?").join(", ")}</span>
            </a>
          </TooltipTrigger>
          <TooltipContent className="max-w-sm break-all">
            {it.uploads.map((u) => (
              <div key={u.id}>{u.name}</div>
            ))}
          </TooltipContent>
        </Tooltip>
      )}
      {other && (
        <Tooltip>
          <TooltipTrigger asChild>
            <a
              href={it.trackerUrl || other.url || undefined}
              target="_blank"
              rel="noreferrer"
              className={cn(
                "inline-flex min-w-0 items-start gap-1 hover:underline",
                clash ? "text-amber-700 dark:text-amber-300" : "text-muted-foreground",
              )}
            >
              {clash && <TriangleAlert className="mt-0.5 size-3 shrink-0" />}
              <span>
                {/* With a clash the version you would release is enough: the whole quality is in the tooltip. */}
                {clash ? t("Already on the tracker: {target}", { target }) : t("On the tracker: {quality}", { quality: other.quality || "?" })}
                {it.others.length > 1 && ` +${it.others.length - 1}`}
              </span>
            </a>
          </TooltipTrigger>
          <TooltipContent className="max-w-sm break-all">
            {clash && <div className="mb-1">{t("Others already uploaded the version you would release ({target}).", { target })}</div>}
            {it.others.map((r) => (
              <div key={r.id}>
                {r.quality || "?"} · {r.name}
              </div>
            ))}
          </TooltipContent>
        </Tooltip>
      )}
    </div>
  )
}

/** Looks a film up on TMDB by id, link or IMDb id, then adds it to the plan. */
function AddPlanDialog({ open, onOpenChange }: { open: boolean; onOpenChange: (o: boolean) => void }) {
  const [q, setQ] = useState("")
  const [note, setNote] = useState("")
  const [found, setFound] = useState<PlanLookup | null>(null)
  const [looking, setLooking] = useState(false)
  const add = useAction((args: { q: string; note: string }) => api.addPlan(args.q, args.note), t("Film added to the plan"))

  const reset = () => {
    setQ("")
    setNote("")
    setFound(null)
  }
  const lookup = async () => {
    if (!q.trim()) return
    setLooking(true)
    try {
      setFound(await api.lookupPlan(q))
    } catch (err) {
      setFound(null)
      toast.error((err as Error).message)
    } finally {
      setLooking(false)
    }
  }

  return (
    <Dialog
      open={open}
      onOpenChange={(o) => {
        if (!o) reset()
        onOpenChange(o)
      }}
    >
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{t("Add a film to the plan")}</DialogTitle>
          <DialogDescription>
            {t("The film's TMDB id (603), its themoviedb.org link or its IMDb id (tt0133093).")}
          </DialogDescription>
        </DialogHeader>
        <form
          className="flex gap-2"
          onSubmit={(e) => {
            e.preventDefault()
            lookup()
          }}
        >
          <Input
            value={q}
            onChange={(e) => {
              setQ(e.target.value)
              setFound(null)
            }}
            placeholder={t("https://www.themoviedb.org/movie/603-the-matrix")}
            autoFocus
          />
          <Button type="submit" variant="outline" disabled={looking || !q.trim()}>
            {looking ? <Loader2 className="animate-spin" /> : <Search />} {t("Search")}
          </Button>
        </form>
        {found && (
          <div className="grid gap-3">
            <div className="flex items-center gap-3 rounded-lg border p-3">
              {found.movie.posterPath ? (
                <img
                  src={posterUrl(found.movie.posterPath)}
                  alt=""
                  className="h-20 w-14 shrink-0 rounded object-cover"
                />
              ) : (
                <div className="bg-muted h-20 w-14 shrink-0 rounded" />
              )}
              <div className="min-w-0">
                <a
                  href={tmdbUrl(found.movie.tmdbId)}
                  target="_blank"
                  rel="noreferrer"
                  className="font-medium hover:underline"
                >
                  {found.movie.title}
                </a>
                <div className="text-muted-foreground text-sm">
                  {[
                    found.movie.originalTitle !== found.movie.title && found.movie.originalTitle,
                    found.movie.releaseDate ? day(found.movie.releaseDate) : t("release date unknown"),
                  ]
                    .filter(Boolean)
                    .join(" · ")}
                </div>
                {found.inPlan > 0 && (
                  <Badge variant="info" className="mt-1">
                    {t("Already in the plan")}
                  </Badge>
                )}
              </div>
            </div>
            {found.inPlan === 0 && (
              <div className="grid gap-1.5">
                <Label htmlFor="plan-note">{t("Note")}</Label>
                <Textarea
                  id="plan-note"
                  value={note}
                  onChange={(e) => setNote(e.target.value)}
                  placeholder={t("Optional: where to get audio, subtitles…")}
                  rows={2}
                />
              </div>
            )}
          </div>
        )}
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            {t("Close")}
          </Button>
          <Button
            disabled={!found || found.inPlan > 0 || add.isPending}
            onClick={() =>
              found &&
              add.mutate(
                { q: String(found.movie.tmdbId), note },
                {
                  onSuccess: () => {
                    reset()
                    onOpenChange(false)
                  },
                },
              )
            }
          >
            <Plus /> {t("Add to the plan")}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

/**
 * The film's version (Extended, Director's Cut…) under its title, sent to Wayfinderr
 * with its .torrent files and its merge plan; or what its torrents say, only offered.
 */
function PlanVersion({ it, onEdit }: { it: PlanItem; onEdit: () => void }) {
  if (it.version !== null) {
    return (
      <button type="button" onClick={onEdit} className="mt-0.5 flex" title={t("The version Wayfinderr writes in the release name")}>
        <Badge variant="secondary" className="gap-1">
          <Clapperboard /> {versionLabel(it.version)}
        </Badge>
      </button>
    )
  }
  if (!it.suggestedVersion) return null
  return (
    <button
      type="button"
      onClick={onEdit}
      className="text-muted-foreground hover:text-foreground mt-0.5 flex items-center gap-1 text-xs"
      title={t("Only a suggestion: choose it to send it to Wayfinderr")}
    >
      <Lightbulb className="size-3" /> {it.suggestedVersion}?
    </button>
  )
}

const UNSET = "__unset"
const NONE = "__none"
const OTHER = "__other"

/** The select's value for a version: one of the list, none, other (free text) or not chosen. */
const choiceOf = (v: string | null) => (v === null ? UNSET : v === "" ? NONE : VERSIONS.includes(v) ? v : OTHER)

function VersionDialog({ item, onClose }: { item: PlanItem | null; onClose: () => void }) {
  const [choice, setChoice] = useState(UNSET)
  const [custom, setCustom] = useState("")
  const [prev, setPrev] = useState<PlanItem | null>(null)
  if (item !== prev) {
    setPrev(item)
    setChoice(choiceOf(item?.version ?? null))
    setCustom(item?.version && choiceOf(item.version) === OTHER ? item.version : "")
  }
  const save = useAction(
    (args: { id: number; version: string | null }) => api.updatePlan(args.id, { version: args.version }),
    t("Version saved"),
  )
  const version = choice === UNSET ? null : choice === NONE ? "" : choice === OTHER ? custom.trim() : choice
  const suggestion = item?.suggestedVersion && choice === UNSET ? item.suggestedVersion : ""
  return (
    <Dialog open={item !== null} onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>{t("Version ·")} {item?.title}</DialogTitle>
          <DialogDescription>
            {t("Written by Wayfinderr in the release name (Film.2010.EXTENDED…): sent with the .torrent files of the film and with its merge pair, and sent again when you change it.")}
          </DialogDescription>
        </DialogHeader>
        <div className="space-y-2">
          <Label htmlFor="plan-version">{t("Version")}</Label>
          <Select value={choice} onValueChange={setChoice}>
            <SelectTrigger id="plan-version" className="w-full">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value={UNSET}>{t("Not chosen")}</SelectItem>
              <SelectItem value={NONE}>{t("None (standard version)")}</SelectItem>
              {VERSIONS.map((v) => (
                <SelectItem key={v} value={v}>
                  {v}
                </SelectItem>
              ))}
              <SelectItem value={OTHER}>{t("Other…")}</SelectItem>
            </SelectContent>
          </Select>
          {choice === OTHER && (
            <Input
              value={custom}
              onChange={(e) => setCustom(e.target.value.slice(0, MAX_VERSION))}
              placeholder={t("Version")}
              autoFocus
            />
          )}
          {suggestion && (
            <button
              type="button"
              onClick={() => setChoice(choiceOf(suggestion))}
              className="text-muted-foreground hover:bg-accent flex w-full items-center gap-2 rounded-md border border-dashed px-3 py-2 text-left text-sm"
            >
              <Lightbulb className="size-4 shrink-0" />
              <span>
                {t("Its torrents say")} <span className="text-foreground font-medium">{suggestion}</span>{t(": use it")}
              </span>
            </button>
          )}
          <p className="text-muted-foreground text-xs">
            {t("If Wayfinderr has another version for the same file (chosen on the rip), it asks you to choose before the rename. Theatrical: Wayfinderr asks each time whether to write it in the name.")}
          </p>
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={onClose}>
            {t("Cancel")}
          </Button>
          <Button
            disabled={save.isPending || (choice === OTHER && !custom.trim())}
            onClick={() => item && save.mutate({ id: item.id, version }, { onSuccess: onClose })}
          >
            {t("Save")}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

function NoteDialog({ item, onClose }: { item: PlanItem | null; onClose: () => void }) {
  const [note, setNote] = useState("")
  const [prev, setPrev] = useState<PlanItem | null>(null)
  if (item !== prev) {
    setPrev(item)
    setNote(item?.note ?? "")
  }
  const save = useAction(
    (args: { id: number; note: string }) => api.updatePlan(args.id, { note: args.note }),
    t("Note saved"),
  )
  return (
    <Dialog open={item !== null} onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{t("Note ·")} {item?.title}</DialogTitle>
          <DialogDescription>{t("What you need to make this release.")}</DialogDescription>
        </DialogHeader>
        <Textarea value={note} onChange={(e) => setNote(e.target.value)} rows={4} autoFocus />
        <DialogFooter>
          <Button variant="outline" onClick={onClose}>
            {t("Cancel")}
          </Button>
          <Button
            disabled={save.isPending}
            onClick={() => item && save.mutate({ id: item.id, note }, { onSuccess: onClose })}
          >
            {t("Save")}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

/** The status of a film in the plan, as a small badge (for the pages that link to it). */
export function PlanStatusBadge({ status }: { status: PlanStatus }) {
  const s = statusOf(status)
  return (
    <Badge variant="outline" className="gap-1">
      <s.icon className={s.tone} /> {t("In the plan ·")} {s.label}
    </Badge>
  )
}
