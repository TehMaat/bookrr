import { useState } from "react"
import {
  ChevronRight,
  CircleCheck,
  Download,
  FileDown,
  FileUp,
  GitMerge,
  ListPlus,
  ListTree,
  Loader2,
  MoreHorizontal,
  RefreshCw,
  RotateCcw,
  Send,
  Tag,
  Trash2,
  TriangleAlert,
  Upload,
  X,
} from "lucide-react"
import { toast } from "sonner"

import { WayfinderrIcon } from "@/components/brand-icons"
import { ConfirmDialog } from "@/components/confirm-dialog"
import { IconAction, partActions } from "@/components/icon-action"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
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
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip"
import {
  api,
  type PlanItem,
  type PlanMerge,
  type PlanSendInput,
  type PlanSendResult,
  type PlanSource,
  type PlanTorrent,
} from "@/lib/api"
import { formatBytes, formatRelative, formatState, isErrorState } from "@/lib/format"
import { useAction, useClients, useRefreshAll, useSettings } from "@/lib/queries"
import { cn } from "@/lib/utils"
import { t } from "@/lib/i18n"

/** How many .torrent files a film takes: two for a release merged from two sources. */
export const MAX_PLAN_TORRENTS = 2

/** Complete on a client. */
export const torrentComplete = (item: PlanTorrent) => item.downloads.some((d) => d.progress >= 1)

/** What the user asked to do with the .torrent files of a film. */
export type TorrentAction =
  | { kind: "load"; item: PlanItem; position?: number }
  | { kind: "send"; item: PlanItem; positions?: number[] }
  | { kind: "label"; item: PlanItem; torrent: PlanTorrent }

/** Toasts how sending went. */
function toastSent(r: PlanSendResult) {
  const failed = r.results.filter((x) => !x.ok)
  const lines = r.results.map(
    (x) => `${x.name}: ${x.ok ? (x.already ? t("already there") : t("added")) : t("failed ({error})", { error: x.error })}`,
  )
  const m = r.merge
  if (m?.planId && (m.status === "WAITING" || m.status === "PAIRED" || m.status === "ERROR"))
    lines.push(t("pair planned on the Wayfinderr of {clientName}", { clientName: m.clientName }))
  else if (m?.error) {
    lines.push(t("pair not planned on Wayfinderr: {error}", { error: m.error }))
    toast.warning(t("Sent to {client}", { client: r.client }), { description: lines.join(" · ") })
    return
  }
  if (failed.length > 0) toast.warning(t("Sent to {client}, with errors", { client: r.client }), { description: lines.join(" · ") })
  else toast.success(t("Sent to {client}", { client: r.client }), { description: lines.join(" · ") })
}

/**
 * The .torrent files of a film of the plan and how their download goes, with the button to load one or to send them
 * to a client.
 */
