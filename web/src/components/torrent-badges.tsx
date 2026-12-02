import {
  Archive,
  ArchiveX,
  ArrowDown,
  ArrowUp,
  CheckCheck,
  CircleHelp,
  Copy,
  HandHeart,
  HardDrive,
  Hourglass,
  Server,
  Star,
  TriangleAlert,
} from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip"
import type { Archivability, Peers, Torrent, TorrentStatus } from "@/lib/api"
import { formatDate, formatState, isErrorState } from "@/lib/format"
import { cn } from "@/lib/utils"
import { t, tn } from "@/lib/i18n"

export const statusLabels: Record<TorrentStatus, string> = {
  client: t("On a client"),
  missing: t("To locate"),
  archived: t("Archived"),
  adopted: t("Adopted"),
  unknown: t("Unknown location"),
}

export function StatusBadge({ status }: { status: TorrentStatus }) {
  switch (status) {
    case "client":
      return (
        <Badge variant="info">
          <Server /> {statusLabels[status]}
        </Badge>
      )
    case "missing":
      return (
        <Badge variant="warning">
          <TriangleAlert /> {statusLabels[status]}
        </Badge>
      )
    case "archived":
      return (
        <Badge variant="violet">
          <HardDrive /> {statusLabels[status]}
        </Badge>
      )
    case "adopted":
      return (
        <Badge variant="success">
          <HandHeart /> {statusLabels[status]}
        </Badge>
      )
    default:
      return (
        <Badge variant="outline" className="text-muted-foreground">
          <CircleHelp /> {statusLabels[status]}
        </Badge>
      )
  }
}

export function PersonalBadge() {
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <Badge variant="outline" className="border-amber-500/40 text-amber-700 dark:text-amber-300">
          <Star className="fill-current" /> {t("PR")}
        </Badge>
      </TooltipTrigger>
      <TooltipContent>{t("Personal Release")}</TooltipContent>
    </Tooltip>
  )
}

export function DuplicateBadge({ count }: { count: number }) {
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <Badge variant="destructive">
          <Copy /> ×{count}
        </Badge>
      </TooltipTrigger>
      <TooltipContent>{t("The same torrent is on {count} clients", { count })}</TooltipContent>
    </Tooltip>
  )
}

/** Compact "where is it" summary: clients, archives and adopter. */
export function WhereBadges({ item }: { item: Torrent }) {
  const empty = item.locations.length === 0 && item.archives.length === 0 && item.adoptions.length === 0
  return (
    <div className="flex flex-wrap gap-1">
      {item.locations.map((l) => (
        <Tooltip key={`c${l.clientId}`}>
          <TooltipTrigger asChild>
            <Badge variant={isErrorState(l.state) ? "destructive" : "info"}>
              <Server /> {l.clientName}
            </Badge>
          </TooltipTrigger>
          <TooltipContent className="max-w-sm font-mono break-all">
            {formatState(l.state)} {t("· ratio")} {l.ratio.toFixed(2)}
            <br />
            {l.savePath}
          </TooltipContent>
        </Tooltip>
      ))}
      {item.archives.map((a) => (
        <Tooltip key={`a${a.id}`}>
          <TooltipTrigger asChild>
            <Badge variant="violet">
              <HardDrive /> {a.diskLabel || t("Archive")}
            </Badge>
          </TooltipTrigger>
          <TooltipContent className="max-w-sm break-all">
            {a.diskSerial && (
              <>
                {t("SN")} <span className="font-mono">{a.diskSerial}</span>
                <br />
              </>
            )}
            <span className="font-mono">{a.path || "—"}</span>
            <br />
            {t("Moved on")} {formatDate(a.createdAt)}
          </TooltipContent>
        </Tooltip>
      ))}
      {item.adoptions.map((a) => (
        <Badge key={`d${a.id}`} variant="success">
          <HandHeart /> {a.adopterName}
        </Badge>
      ))}
      {empty && <span className="text-muted-foreground text-xs">—</span>}
    </div>
  )
}

/** Color of the archivable uploads, in badges and in the filters. */
export const archivableTone = "text-teal-600 dark:text-teal-400"

/** "since today", "for 1 day", "for 12 days". */
export function sinceDays(days: number) {
  return days === 0 ? t("since today") : tn(days, "for {n} day", "for {n} days")
}

const daysRule = (d: number) => (d === 0 ? t("right away") : tn(d, "for at least {n} day", "for at least {n} days in a row"))

