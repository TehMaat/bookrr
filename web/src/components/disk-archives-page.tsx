import { useMemo, useState } from "react"
import { ArrowLeft, Cloud, FileQuestion, FolderOpen, HardDrive, ListTree, MapPin, Plus, QrCode, RefreshCw, Search } from "lucide-react"
import { toast } from "sonner"

import { BucketStatus } from "@/components/bucket-status"
import { isPhysicalDisk } from "@/components/disk-form-dialog"
import { DiskListingDialog } from "@/components/disk-listing-dialog"
import { DiskQrDialog } from "@/components/disk-qr-dialog"
import { PersonalBadge } from "@/components/torrent-badges"
import { TorrentSheet } from "@/components/torrent-sheet"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardAction, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Skeleton } from "@/components/ui/skeleton"
import { api, type Alert, type BucketEntry, type Disk } from "@/lib/api"
import { formatBytes, formatDate } from "@/lib/format"
import { useBucketEntries, useDisks, useScanDisk, useTorrents } from "@/lib/queries"
import { t, tn } from "@/lib/i18n"

/** The torrents archived on one disk: the page opened by the disk's QR code. */
export function DiskArchivesPage({
  diskId,
  onBack,
  onResolve,
}: {
  diskId: number
  onBack: () => void
  onResolve: (a: Alert) => void
}) {
  const disks = useDisks()
  const torrents = useTorrents()
  const [query, setQuery] = useState("")
  const [selected, setSelected] = useState<string | null>(null)
  const [qr, setQr] = useState<Disk | null>(null)
  const [listing, setListing] = useState<Disk | null>(null)

  const disk = disks.data?.find((d) => d.id === diskId)
  const scan = useScanDisk()
  const all = useMemo(() => torrents.data ?? [], [torrents.data])
  const entries = useMemo(() => {
    const q = query.trim().toLowerCase()
    return all
      .flatMap((item) => item.archives.filter((a) => a.diskId === diskId).map((a) => ({ item, a })))
      .filter(({ item, a }) => !q || item.name.toLowerCase().includes(q) || a.path.toLowerCase().includes(q) || a.notes.toLowerCase().includes(q))
      .sort((x, y) => x.item.name.localeCompare(y.item.name, "en", { sensitivity: "base" }))
  }, [all, diskId, query])
  const selectedTorrent = selected ? (all.find((item) => item.hash === selected) ?? null) : null

  const back = (
    <Button variant="ghost" size="sm" className="w-fit" onClick={onBack}>
      <ArrowLeft /> {t("All disks")}
    </Button>
  )

  if (disks.isLoading || torrents.isLoading) return <Skeleton className="h-48 w-full" />
  if (!disk)
    return (
      <div className="grid gap-4">
        {back}
        <Card>
          <CardContent className="text-muted-foreground py-6 text-center text-sm">{t("This disk no longer exists.")}</CardContent>
        </Card>
      </div>
    )

  return (
    <div className="grid gap-4">
      {back}
      <Card className="gap-3">
        <CardHeader>
          <CardTitle className="flex flex-wrap items-center gap-2">
            {disk.s3 ? <Cloud className="text-violet-600 size-4" /> : <HardDrive className="text-violet-600 size-4" />}
            {disk.label}
            <Badge variant="outline">{disk.kind}</Badge>
          </CardTitle>
          <CardDescription className="font-mono text-xs break-all">
            {disk.s3 ? `s3://${disk.s3.bucket}/${disk.s3.prefix}` : disk.serial ? `SN ${disk.serial}` : t("No serial number")}
          </CardDescription>
          {disk.s3 ? (
            <CardAction>
              <Button variant="outline" size="sm" onClick={() => scan.mutate(disk.id)} disabled={scan.isPending}>
                <RefreshCw className={scan.isPending ? "animate-spin" : undefined} /> {t("Read the bucket")}
              </Button>
            </CardAction>
          ) : (
            <CardAction className="flex flex-wrap justify-end gap-2">
              <Button variant="outline" size="sm" onClick={() => setListing(disk)}>
                <ListTree /> {t("Read a listing")}
              </Button>
              {isPhysicalDisk(disk.kind) && (
                <Button variant="outline" size="sm" onClick={() => setQr(disk)}>
                  <QrCode /> {t("QR code")}
                </Button>
              )}
            </CardAction>
          )}
        </CardHeader>
        <CardContent className="grid gap-1.5 text-sm">
          {disk.model && <div className="text-muted-foreground">{disk.model}</div>}
          {disk.place && (
            <div className="flex items-center gap-1.5">
              <MapPin className="text-muted-foreground size-3.5" /> {disk.place}
            </div>
          )}
          {disk.s3 && <BucketStatus disk={disk} />}
          <div>
            <span className="font-medium">{disk.archiveCount}</span> {disk.archiveCount === 1 ? "torrent" : "torrents"} · {formatBytes(disk.archivedSize)}
            {disk.capacity > 0 && <span className="text-muted-foreground">  {t("of {formatBytes}", { formatBytes: formatBytes(disk.capacity) })}</span>}
          </div>
          {disk.notes && <p className="text-muted-foreground text-xs whitespace-pre-wrap">{disk.notes}</p>}
        </CardContent>
      </Card>

      <div className="relative">
        <Search className="text-muted-foreground absolute top-1/2 left-2.5 size-4 -translate-y-1/2" />
        <Input value={query} onChange={(e) => setQuery(e.target.value)} placeholder={t("Search by name, folder, notes…")} className="pl-8" />
      </div>

      <Card className="py-0">
        <CardContent className="px-0">
          {entries.length === 0 ? (
            <p className="text-muted-foreground py-6 text-center text-sm">
              {query ? t("No torrents found.") : disk.s3 ? t("No torrents found in the bucket.") : t("No torrents archived on this disk.")}
            </p>
          ) : (
            <ul className="divide-y">
              {entries.map(({ item, a }) => (
                <li key={a.id}>
                  <button
                    type="button"
                    className="hover:bg-muted/50 grid w-full gap-1 px-4 py-3 text-left"
                    onClick={() => setSelected(item.hash)}
                  >
                    <div className="flex items-start gap-2">
                      <span className="min-w-0 flex-1 font-medium [overflow-wrap:anywhere]">{item.name}</span>
                      <span className="text-muted-foreground shrink-0 text-xs tabular-nums">{formatBytes(item.size)}</span>
                    </div>
                    <div className="text-muted-foreground flex flex-wrap items-center gap-x-3 gap-y-1 text-xs">
                      {item.personalRelease && <PersonalBadge />}
                      {a.path && (
                        <span className="flex min-w-0 items-center gap-1 font-mono break-all">
                          <FolderOpen className="size-3.5 shrink-0" /> {a.path}
                        </span>
                      )}
                      <span>{a.source === "s3" ? t("found in the bucket on {date}", { date: formatDate(a.createdAt) }) : t("archived on {date}", { date: formatDate(a.createdAt) })}</span>
                    </div>
                    {a.notes && <p className="text-muted-foreground text-xs whitespace-pre-wrap">{a.notes}</p>}
                  </button>
                </li>
              ))}
            </ul>
          )}
        </CardContent>
      </Card>

      {disk.s3 && <Unmatched disk={disk} query={query} onAdded={setSelected} />}

      <DiskQrDialog disk={qr} onClose={() => setQr(null)} />
      <DiskListingDialog disk={listing} onClose={() => setListing(null)} />
      <TorrentSheet torrent={selectedTorrent} onClose={() => setSelected(null)} onResolve={onResolve} onHashChange={setSelected} />
    </div>
  )
}

