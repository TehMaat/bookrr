import { TriangleAlert } from "lucide-react"

import { Alert as AlertBox, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import type { Alert } from "@/lib/api"
import { formatRelative } from "@/lib/format"
import { t } from "@/lib/i18n"

export function AlertsBanner({
  alerts,
  onResolve,
  onShowAll,
}: {
  alerts: Alert[]
  onResolve: (a: Alert) => void
  onShowAll: () => void
}) {
  if (alerts.length === 0) return null
  const shown = alerts.slice(0, 3)
  return (
    <AlertBox variant="warning">
      <TriangleAlert />
      <AlertTitle>
        {alerts.length === 1
          ? t("1 Personal Release was removed: where did you move it?")
          : t("{length} Personal Releases were removed: where did you move them?", { length: alerts.length })}
      </AlertTitle>
      <AlertDescription>
        <ul className="w-full min-w-0 space-y-1.5 pt-1">
          {shown.map((a) => (
            <li key={a.id} className="flex flex-wrap items-center gap-x-3 gap-y-1">
              <span className="text-foreground min-w-0 flex-1 truncate font-medium">{a.torrentName}</span>
              <span className="text-xs">
                {a.message} · {formatRelative(a.createdAt)}
              </span>
              <Button size="sm" variant="outline" className="h-7" onClick={() => onResolve(a)}>
                {t("Set location")}
              </Button>
            </li>
          ))}
        </ul>
        {alerts.length > shown.length && (
          <Button variant="link" className="h-auto p-0 text-current" onClick={onShowAll}>
            
            {t("Show all ({length})", { length: alerts.length })}
          </Button>
        )}
      </AlertDescription>
    </AlertBox>
  )
}