/** The numbers behind the assessment: seeders on the tracker, mine, others, completed and the rule. */
export function ArchivableNumbers({ a }: { a: Archivability }) {
  const rows: [string, React.ReactNode][] = [
    [t("Seeders on the tracker"), a.seeders],
    [t("Your seeding clients"), a.mine],
    [t("Other seeders"), <span className={cn(a.others >= a.rule.minOthers && "font-semibold")}>{a.others}</span>],
    [t("Completed"), <span className={cn(a.timesCompleted >= a.rule.minCompleted && "font-semibold")}>{a.timesCompleted}</span>],
    [t("Tracker data"), formatDate(a.trackerAt)],
  ]
  if (a.since) rows.push([t("Conditions met since"), formatDate(a.since)])
  return (
    <div className="grid gap-1">
      <dl className="grid grid-cols-[auto_auto] gap-x-3 gap-y-0.5">
        {rows.map(([k, v]) => (
          <div key={k} className="contents">
            <dt className="opacity-80">{k}</dt>
            <dd className="text-right tabular-nums">{v}</dd>
          </div>
        ))}
      </dl>
      <p className="opacity-80">
        
        {t("Rule: other seeders ≥ {minOthers}, completed ≥ {minCompleted}, {daysRule}.", { minOthers: a.rule.minOthers, minCompleted: a.rule.minCompleted, daysRule: daysRule(a.rule.days) })}
      </p>
    </div>
  )
}

/** Shown only for archivable uploads: "Yes · for 3 days", with the numbers in the tooltip. */
export function ArchivableBadge({ a, label = t("Yes") }: { a: Archivability | null; label?: string }) {
  if (!a?.archivable) return null
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <Badge variant="outline" className="border-teal-500/40 bg-teal-500/10 text-teal-700 dark:text-teal-300">
          <Archive /> {label} · {sinceDays(a.days)}
        </Badge>
      </TooltipTrigger>
      <TooltipContent>
        <p className="mb-1 font-medium">{t("Others are seeding it: you can remove it from the clients and archive it.")}</p>
        <ArchivableNumbers a={a} />
      </TooltipContent>
    </Tooltip>
  )
}

/** Shown for uploads that meet the thresholds but not yet for the days of the rule: "3/7 days". */
export function WaitingArchivableBadge({ a }: { a: Archivability | null }) {
  if (!a?.met || a.archivable || a.neverArchive) return null
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <Badge variant="outline" className="text-muted-foreground tabular-nums">
          <Hourglass /> {a.days}/{a.rule.days} {t("days")}
        </Badge>
      </TooltipTrigger>
      <TooltipContent>
        <p className="mb-1 font-medium">
          {t("Others are seeding it: archivable")}{a.readyAt ? ` from ${formatDate(a.readyAt)}` : ""} {t("if the thresholds still hold.")}
        </p>
        <ArchivableNumbers a={a} />
      </TooltipContent>
    </Tooltip>
  )
}

/**
 * The days the thresholds hold, to sort and filter the Archivable column: archivable and waiting uploads by their days,
 * then those that don't meet the thresholds (-1), those never to archive (-2) and those not assessed (-3).
 */
export function archivableDays(a: Archivability | null): number {
  return !a ? -3 : a.neverArchive ? -2 : a.met ? a.days : -1
}

/** An upload the user keeps on the clients, never archivable. */
export function NeverArchiveBadge({ a }: { a: Archivability | null }) {
  if (!a?.neverArchive) return null
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <Badge variant="outline" className="text-muted-foreground">
          <ArchiveX /> {t("Never archive")}
        </Badge>
      </TooltipTrigger>
      <TooltipContent>{t("You keep it on the clients: it is not flagged as archivable even if others seed it.")}</TooltipContent>
    </Tooltip>
  )
}

/** One line on where an upload stands: archivable, waiting for the days, or why not. */
export function archivableSummary(a: Archivability): string {
  if (a.neverArchive) return t("Never archive: you keep it on the clients, even if others seed it.")
  if (a.archivable) return t("Archivable {value}: others are seeding it, you can remove it from the clients.", { value: sinceDays(a.days) })
  if (a.met) return t("Conditions met since {value}: archivable from {value2} if they still hold.", { value: formatDate(a.since), value2: formatDate(a.readyAt) })
  const missing = [
    a.others < a.rule.minOthers && t("other seeders {n} of {min}", { n: a.others, min: a.rule.minOthers }),
    a.timesCompleted < a.rule.minCompleted && t("completed {n} of {min}", { n: a.timesCompleted, min: a.rule.minCompleted }),
  ].filter(Boolean)
  return t("Not archivable yet: {missing}.", { missing: missing.join(", ") })
}

/** Seeders, leechers and completed downloads, as on the tracker. */
export function PeerCounts({ p }: { p: Pick<Peers, "seeders" | "leechers" | "timesCompleted"> }) {
  return (
    <div className="flex items-center gap-2 text-xs tabular-nums">
      <span className={cn("flex items-center gap-0.5", p.seeders === 0 ? "text-destructive" : "text-emerald-600 dark:text-emerald-400")}>
        <ArrowUp className="size-3" />
        {p.seeders}
      </span>
      <span className="text-muted-foreground flex items-center gap-0.5">
        <ArrowDown className="size-3" />
        {p.leechers}
      </span>
      <span className="text-muted-foreground flex items-center gap-0.5">
        <CheckCheck className="size-3" />
        {p.timesCompleted}
      </span>
    </div>
  )
}
