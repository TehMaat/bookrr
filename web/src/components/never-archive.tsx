import { useEffect, useRef, useState } from "react"
import { ArchiveRestore, ArchiveX, X } from "lucide-react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { api, type Archivability } from "@/lib/api"
import { useAction } from "@/lib/queries"
import { t } from "@/lib/i18n"

/** A row that can be marked as never to archive: its torrent hash and how it stands. */
export type Pickable = { hash: string; archivable: Archivability | null }

/** Ticks on the uploads still on a client (the only ones with archivability) among rows. */
export function usePicker(rows: Pickable[]) {
  const [picked, setPicked] = useState<Set<string>>(new Set())
  const last = useRef<string | null>(null)
  const selectable = rows.filter((r) => r.archivable)
  const chosen = selectable.filter((r) => picked.has(r.hash))
  const all = selectable.length > 0 && chosen.length === selectable.length
  return {
    chosen,
    isPicked: (hash: string) => picked.has(hash),
    /** With shift, the same state goes to every row between this one and the last ticked or unticked. */
    toggle: (hash: string, on: boolean, shift = false) => {
      const from = selectable.findIndex((r) => r.hash === last.current)
      const to = selectable.findIndex((r) => r.hash === hash)
      const range =
        shift && from !== -1 && to !== -1 ? selectable.slice(Math.min(from, to), Math.max(from, to) + 1).map((r) => r.hash) : [hash]
      last.current = hash
      setPicked((p) => {
        const n = new Set(p)
        for (const h of range) {
          if (on) n.add(h)
          else n.delete(h)
        }
        return n
      })
    },
    all,
    some: chosen.length > 0 && !all,
    toggleAll: (on: boolean) => setPicked(on ? new Set(selectable.map((r) => r.hash)) : new Set()),
    clear: () => {
      last.current = null
      setPicked(new Set())
    },
  }
}

/** A checkbox in a clickable row: ticking it does not open the row. */
export function PickBox({
  checked,
  indeterminate = false,
  onChange,
  label,
}: {
  checked: boolean
  indeterminate?: boolean
  onChange: (on: boolean, shift: boolean) => void
  label: string
}) {
  const ref = useRef<HTMLInputElement>(null)
  useEffect(() => {
    if (ref.current) ref.current.indeterminate = indeterminate
  }, [indeterminate])
  return (
    <input
      ref={ref}
      type="checkbox"
      aria-label={label}
      className="accent-primary size-4 shrink-0 cursor-pointer align-middle"
      checked={checked}
      // Shift-clicking would otherwise also select the text between the two clicks.
      onMouseDown={(e) => e.shiftKey && e.preventDefault()}
      onClick={(e) => {
        e.stopPropagation()
        onChange(e.currentTarget.checked, e.shiftKey)
      }}
      onChange={() => {}}
    />
  )
}

/** Marks uploads as never to archive, or archivable again, toasting how many. */
export function useNeverArchive() {
  return useAction(({ hashes, never }: { hashes: string[]; never: boolean }) => api.neverArchive(hashes, never))
}

export function neverArchiveDone(n: number, never: boolean) {
  if (never) toast.success(n === 1 ? "1 torrent will no longer be flagged to archive" : `${n} torrents will no longer be flagged to archive`)
  else toast.success(n === 1 ? "1 torrent flagged again when archivable" : `${n} torrents flagged again when archivable`)
}

/**
 * Above the list while picking: what the ticks are for, how many are kept on the clients (with a link to show them),
 * and, once some are ticked, the actions on them.
 */
export function NeverArchiveBar({
  chosen,
  kept,
  onShowKept,
  onClear,
}: {
  chosen: Pickable[]
  kept: number
  onShowKept?: () => void
  onClear: () => void
}) {
  const mark = useNeverArchive()
  const hashes = [...new Set(chosen.map((r) => r.hash))]
  const toKeep = chosen.filter((r) => !r.archivable?.neverArchive).length
  const toRestore = chosen.length - toKeep
  const run = (never: boolean) =>
    mark.mutate(
      { hashes, never },
      {
        onSuccess: (r) => {
          neverArchiveDone(r.updated, never)
          onClear()
        },
      }
    )
  return (
    <div className="bg-muted/40 flex flex-wrap items-center gap-2 rounded-lg border px-3 py-2 text-sm">
      {chosen.length === 0 ? (
        <span className="text-muted-foreground">
          {t("Tick the torrents you never want to archive: they will no longer be flagged as archivable.")}
        </span>
      ) : (
        <>
          <span className="font-medium">{hashes.length === 1 ? "1 selected" : `${hashes.length} selected`}</span>
          {toKeep > 0 && (
            <Button size="sm" className="h-7" disabled={mark.isPending} onClick={() => run(true)}>
              <ArchiveX /> {t("Never archive")}
            </Button>
          )}
          {toRestore > 0 && (
            <Button size="sm" variant="outline" className="h-7" disabled={mark.isPending} onClick={() => run(false)}>
              <ArchiveRestore /> {t("Flag again when archivable")}
            </Button>
          )}
          <Button size="sm" variant="ghost" className="h-7" onClick={onClear}>
            <X /> {t("Clear selection")}
          </Button>
        </>
      )}
      {kept > 0 && onShowKept && (
        <button type="button" className="text-muted-foreground ml-auto text-xs underline-offset-2 hover:underline" onClick={onShowKept}>
          {kept === 1 ? "1 never to archive" : `${kept} never to archive`} {t("· show")}
        </button>
      )}
    </div>
  )
}