export function PlanTorrents({
  it,
  onAction,
  onOpenTorrent,
}: {
  it: PlanItem
  onAction: (a: TorrentAction) => void
  onOpenTorrent: (hash: string) => void
}) {
  const settings = useSettings()
  const clients = useClients()
  const refresh = useRefreshAll()
  const defaultClient = (clients.data ?? []).find((c) => c.id === settings.data?.planClientId && c.enabled)
  const [sending, setSending] = useState(false)
  // The torrent and the pair waiting for the confirmation of their removal.
  const [removing, setRemoving] = useState<PlanTorrent | null>(null)
  const [removingPair, setRemovingPair] = useState(false)
  const remove = useAction(
    ({ position }: { position: number }) => api.deletePlanTorrent(it.id, position),
    t(".torrent removed from the film"),
  )
  const toWayfinderr = useAction(
    ({ position }: { position: number }) => api.sendPlanTorrentToWayfinderr(it.id, position),
    t(".torrent sent to Wayfinderr"),
  )
  const planMerge = useAction(() => api.planMerge(it.id), t("Pair planned on Wayfinderr"))
  const removeMerge = useAction(() => api.removeMerge(it.id), t("Pair removed from Wayfinderr"))
  const pairAgain = useAction(() => api.pairMergeAgain(it.id), t("Pair created again on Wayfinderr"))
  // Clients that hand their downloads over to a Wayfinderr.
  const withWayfinderr = (clients.data ?? []).some((c) => c.enabled && c.wayfinderrUrl)

  /** Sends to the default client without asking, else asks which one. */
  const send = async (positions?: number[]) => {
    if (!defaultClient) {
      onAction({ kind: "send", item: it, positions })
      return
    }
    setSending(true)
    try {
      toastSent(await api.sendPlanTorrents(it.id, { positions }))
    } catch (err) {
      toast.error((err as Error).message)
    } finally {
      setSending(false)
      refresh()
    }
  }

  if (it.torrents.length === 0)
    return (
      <Button variant="outline" size="sm" onClick={() => onAction({ kind: "load", item: it })}>
        <Upload /> {t("Load .torrent")}
      </Button>
    )

  // The torrents on no client yet: "Download" sends them.
  const unsent = it.torrents.filter((item) => item.downloads.length === 0 && (!item.sentAt || item.gone))
  const merge = it.torrents.length > 1
  const done = it.torrents.filter(torrentComplete).length

  return (
    <div className="grid max-w-sm min-w-[240px] gap-3">
      {merge && (
        <div className="text-muted-foreground flex min-h-6 flex-wrap items-center gap-x-2 gap-y-1 text-xs">
          <span className="inline-flex items-center gap-1">
            <GitMerge className="size-3.5" />
            {t("Merge")}
            {done > 0 && done < it.torrents.length && ` · ${t("{done} of {total} downloaded", { done, total: it.torrents.length })}`}
          </span>
          <MergeState m={it.merge} />
          {withWayfinderr && it.merge?.status === "ERROR" && (
            <Button
              variant="outline"
              size="sm"
              className="h-6 gap-1 px-2 text-xs"
              disabled={pairAgain.isPending}
              onClick={() => pairAgain.mutate(undefined)}
            >
              {pairAgain.isPending ? <Loader2 className="animate-spin" /> : <RotateCcw />} {t("Retry")}
            </Button>
          )}
          {withWayfinderr && (
            <div className={cn("ml-auto", partActions)}>
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    className="text-muted-foreground hover:text-foreground size-6"
                    aria-label={t("The pair on Wayfinderr")}
                  >
                    <MoreHorizontal />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuItem disabled={planMerge.isPending} onSelect={() => planMerge.mutate(undefined)}>
                    <WayfinderrIcon />
                    {mergeOpen(it.merge) ? t("Plan the pair again on Wayfinderr") : t("Plan the pair on Wayfinderr")}
                  </DropdownMenuItem>
                  {it.merge && (mergeOpen(it.merge) || (!it.merge.planId && it.merge.status === "")) && (
                    <>
                      <DropdownMenuSeparator />
                      <DropdownMenuItem variant="destructive" onSelect={() => setRemovingPair(true)}>
                        <Trash2 /> {t("Remove the pair from Wayfinderr")}
                      </DropdownMenuItem>
                    </>
                  )}
                </DropdownMenuContent>
              </DropdownMenu>
            </div>
          )}
        </div>
      )}
      {it.torrents.map((item) => (
        <div key={item.position} className="grid gap-1">
          {/* The label, the name, and the actions, in sight only on the row; below how the download goes. */}
          <div className="flex min-h-6 min-w-0 items-center gap-2">
            {item.label && (
              <Badge variant="secondary" className="max-w-24 shrink-0 truncate">
                {item.label}
              </Badge>
            )}
            <Tooltip>
              <TooltipTrigger asChild>
                <span className="min-w-0 flex-1 truncate text-xs font-medium">{item.name}</span>
              </TooltipTrigger>
              <TooltipContent className="max-w-sm break-all">
                {item.name} · {formatBytes(item.size)}
                <br />
                <span className="font-mono">{item.hash}</span>
              </TooltipContent>
            </Tooltip>
            <div className={cn("flex shrink-0 items-center", partActions)}>
              {item.downloads.length > 0 && (
                <IconAction small label={t("Details in Torrents")} onClick={() => onOpenTorrent(item.hash)}>
                  <ListTree />
                </IconAction>
              )}
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    className="text-muted-foreground hover:text-foreground size-6 [&_svg:not([class*='size-'])]:size-3.5"
                    aria-label={t("More actions on the .torrent")}
                  >
                    <MoreHorizontal />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuItem onSelect={() => onAction({ kind: "send", item: it, positions: [item.position] })}>
                    <Send /> {item.downloads.length > 0 ? t("Send to another client…") : t("Send to a client…")}
                  </DropdownMenuItem>
                  <DropdownMenuItem onSelect={() => onAction({ kind: "label", item: it, torrent: item })}>
                    <Tag /> {t("Label")}
                  </DropdownMenuItem>
                  <DropdownMenuItem onSelect={() => onAction({ kind: "load", item: it, position: item.position })}>
                    <RefreshCw /> {t("Replace .torrent")}
                  </DropdownMenuItem>
                  <DropdownMenuItem asChild>
                    <a href={api.planTorrentFileUrl(it.id, item.position)} download>
                      <FileDown /> {item.dropped ? t("Save the .torrent file (from Wayfinderr)") : t("Save the .torrent file")}
                    </a>
                  </DropdownMenuItem>
                  {withWayfinderr && (
                    <DropdownMenuItem
                      disabled={toWayfinderr.isPending}
                      onSelect={() => toWayfinderr.mutate({ position: item.position })}
                    >
                      <WayfinderrIcon /> {item.wayfinderrAt ? t("Send to Wayfinderr again") : t("Send to Wayfinderr")}
                    </DropdownMenuItem>
                  )}
                  <DropdownMenuSeparator />
                  <DropdownMenuItem variant="destructive" onSelect={() => setRemoving(item)}>
                    <Trash2 /> {t("Remove from the film")}
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </div>
          </div>
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
            <TorrentProgress item={item} />
            <WayfinderrState
              item={item}
              retrying={toWayfinderr.isPending}
              onRetry={withWayfinderr ? () => toWayfinderr.mutate({ position: item.position }) : undefined}
            />
          </div>
        </div>
      ))}
      <div className="flex flex-wrap items-center gap-1">
        {unsent.length > 0 && (
          <Button
            size="sm"
            disabled={sending}
            onClick={() => send(unsent.length === it.torrents.length ? undefined : unsent.map((item) => item.position))}
          >
            {sending ? <Loader2 className="animate-spin" /> : <Download />}
            {t("Download")}{defaultClient ? ` on ${defaultClient.name}` : ""}
          </Button>
        )}
        {it.torrents.length < MAX_PLAN_TORRENTS && (
          <Button variant="outline" size="sm" onClick={() => onAction({ kind: "load", item: it })}>
            <FileUp /> {t("Second .torrent (merge)")}
          </Button>
        )}
      </div>
      <ConfirmDialog
        title={removing ? t("Remove this .torrent from \"{title}\"?", { title: it.title }) : null}
        description={
          <>
            <span className="break-all">{removing?.name}</span>
            <br />
            {t("The loaded file is deleted from bookrr. The download on the client is not touched.")}
          </>
        }
        onConfirm={() => removing && remove.mutate({ position: removing.position })}
        onClose={() => setRemoving(null)}
      />
      <ConfirmDialog
        title={removingPair ? t("Remove the pair of \"{title}\" from Wayfinderr?", { title: it.title }) : null}
        description={t("The two .torrent files stay on the film; plan the pair again with the Wayfinderr icon.")}
        onConfirm={() => removeMerge.mutate(undefined)}
        onClose={() => setRemovingPair(false)}
      />
    </div>
  )
}