/** What the bucket holds that matches no torrent, each addable as a torrent archived there. */
function Unmatched({ disk, query, onAdded }: { disk: Disk; query: string; onAdded: (hash: string) => void }) {
  const count = disk.s3?.unmatched ?? 0
  const entries = useBucketEntries(disk.id, count > 0)
  const scan = useScanDisk()
  const [adding, setAdding] = useState<string | null>(null)
  const q = query.trim().toLowerCase()
  const shown = (entries.data ?? []).filter((e) => !q || e.path.toLowerCase().includes(q))

  const add = async (e: BucketEntry) => {
    setAdding(e.path)
    try {
      const item = await api.createTorrent({ name: e.name, size: e.size })
      // The next read of the bucket finds it by name and records it as archived here.
      await scan.mutateAsync(disk.id)
      onAdded(item.hash)
    } catch (err) {
      toast.error((err as Error).message)
    } finally {
      setAdding(null)
    }
  }

  if (count === 0) return null
  return (
    <div className="grid gap-2">
      <div>
        <h3 className="flex items-center gap-2 font-medium">
          <FileQuestion className="text-muted-foreground size-4" /> {t("Unrecognized in the bucket (")}{count})
        </h3>
        <p className="text-muted-foreground text-sm">
          {t("Files and folders not named after any torrent bookrr knows. Add them as torrents to keep track of them: the name stays the one in the bucket.")}
        </p>
      </div>
      <Card className="py-0">
        <CardContent className="px-0">
          {entries.isLoading ? (
            <Skeleton className="m-4 h-12" />
          ) : shown.length === 0 ? (
            <p className="text-muted-foreground py-6 text-center text-sm">{t("Nothing found.")}</p>
          ) : (
            <ul className="divide-y">
              {shown.map((e) => (
                <li key={e.path} className="flex items-start gap-3 px-4 py-3">
                  <div className="grid min-w-0 flex-1 gap-1">
                    <span className="font-medium [overflow-wrap:anywhere]">{e.name}</span>
                    <div className="text-muted-foreground flex flex-wrap items-center gap-x-3 gap-y-1 text-xs">
                      <span className="flex min-w-0 items-center gap-1 font-mono break-all">
                        <FolderOpen className="size-3.5 shrink-0" /> {e.path}
                      </span>
                      <span className="tabular-nums">
                        {tn(e.files, "{n} file", "{n} files")} · {formatBytes(e.size)}
                      </span>
                      {e.modifiedAt && <span>{t("modified on {formatDate}", { formatDate: formatDate(e.modifiedAt) })}</span>}
                    </div>
                  </div>
                  <Button variant="outline" size="sm" className="shrink-0" disabled={adding !== null} onClick={() => add(e)}>
                    <Plus /> {adding === e.path ? "Adding…" : t("Add")}
                  </Button>
                </li>
              ))}
            </ul>
          )}
        </CardContent>
      </Card>
    </div>
  )
}
