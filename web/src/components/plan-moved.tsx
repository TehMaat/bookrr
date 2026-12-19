import { ArrowRightLeft } from "lucide-react"

import { Alert as AlertBox, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { useSettings } from "@/lib/queries"
import { t } from "@/lib/i18n"

/** Whether the plan and the missing films moved to Wayfinderr (#109). */
export function usePlanMoved() {
  return useSettings().data?.planMoved ?? false
}

/** Says, on the Plan and Missing pages, that they moved to Wayfinderr and are read only here. */
export function PlanMovedAlert() {
  if (!usePlanMoved()) return null
  return (
    <AlertBox variant="warning">
      <ArrowRightLeft />
      <AlertTitle>{t("Moved to Wayfinderr")}</AlertTitle>
      <AlertDescription>
        {t("The plan and the missing films now live in Wayfinderr: here they are read only and no longer updated. To use them here again, switch off \"Plan moved\" in Settings → Plan.")}
      </AlertDescription>
    </AlertBox>
  )
}