/** The pair is planned on Wayfinderr and still open there (waiting for its files, or in error). */
const mergeOpen = (m: PlanMerge | null) => !!m?.planId && (m.status === "WAITING" || m.status === "ERROR")

/** The pair of the two torrents of a merge on Wayfinderr: planned, paired, in error, removed, or why it is not planned. */
function MergeState({ m }: { m: PlanMerge | null }) {
  if (!m) return null
  const via = m.clientName ? t("the Wayfinderr of {clientName}", { clientName: m.clientName }) : t("Wayfinderr")
  const state = (() => {
    switch (m.status) {
      case "WAITING":
        return {
          text: t("Pair planned on Wayfinderr"),
          tone: "muted",
          tip: m.plannedAt
            ? t("Planned on {via} {when}: it holds each file as it arrives, and pairs and analyzes the two once both are there.", { via, when: formatRelative(m.plannedAt) })
            : t("Planned on {via}: it holds each file as it arrives, and pairs and analyzes the two once both are there.", { via }),
        }
      case "PAIRED":
        return {
          text: t("Paired on Wayfinderr"),
          tone: "ok",
          tip: t("Both files arrived: {via} created the pair and analyzes it. The merge waits for your confirmation there.", { via }),
        }
      case "ERROR":
        return {
          text: t("Pair in error on Wayfinderr"),
          tone: "error",
          tip: m.message
            ? t("Both files arrived, but {via} could not create the pair: {message}. Retry once fixed.", { via, message: m.message })
            : t("Both files arrived, but {via} could not create the pair. Retry once fixed.", { via }),
        }
      case "GONE":
        return {
          text: t("Pair no longer on Wayfinderr"),
          tone: "muted",
          tip: t("{via} no longer has the planned pair (removed there). Plan it again with the Wayfinderr icon if needed.", { via }),
        }
      case "REMOVED":
        return {
          text: t("Pair removed from Wayfinderr"),
          tone: "muted",
          tip: t("Not planned again by itself: plan it again with the Wayfinderr icon, or load other .torrent files."),
        }
      default:
        return m.error
          ? { text: t("Pair not planned on Wayfinderr"), tone: "error", tip: t("{error}. Tried again at the next sync.", { error: m.error }) }
          : null
    }
  })()
  if (!state) return null
  const tip = m.error && m.status !== "" ? t("{tip} Last check failed: {error}.", { tip: state.tip, error: m.error }) : state.tip
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <span
          className={cn(
            "inline-flex items-center gap-1 text-xs",
            state.tone === "muted" && "text-muted-foreground",
            state.tone === "ok" && "text-emerald-700 dark:text-emerald-300",
            state.tone === "error" && "text-destructive",
          )}
        >
          {state.tone === "error" ? (
            <TriangleAlert className="size-3" />
          ) : state.tone === "ok" ? (
            <CircleCheck className="size-3" />
          ) : (
            <WayfinderrIcon className="size-3" />
          )}
          {state.text}
          {m.error && m.status !== "" && <TriangleAlert className="text-destructive size-3" />}
        </span>
      </TooltipTrigger>
      <TooltipContent className="max-w-xs break-words">{tip}</TooltipContent>
    </Tooltip>
  )
}

