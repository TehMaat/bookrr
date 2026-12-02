import type { Disk } from "@/lib/api"
import { formatBytes, formatRelative } from "@/lib/format"
import { t, tn } from "@/lib/i18n"

/** Last read of a cloud archive's bucket. */
export function BucketStatus({ disk }: { disk: Disk }) {
  const b = disk.s3
  if (!b) return null
  return (
    <div className="grid gap-1 text-xs">
      <div className="text-muted-foreground">
        {b.scanAt ? (
          <>
            {t("Bucket read")} {formatRelative(b.scanAt)} · {tn(b.objects, "{n} file", "{n} files")} · {formatBytes(b.size)}
            {b.unmatched > 0 && <>  {t("· {unmatched} unrecognized", { unmatched: b.unmatched })}</>}
          </>
        ) : (
          t("Bucket not read yet")
        )}
      </div>
      {b.scanError && <div className="text-destructive break-all">{b.scanError}</div>}
    </div>
  )
}
