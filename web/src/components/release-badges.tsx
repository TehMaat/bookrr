import { CircleHelp, CloudOff } from "lucide-react"

import { StatusBadge } from "@/components/torrent-badges"
import { Badge } from "@/components/ui/badge"
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip"
import type { ReleaseStatus } from "@/lib/api"
import { formatDate } from "@/lib/format"
import { t } from "@/lib/i18n"

/** The status of a torrent, or of an upload bookrr has no torrent for. */
export function ReleaseStatusBadge({ status }: { status: ReleaseStatus }) {
  if (status !== "untracked") return <StatusBadge status={status} />
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <Badge variant="outline" className="border-dashed">
          <CircleHelp /> {t("Not in bookrr")}
        </Badge>
      </TooltipTrigger>
      <TooltipContent>{t("On the tracker, but bookrr knows no torrent with this hash")}</TooltipContent>
    </Tooltip>
  )
}

/** An upload no longer on the tracker; without since, only the badge (for the filters). */
export function RemovedBadge({ since }: { since?: string }) {
  const badge = (
    <Badge variant="destructive">
      <CloudOff /> {t("Removed")}
    </Badge>
  )
  if (!since) return badge
  return (
    <Tooltip>
      <TooltipTrigger asChild>{badge}</TooltipTrigger>
      <TooltipContent>{t("No longer among your uploads since {formatDate}", { formatDate: formatDate(since) })}</TooltipContent>
    </Tooltip>
  )
}