/** The .torrent on Wayfinderr: sent as the source .torrent of the film, dropped here once released, or why sending failed. */
function WayfinderrState({
  item,
  onRetry,
  retrying,
}: {
  item: PlanTorrent
  /** Sends it again now, when sending failed. */
  onRetry?: () => void
  retrying?: boolean
}) {
  if (item.wayfinderrAt)
    return (
      <Tooltip>
        <TooltipTrigger asChild>
          <span className="text-muted-foreground inline-flex items-center gap-1 text-xs">
            <WayfinderrIcon className="size-3" />
            {item.dropped ? t("On Wayfinderr only") : t("On Wayfinderr")}
          </span>
        </TooltipTrigger>
        <TooltipContent className="max-w-xs">
          {t("Sent to the Wayfinderr of")} {item.wayfinderrClientName || t("a removed client")} {formatRelative(item.wayfinderrAt)}{t(": it goes into the upload once the rip is done.")}{" "}
          {item.dropped
            ? t("The film is released, so bookrr dropped its copy: saving or sending it takes it from Wayfinderr.")
            : t("bookrr drops its copy once the film is released.")}
        </TooltipContent>
      </Tooltip>
    )
  if (item.wayfinderrError)
    return (
      <div className="flex flex-wrap items-center gap-2">
        <Tooltip>
          <TooltipTrigger asChild>
            <span className="text-destructive inline-flex items-center gap-1 text-xs">
              <TriangleAlert className="size-3" /> {t("Not sent to Wayfinderr yet")}
            </span>
          </TooltipTrigger>
          <TooltipContent className="max-w-xs break-words">{t("{wayfinderrError}. Tried again at the next sync.", { wayfinderrError: item.wayfinderrError })}</TooltipContent>
        </Tooltip>
        {onRetry && (
          <Button variant="outline" size="sm" className="h-6 gap-1 px-2 text-xs" disabled={retrying} onClick={onRetry}>
            {retrying ? <Loader2 className="animate-spin" /> : <RotateCcw />} {t("Retry")}
          </Button>
        )}
      </div>
    )
  return null
}

/** Where a .torrent of the plan is: progress on each client, sent and waiting, gone, or never sent. */
function TorrentProgress({ item }: { item: PlanTorrent }) {
  if (item.downloads.length > 0)
    return (
      <div className="grid w-full gap-1">
        {item.downloads.map((d) => {
          const complete = d.progress >= 1
          const failed = isErrorState(d.state)
          const pct = Math.floor(d.progress * 1000) / 10
          return (
            <Tooltip key={d.clientId}>
              <TooltipTrigger asChild>
                <div className="grid gap-1">
                  <div className="bg-muted h-1 overflow-hidden rounded-full">
                    <div
                      className={cn(
                        "h-full rounded-full transition-[width]",
                        complete ? "bg-emerald-500" : failed ? "bg-destructive" : "bg-sky-500",
                      )}
                      style={{ width: `${Math.min(100, d.progress * 100)}%` }}
                    />
                  </div>
                  <div className="flex items-center justify-between gap-2 text-xs">
                    <span
                      className={cn(
                        "inline-flex items-center gap-1",
                        complete && "text-emerald-700 dark:text-emerald-300",
                        failed && "text-destructive",
                      )}
                    >
                      {complete ? (
                        <CircleCheck className="size-3" />
                      ) : failed ? (
                        <TriangleAlert className="size-3" />
                      ) : null}
                      {complete ? t("Downloaded") : formatState(d.state)}
                    </span>
                    <span className="text-muted-foreground tabular-nums">
                      {d.clientName} · {pct}%
                    </span>
                  </div>
                </div>
              </TooltipTrigger>
              <TooltipContent>
                
                {t("{formatState} on {clientName}, read {formatRelative}", { formatState: formatState(d.state), clientName: d.clientName, formatRelative: formatRelative(d.seenAt) })}
              </TooltipContent>
            </Tooltip>
          )
        })}
      </div>
    )
  if (item.gone)
    return (
      <span className="text-destructive inline-flex items-center gap-1 text-xs">
        <TriangleAlert className="size-3" /> {t("No longer on")} {item.sentClientName || t("the client")}
      </span>
    )
  if (item.sentAt)
    return (
      <span className="text-muted-foreground inline-flex items-center gap-1 text-xs">
        <Loader2 className="size-3 animate-spin" /> {t("Sent to")} {item.sentClientName || t("the client")}{t(", waiting for it to be read")}
      </span>
    )
  return <span className="text-muted-foreground text-xs">{t("Not sent yet · {formatBytes}", { formatBytes: formatBytes(item.size) })}</span>
}

/** The .torrent file of a film and its label, in a form: id-file and id-label are the ids of the two fields. */
function TorrentFileFields({
  id,
  label,
  onFile,
  onLabel,
  placeholder,
  autoFocus,
}: {
  id: string
  label: string
  onFile: (f: File | null) => void
  onLabel: (l: string) => void
  placeholder: string
  autoFocus?: boolean
}) {
  return (
    <>
      <div className="grid gap-1.5">
        <Label htmlFor={`${id}-file`}>{t(".torrent file")}</Label>
        <Input
          id={`${id}-file`}
          type="file"
          accept=".torrent,application/x-bittorrent"
          onChange={(e) => onFile(e.target.files?.[0] ?? null)}
          autoFocus={autoFocus}
        />
      </div>
      <div className="grid gap-1.5">
        <Label htmlFor={`${id}-label`}>{t("Label")}</Label>
        <Input
          id={`${id}-label`}
          value={label}
          maxLength={100}
          onChange={(e) => onLabel(e.target.value)}
          placeholder={placeholder}
        />
        <p className="text-muted-foreground text-xs">{t("What to take from it, to remember it when merging.")}</p>
      </div>
    </>
  )
}

/** A .torrent chosen in a form, with its label. */
type TorrentPick = { file: File | null; label: string }

const noPick: TorrentPick = { file: null, label: "" }

/** The same file chosen twice: the server would refuse the second anyway. */
const sameFile = (a: File, b: File) => a.name === b.name && a.size === b.size && a.lastModified === b.lastModified

/**
 * Adds a film to the plan with the .torrent file of its source, or the two of a merge: the film first, then the
 * files one after the other, so the first one chosen is always the first of the film. A file refused leaves the
 * film in the plan with what was loaded, and the toast says which one.
 */
export function AddWithTorrentsDialog({
  open,
  tmdbId,
  title,
  source,
  onClose,
}: {
  open: boolean
  tmdbId: number
  title: string
  source: PlanSource
  onClose: () => void
}) {
  const [first, setFirst] = useState<TorrentPick>(noPick)
  const [second, setSecond] = useState<TorrentPick | null>(null)
  const [prevOpen, setPrevOpen] = useState(open)
  if (open !== prevOpen) {
    setPrevOpen(open)
    setFirst(noPick)
    setSecond(null)
  }
  const add = useAction(async (picks: { file: File; label: string }[]) => {
    const e = await api.addPlan(String(tmdbId), "", source)
    for (const [i, p] of picks.entries()) {
      try {
        await api.uploadPlanTorrent(e.id, p.file, p.label)
      } catch (err) {
        const what = picks.length === 1 ? t("its .torrent") : i === 0 ? t("its .torrent files") : t("its second .torrent")
        toast.warning(t("Film added to the plan, but not {what}", { what }), { description: (err as Error).message })
        return
      }
    }
    toast.success(
      picks.length > 1 ? t("Film added to the plan with its two .torrent files (merge)") : t("Film added to the plan with its .torrent"),
    )
  })
  const same = !!first.file && !!second?.file && sameFile(first.file, second.file)
  const ready = !!first.file && (!second || (!!second.file && !same))
  return (
    <Dialog open={open} onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{t("Add to the release plan · {title}", { title })}</DialogTitle>
          <DialogDescription>
            {t("bookrr keeps the .torrent: from the plan you can send it to a client to download it, also more than once.")}
          </DialogDescription>
        </DialogHeader>
        <form
          id="add-with-torrents"
          className="grid gap-4"
          onSubmit={(e) => {
            e.preventDefault()
            if (!ready) return
            const picks = [first, ...(second ? [second] : [])].map((p) => ({ file: p.file!, label: p.label }))
            add.mutate(picks, { onSuccess: onClose })
          }}
        >
          <TorrentFileFields
            id="add-torrent"
            label={first.label}
            onFile={(file) => setFirst((p) => ({ ...p, file }))}
            onLabel={(label) => setFirst((p) => ({ ...p, label }))}
            placeholder={second ? "Optional: e.g. video" : t("Optional")}
            autoFocus
          />
          {second ? (
            <div className="grid gap-4 border-t pt-4">
              <div className="flex items-start justify-between gap-2">
                <div className="grid gap-1">
                  <p className="flex items-center gap-1.5 text-sm font-medium">
                    <GitMerge className="size-3.5" /> {t("Second .torrent (merge)")}
                  </p>
                  <p className="text-muted-foreground text-xs">
                    {t("For a release merged from two sources: the film is downloaded when both are complete.")}
                  </p>
                </div>
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-sm"
                  className="text-muted-foreground hover:text-foreground"
                  aria-label={t("Remove the second .torrent")}
                  title={t("Remove the second .torrent")}
                  onClick={() => setSecond(null)}
                >
                  <X />
                </Button>
              </div>
              <TorrentFileFields
                id="add-torrent-2"
                label={second.label}
                onFile={(file) => setSecond((p) => p && { ...p, file })}
                onLabel={(label) => setSecond((p) => p && { ...p, label })}
                placeholder={t("Optional: e.g. audio ITA")}
              />
              {same && <p className="text-destructive text-xs">{t("The two files are the same .torrent: choose another one.")}</p>}
            </div>
          ) : (
            <div>
              <Button type="button" variant="outline" size="sm" onClick={() => setSecond(noPick)}>
                <GitMerge /> {t("Second .torrent (merge)")}
              </Button>
            </div>
          )}
        </form>
        <DialogFooter>
          <Button variant="outline" onClick={onClose}>
            {t("Cancel")}
          </Button>
          <Button type="submit" form="add-with-torrents" disabled={!ready || add.isPending}>
            {add.isPending ? <Loader2 className="animate-spin" /> : <ListPlus />} {t("Add to the plan")}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

/** Loads a .torrent file on a film, or replaces one, with an optional label. */
export function LoadTorrentDialog({
  action,
  onClose,
}: {
  action: Extract<TorrentAction, { kind: "load" }> | null
  onClose: () => void
}) {
  const [file, setFile] = useState<File | null>(null)
  const [label, setLabel] = useState("")
  const [prev, setPrev] = useState(action)
  if (action !== prev) {
    setPrev(action)
    setFile(null)
    setLabel(action?.position ? (action.item.torrents.find((item) => item.position === action.position)?.label ?? "") : "")
  }
  const load = useAction(
    (a: { id: number; file: File; label: string; position?: number }) =>
      api.uploadPlanTorrent(a.id, a.file, a.label, a.position),
    action?.position ? t(".torrent replaced") : t(".torrent loaded"),
  )
  const it = action?.item
  const second = !!it && !action?.position && it.torrents.length > 0
  return (
    <Dialog open={action !== null} onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>
            {action?.position ? t("Replace the .torrent") : second ? t("Second .torrent (merge)") : t("Load a .torrent")} ·{" "}
            {it?.title}
          </DialogTitle>
          <DialogDescription>
            {second
              ? t("For a release merged from two sources: the film is downloaded when both are complete.")
              : t("bookrr keeps it: you can send it to a client to download it, also more than once.")}
          </DialogDescription>
        </DialogHeader>
        <form
          id="load-torrent"
          className="grid gap-4"
          onSubmit={(e) => {
            e.preventDefault()
            if (it && file) load.mutate({ id: it.id, file, label, position: action?.position }, { onSuccess: onClose })
          }}
        >
          <TorrentFileFields
            id="torrent"
            label={label}
            onFile={setFile}
            onLabel={setLabel}
            placeholder={second ? t("Optional: e.g. audio ITA") : t("Optional: e.g. video")}
            autoFocus
          />
        </form>
        <DialogFooter>
          <Button variant="outline" onClick={onClose}>
            {t("Cancel")}
          </Button>
          <Button type="submit" form="load-torrent" disabled={!file || load.isPending}>
            {load.isPending ? <Loader2 className="animate-spin" /> : <Upload />}{" "}
            {action?.position ? t("Replace") : t("Load")}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

/** Chooses the client to send the .torrent files of a film to, with category, tags and folder under Advanced. */
export function SendTorrentsDialog({
  action,
  onClose,
}: {
  action: Extract<TorrentAction, { kind: "send" }> | null
  onClose: () => void
}) {
  const clients = useClients()
  const settings = useSettings()
  const enabled = (clients.data ?? []).filter((c) => c.enabled)
  const [clientId, setClientId] = useState("")
  const [advanced, setAdvanced] = useState(false)
  const [opts, setOpts] = useState({ category: "", tags: "", savePath: "" })
  const [prev, setPrev] = useState(action)
  if (action !== prev) {
    setPrev(action)
    const def = enabled.find((c) => c.id === settings.data?.planClientId)
    setClientId(def ? String(def.id) : enabled.length === 1 ? String(enabled[0].id) : "")
    setAdvanced(false)
    setOpts({ category: "", tags: "", savePath: "" })
  }
  const refresh = useRefreshAll()
  const [pending, setPending] = useState(false)
  const it = action?.item
  const torrents = it?.torrents.filter((item) => !action?.positions || action.positions.includes(item.position)) ?? []

  const submit = async () => {
    if (!it || !clientId) return
    const p: PlanSendInput = { clientId: Number(clientId), positions: action?.positions, ...opts }
    setPending(true)
    try {
      toastSent(await api.sendPlanTorrents(it.id, p))
      onClose()
    } catch (err) {
      toast.error((err as Error).message)
    } finally {
      setPending(false)
      refresh()
    }
  }

  return (
    <Dialog open={action !== null} onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{t("Download ·")} {it?.title}</DialogTitle>
          <DialogDescription>
            {torrents.length > 1
              ? t("The {length} .torrent files go to the client you choose.", { length: torrents.length })
              : t("{name} goes to the client you choose.", { name: torrents[0]?.name ?? t("The .torrent") })}{" "}
            {t("Its progress shows here in the plan.")}
          </DialogDescription>
        </DialogHeader>
        <form
          id="send-torrents"
          className="grid gap-4"
          onSubmit={(e) => {
            e.preventDefault()
            submit()
          }}
        >
          <div className="grid gap-1.5">
            <Label>{t("Client")}</Label>
            {enabled.length === 0 ? (
              <p className="text-muted-foreground text-sm">{t("No client enabled: add one in Clients.")}</p>
            ) : (
              <Select value={clientId} onValueChange={setClientId}>
                <SelectTrigger className="w-full">
                  <SelectValue placeholder={t("Choose the client")} />
                </SelectTrigger>
                <SelectContent>
                  {enabled.map((c) => (
                    <SelectItem key={c.id} value={String(c.id)}>
                      {c.name}
                      {c.id === settings.data?.planClientId && " (default)"}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            )}
          </div>
          <div className="grid gap-3">
            <button
              type="button"
              className="text-muted-foreground hover:text-foreground flex w-fit items-center gap-1 text-sm"
              aria-expanded={advanced}
              onClick={() => setAdvanced((a) => !a)}
            >
              <ChevronRight className={cn("size-4 transition-transform", advanced && "rotate-90")} /> {t("Advanced")}
            </button>
            {advanced && (
              <div className="grid gap-3 sm:grid-cols-2">
                <div className="grid content-start gap-1.5">
                  <Label htmlFor="send-category">{t("Category")}</Label>
                  <Input
                    id="send-category"
                    value={opts.category}
                    onChange={(e) => setOpts((o) => ({ ...o, category: e.target.value }))}
                  />
                </div>
                <div className="grid content-start gap-1.5">
                  <Label htmlFor="send-tags">{t("Tags")}</Label>
                  <Input
                    id="send-tags"
                    value={opts.tags}
                    onChange={(e) => setOpts((o) => ({ ...o, tags: e.target.value }))}
                    placeholder={t("tag1, tag2")}
                  />
                </div>
                <div className="grid content-start gap-1.5 sm:col-span-2">
                  <Label htmlFor="send-path">{t("Save path")}</Label>
                  <Input
                    id="send-path"
                    value={opts.savePath}
                    onChange={(e) => setOpts((o) => ({ ...o, savePath: e.target.value }))}
                    placeholder={t("/downloads/merge")}
                  />
                </div>
                <p className="text-muted-foreground text-xs sm:col-span-2">
                  {t("Empty ones leave the client's defaults. The category must exist on the client.")}
                </p>
              </div>
            )}
          </div>
        </form>
        <DialogFooter>
          <Button variant="outline" onClick={onClose}>
            {t("Cancel")}
          </Button>
          <Button type="submit" form="send-torrents" disabled={!clientId || pending}>
            {pending ? <Loader2 className="animate-spin" /> : <Download />} {t("Download")}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

/** Changes the label of a .torrent of the plan. */
export function TorrentLabelDialog({
  action,
  onClose,
}: {
  action: Extract<TorrentAction, { kind: "label" }> | null
  onClose: () => void
}) {
  const [label, setLabel] = useState("")
  const [prev, setPrev] = useState(action)
  if (action !== prev) {
    setPrev(action)
    setLabel(action?.torrent.label ?? "")
  }
  const save = useAction(
    (a: { id: number; position: number; label: string }) => api.updatePlanTorrent(a.id, a.position, a.label),
    t("Label saved"),
  )
  return (
    <Dialog open={action !== null} onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>{t("Label")}</DialogTitle>
          <DialogDescription className="break-all">{action?.torrent.name}</DialogDescription>
        </DialogHeader>
        <form
          id="torrent-label-form"
          onSubmit={(e) => {
            e.preventDefault()
            if (action)
              save.mutate({ id: action.item.id, position: action.torrent.position, label }, { onSuccess: onClose })
          }}
        >
          <Input
            value={label}
            maxLength={100}
            onChange={(e) => setLabel(e.target.value)}
            placeholder={t("e.g. video, audio ITA")}
            autoFocus
          />
        </form>
        <DialogFooter>
          <Button variant="outline" onClick={onClose}>
            {t("Cancel")}
          </Button>
          <Button type="submit" form="torrent-label-form" disabled={save.isPending}>
            {t("Save")}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
