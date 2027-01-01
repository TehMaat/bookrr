import { useEffect, useState } from "react"
import {
  Archive,
  Check,
  Copy,
  Download,
  ExternalLink,
  FileDown,
  HandHeart,
  HardDrive,
  ListChecks,
  Plus,
  Search,
  Server,
  Trash2,
  TriangleAlert,
} from "lucide-react"
import { toast } from "sonner"

import { neverArchiveDone, useNeverArchive } from "@/components/never-archive"
import { canRemoveDuplicate, RemoveFromClientDialog } from "@/components/remove-from-client-dialog"
import { AdopterSelect } from "@/components/adopter-select"
import { ArchiveFields, emptyArchive } from "@/components/archive-fields"
import {
  ArchivableNumbers,
  archivableSummary,
  DuplicateBadge,
  PersonalBadge,
  StatusBadge,
} from "@/components/torrent-badges"
import { TrackerPickDialog } from "@/components/tracker-pick-dialog"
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
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Separator } from "@/components/ui/separator"
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from "@/components/ui/sheet"
import { Switch } from "@/components/ui/switch"
import { Textarea } from "@/components/ui/textarea"
import {
  api,
  type AdoptionInput,
  type Alert,
  type ArchiveInput,
  type Location,
  type Torrent,
  type TorrentPatch,
} from "@/lib/api"
import { formatBytes, formatDate, formatState, formatUnix, isDownloading, isErrorState } from "@/lib/format"
import { isManualHash } from "@/lib/manual"
import { useAction, useInfo } from "@/lib/queries"
import { cn } from "@/lib/utils"
import { t } from "@/lib/i18n"

function Section({ title, icon: Icon, children, action }: { title: string; icon?: React.ElementType; children: React.ReactNode; action?: React.ReactNode }) {
  return (
    <section className="grid gap-3">
      <div className="flex items-center gap-2">
        {Icon && <Icon className="text-muted-foreground size-4" />}
        <h3 className="text-sm font-semibold">{title}</h3>
        <div className="ml-auto">{action}</div>
      </div>
      {children}
    </section>
  )
}

const splitTags = (s: string) =>
  s
    .split(",")
    .map((item) => item.trim())
    .filter(Boolean)

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div className="grid grid-cols-[10rem_1fr] gap-2 text-sm">
      <span className="text-muted-foreground">{label}</span>
      <span className="min-w-0 break-all">{children}</span>
    </div>
  )
}

export function TorrentSheet({
  torrent,
  onClose,
  onResolve,
  onHashChange,
}: {
  torrent: Torrent | null
  onClose: () => void
  onResolve: (a: Alert) => void
  /** The torrent got its real info hash: keep it selected under the new one. */
  onHashChange?: (hash: string) => void
}) {
  const item = torrent
  const info = useInfo()
  const [notes, setNotes] = useState("")
  const [name, setName] = useState("")
  const [tags, setTags] = useState("")
  const [tmdbId, setTmdbId] = useState("")
  const [picking, setPicking] = useState(false)
  const [addingArchive, setAddingArchive] = useState(false)
  const [archive, setArchive] = useState<ArchiveInput>(emptyArchive)
  const [addingAdoption, setAddingAdoption] = useState(false)
  const [adopterId, setAdopterId] = useState<number | null>(null)
  const [adoptionNotes, setAdoptionNotes] = useState("")
  const [copied, setCopied] = useState(false)
  const [removing, setRemoving] = useState<Location | null>(null)

  const hash = item?.hash
  useEffect(() => {
    if (!item) return
    setNotes(item.notes)
    setName(item.name)
    setTags(item.tags.join(", "))
    setTmdbId(item.tmdbId ? String(item.tmdbId) : "")
    setPicking(false)
    setAddingArchive(false)
    setArchive(emptyArchive)
    setAddingAdoption(false)
    setAdopterId(null)
    setAdoptionNotes("")
    setRemoving(null)
    // Reset only when switching torrent, not on background refreshes.
  }, [hash])

  const update = useAction((p: TorrentPatch) => api.updateTorrent(hash!, p), t("Saved"))
  const addArchive = useAction((a: ArchiveInput) => api.addArchive(hash!, a), t("Move saved"))
  const delArchive = useAction((id: number) => api.deleteArchive(id), t("Move removed"))
  const addAdoption = useAction((a: AdoptionInput) => api.addAdoption(hash!, a), t("Adoption added"))
  const delAdoption = useAction((id: number) => api.deleteAdoption(id), t("Adoption removed"))
  const del = useAction(() => api.deleteTorrent(hash!), t("Torrent deleted"))
  const neverArchive = useNeverArchive()
  const lookup = useAction(async () => {
    const found = await api.lookupHash(hash!)
    onHashChange?.(found.hash)
    return found
  }, t("Hash found on the tracker"))

  if (!item) return <Sheet open={false} />

  const onClient = item.locations.length > 0
  const tagList = splitTags(tags)
  const tagsChanged = !onClient && tagList.join(",") !== item.tags.join(",")
  const tmdb = tmdbId.trim() === "" ? 0 : Number(tmdbId)
  const tmdbValid = /^\d{0,9}$/.test(tmdbId.trim())
  const tmdbChanged = tmdb !== item.tmdbId
  const dirty = notes !== item.notes || (item.manual && name !== item.name) || tagsChanged || tmdbChanged
  const downloading = item.locations.filter(isDownloading)

  const copyHash = async () => {
    try {
      await navigator.clipboard.writeText(item.hash)
      setCopied(true)
      setTimeout(() => setCopied(false), 1500)
    } catch {
      toast.error(t("Copy failed"))
    }
  }

  return (
    <Sheet open onOpenChange={(o) => !o && onClose()}>
      <SheetContent className="w-full overflow-y-auto sm:max-w-xl">
        <SheetHeader className="pr-10">
          <SheetTitle className="leading-snug break-all">{item.name}</SheetTitle>
          <SheetDescription asChild>
            <div className="flex flex-wrap items-center gap-1.5">
              <StatusBadge status={item.status} />
              {item.personalRelease && <PersonalBadge />}
              {item.duplicate && <DuplicateBadge count={item.locations.length} />}
              {item.manual && <Badge variant="outline">{t("Manual")}</Badge>}
              {item.tags.map((tag) => (
                <Badge key={tag} variant="secondary">
                  {tag}
                </Badge>
              ))}
            </div>
          </SheetDescription>
        </SheetHeader>

        <div className="grid gap-6 px-4 pb-6">
          {item.openAlert && (
            <AlertBox variant="warning">
              <TriangleAlert />
              <AlertTitle>{t("Removed: where was it moved?")}</AlertTitle>
              <AlertDescription>
                <p>
                  
                  {t("{message} on {formatDate}.", { message: item.openAlert.message, formatDate: formatDate(item.openAlert.createdAt) })}
                </p>
                <Button size="sm" className="mt-1" onClick={() => onResolve(item.openAlert!)}>
                  {t("Set location")}
                </Button>
              </AlertDescription>
            </AlertBox>
          )}

          {item.duplicate && (
            <AlertBox variant="destructive">
              <Copy />
              <AlertTitle>{t("On {length} clients", { length: item.locations.length })}</AlertTitle>
              <AlertDescription>
                {t("The same torrent (same hash) is loaded on several clients.")}
                {downloading.length > 0 && (
                  <p>
                    
                    {t("Downloading on: {map}.", { map: downloading.map((l) => `${l.clientName} (${Math.floor(l.progress * 100)}%)`).join(", ") })}
                  </p>
                )}
              </AlertDescription>
            </AlertBox>
          )}

          <div className="grid gap-1.5">
            <Field label={t("Hash")}>
              {isManualHash(item.hash) ? (
                <span className="grid justify-items-start gap-1">
                  <span className="text-muted-foreground">{t("Not set")}</span>
                  {info.data?.unit3d && (
                    <>
                      <span className={item.hashLookupError ? "text-destructive text-xs" : "text-muted-foreground text-xs"}>
                        {item.hashLookupError
                          ? `Tracker: ${item.hashLookupError}${item.hashLookupAt ? ` (${formatDate(item.hashLookupAt)})` : ""}`
                          : t("Queued for lookup on the UNIT3D tracker.")}
                      </span>
                      <span className="flex flex-wrap gap-2">
                        <Button size="sm" variant="outline" disabled={lookup.isPending} onClick={() => lookup.mutate(undefined)}>
                          <Search /> {lookup.isPending ? "Searching…" : t("Search the tracker now")}
                        </Button>
                        <Button size="sm" variant="outline" onClick={() => setPicking(true)}>
                          <ListChecks /> {t("Pick from the tracker")}
                        </Button>
                      </span>
                      <TrackerPickDialog
                        torrent={item}
                        open={picking}
                        onOpenChange={setPicking}
                        onPicked={(h) => onHashChange?.(h)}
                      />
                    </>
                  )}
                </span>
              ) : (
                <span className="inline-flex items-center gap-1 font-mono text-xs">
                  {item.hash}
                  <Button variant="ghost" size="icon-sm" className="size-6" onClick={copyHash} aria-label={t("Copy hash")}>
                    {copied ? <Check className="size-3" /> : <Copy className="size-3" />}
                  </Button>
                </span>
              )}
            </Field>
            {item.trackerUrl && (
              <Field label={t("On the tracker")}>
                <a
                  href={item.trackerUrl}
                  target="_blank"
                  rel="noreferrer"
                  className="inline-flex items-center gap-1 underline-offset-2 hover:underline"
                >
                  <ExternalLink className="size-3.5" /> {t("Open the torrent page")}
                </a>
              </Field>
            )}
            <Field label={t("Size")}>{formatBytes(item.size)}</Field>
            {item.category && <Field label={t("Category")}>{item.category}</Field>}
            {item.tracker && <Field label={t("Tracker")}>{item.tracker}</Field>}
            <Field label={t("First seen")}>{formatDate(item.firstSeenAt)}</Field>
            <Field label={t("Last seen on a client")}>{formatDate(item.lastSeenAt)}</Field>
          </div>

          {item.archivable && (
            <>
              <Separator />
              <Section title={t("Archivable")} icon={Archive}>
                <p className={cn("text-sm", item.archivable.archivable && "font-medium text-teal-700 dark:text-teal-300")}>
                  {archivableSummary(item.archivable)}
                </p>
                <div className="text-muted-foreground rounded-lg border p-3 text-xs">
                  <ArchivableNumbers a={item.archivable} />
                </div>
                <div className="flex items-start gap-2">
                  <Switch
                    id="never-archive"
                    checked={item.archivable.neverArchive}
                    disabled={neverArchive.isPending}
                    onCheckedChange={(never) =>
                      neverArchive.mutate({ hashes: [item.hash], never }, { onSuccess: (r) => neverArchiveDone(r.updated, never) })
                    }
                  />
                  <div className="grid gap-0.5">
                    <Label htmlFor="never-archive">{t("Never archive")}</Label>
                    <p className="text-muted-foreground text-xs">{t("For the ones you keep on the clients: it won't show up among the archivable ones.")}</p>
                  </div>
                </div>
              </Section>
            </>
          )}

          <Separator />

          <Section title={t("On clients ({length})", { length: item.locations.length })} icon={Server}>
            {item.locations.length === 0 ? (
              <p className="text-muted-foreground text-sm">{t("Not on any client.")}</p>
            ) : (
              <ul className="grid gap-2">
                {item.locations.map((l) => (
                  <li key={l.clientId} className="rounded-lg border p-3 text-sm">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="font-medium">{l.clientName}</span>
                      {isDownloading(l) ? (
                        <Badge variant="warning">
                          <Download /> {formatState(l.state)}
                        </Badge>
                      ) : (
                        <Badge variant={isErrorState(l.state) ? "destructive" : "secondary"}>{formatState(l.state)}</Badge>
                      )}
                      <span className="text-muted-foreground ml-auto text-xs">
                        
                        {t("{floor}% · ratio {toFixed}", { floor: Math.floor(l.progress * 100), toFixed: l.ratio.toFixed(2) })}
                      </span>
                      {canRemoveDuplicate(item) && (
                        <Button
                          variant="ghost"
                          size="icon-sm"
                          className="size-6"
                          onClick={() => setRemoving(l)}
                          aria-label={t("Remove from {clientName}", { clientName: l.clientName })}
                          title={t("Remove from {clientName}", { clientName: l.clientName })}
                        >
                          <Trash2 className="size-3.5" />
                        </Button>
                      )}
                    </div>
                    {isDownloading(l) && (
                      <div className="bg-muted mt-2 h-1.5 overflow-hidden rounded-full">
                        <div className="h-full rounded-full bg-amber-500" style={{ width: `${l.progress * 100}%` }} />
                      </div>
                    )}
                    <div className="text-muted-foreground mt-1 text-xs">{t("Added on {formatUnix}", { formatUnix: formatUnix(l.addedOn) })}</div>
                    <div className="text-muted-foreground mt-1 font-mono text-xs break-all">{l.savePath}</div>
                    {(l.category || l.tags) && (
                      <div className="text-muted-foreground mt-1 text-xs">
                        {l.category && <>{t("Category: {category}", { category: l.category })} </>}
                        {l.tags && <>{t("· Tags: {split}", { split: l.tags.split(",").join(", ") })}</>}
                      </div>
                    )}
                  </li>
                ))}
              </ul>
            )}
            <RemoveFromClientDialog torrent={item} location={removing} onClose={() => setRemoving(null)} />
          </Section>

          <Separator />

          <Section
            title={t("Moved to disk ({length})", { length: item.archives.length })}
            icon={HardDrive}
            action={
              !addingArchive && (
                <Button size="sm" variant="outline" onClick={() => setAddingArchive(true)}>
                  <HardDrive /> {t("Move to disk")}
                </Button>
              )
            }
          >
            {item.hasTorrentFile && (
              <Button variant="outline" size="sm" className="w-fit" asChild>
                <a href={api.torrentFileUrl(item.hash)} download>
                  <FileDown /> {t("Download the .torrent file")}
                </a>
              </Button>
            )}
            {item.archives.length === 0 && !addingArchive && (
              <p className="text-muted-foreground text-sm">
                {t("Not moved to any disk.")}
                {onClient && t(" Record the move before removing it from the client: the removal won't raise an alert.")}
              </p>
            )}
            <ul className="grid gap-2">
              {item.archives.map((a) => (
                <li key={a.id} className="flex items-start gap-2 rounded-lg border p-3 text-sm">
                  <div className="min-w-0 flex-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="font-medium">{a.diskLabel || t("No disk")}</span>
                      {a.diskKind && <Badge variant="outline">{a.diskKind}</Badge>}
                      {a.diskSerial && <span className="text-muted-foreground font-mono text-xs">{t("SN {diskSerial}", { diskSerial: a.diskSerial })}</span>}
                    </div>
                    {a.path && <div className="text-muted-foreground mt-1 font-mono text-xs break-all">{a.path}</div>}
                    {a.notes && <div className="mt-1 text-xs">{a.notes}</div>}
                    <div className="text-muted-foreground mt-1 text-xs">
                      {a.source === "s3"
                        ? t("Found in the bucket on {value}: updated by itself on every read", { value: formatDate(a.createdAt) })
                        : t("Moved on {value}", { value: formatDate(a.createdAt) })}
                    </div>
                  </div>
                  {a.source !== "s3" && (
                    <Button
                      variant="ghost"
                      size="icon-sm"
                      onClick={() => delArchive.mutate(a.id)}
                      aria-label={t("Remove move")}
                    >
                      <Trash2 />
                    </Button>
                  )}
                </li>
              ))}
            </ul>
            {addingArchive && (
              <div className="grid gap-3 rounded-lg border p-3">
                <ArchiveFields value={archive} onChange={setArchive} />
                <div className="flex justify-end gap-2">
                  <Button variant="outline" size="sm" onClick={() => setAddingArchive(false)}>
                    {t("Cancel")}
                  </Button>
                  <Button
                    size="sm"
                    disabled={(archive.diskId === null && !archive.path.trim()) || addArchive.isPending}
                    onClick={() =>
                      addArchive.mutate(archive, {
                        onSuccess: () => {
                          setAddingArchive(false)
                          setArchive(emptyArchive)
                        },
                      })
                    }
                  >
                    {t("Save move")}
                  </Button>
                </div>
              </div>
            )}
          </Section>

          <Separator />

          <Section
            title={t("Adopted by ({length})", { length: item.adoptions.length })}
            icon={HandHeart}
            action={
              !addingAdoption && (
                <Button size="sm" variant="outline" onClick={() => setAddingAdoption(true)}>
                  <Plus /> {t("Add")}
                </Button>
              )
            }
          >
            {item.adoptions.length === 0 && !addingAdoption && (
              <p className="text-muted-foreground text-sm">{t("Nobody adopted it.")}</p>
            )}
            <ul className="grid gap-2">
              {item.adoptions.map((a) => (
                <li key={a.id} className="flex items-start gap-2 rounded-lg border p-3 text-sm">
                  <div className="min-w-0 flex-1">
                    <span className="font-medium">{a.adopterName}</span>
                    {a.notes && <div className="mt-1 text-xs">{a.notes}</div>}
                    <div className="text-muted-foreground mt-1 text-xs">{t("Since {formatDate}", { formatDate: formatDate(a.createdAt) })}</div>
                  </div>
                  <Button variant="ghost" size="icon-sm" onClick={() => delAdoption.mutate(a.id)} aria-label={t("Remove adoption")}>
                    <Trash2 />
                  </Button>
                </li>
              ))}
            </ul>
            {addingAdoption && (
              <div className="grid gap-3 rounded-lg border p-3">
                <div className="grid gap-2">
                  <Label htmlFor="ts-adopter">{t("Adopter")}</Label>
                  <AdopterSelect
                    id="ts-adopter"
                    value={adopterId}
                    onChange={setAdopterId}
                    exclude={item.adoptions.map((a) => a.adopterId)}
                  />
                </div>
                <div className="grid gap-2">
                  <Label htmlFor="ts-adoption-notes">{t("Adoption notes")}</Label>
                  <Input id="ts-adoption-notes" value={adoptionNotes} onChange={(e) => setAdoptionNotes(e.target.value)} />
                </div>
                <div className="flex justify-end gap-2">
                  <Button variant="outline" size="sm" onClick={() => setAddingAdoption(false)}>
                    {t("Cancel")}
                  </Button>
                  <Button
                    size="sm"
                    disabled={adopterId === null || addAdoption.isPending}
                    onClick={() =>
                      addAdoption.mutate(
                        { adopterId: adopterId!, notes: adoptionNotes },
                        {
                          onSuccess: () => {
                            setAddingAdoption(false)
                            setAdopterId(null)
                            setAdoptionNotes("")
                          },
                        }
                      )
                    }
                  >
                    {t("Save adoption")}
                  </Button>
                </div>
              </div>
            )}
          </Section>

          <Separator />

          <Section title={t("Your data")}>
            {item.manual && (
              <div className="grid gap-2">
                <Label htmlFor="ts-name">{t("Name")}</Label>
                <Input id="ts-name" value={name} onChange={(e) => setName(e.target.value)} />
              </div>
            )}
            <div className="grid gap-2">
              <Label htmlFor="ts-tags">{t("Tags (comma separated)")}</Label>
              <Input
                id="ts-tags"
                value={tags}
                disabled={onClient}
                onChange={(e) => setTags(e.target.value)}
                placeholder={t("Personal Release, 4K")}
              />
              {onClient && (
                <span className="text-muted-foreground text-xs">
                  {t("The torrent is on a client: change its tags in qBittorrent and bookrr reads them on sync.")}
                </span>
              )}
            </div>
            <div className="grid gap-2">
              <Label htmlFor="ts-tmdb">{t("TMDB id")}</Label>
              <Input
                id="ts-tmdb"
                inputMode="numeric"
                className="tabular-nums"
                value={tmdbId}
                aria-invalid={!tmdbValid}
                onChange={(e) => setTmdbId(e.target.value)}
              />
              <span className="text-muted-foreground text-xs">
                {t("Only for a film or a series whose upload has no id, or a wrong one: it is the number in its address on themoviedb.org (for a season, the one of the series). Used for the archived lists (Settings); empty, the id of the upload is used.")}
              </span>
            </div>
            <div className="grid gap-2">
              <Label htmlFor="ts-notes">{t("Notes")}</Label>
              <Textarea id="ts-notes" value={notes} onChange={(e) => setNotes(e.target.value)} />
            </div>
            <div className="flex items-center gap-2">
              <Switch
                id="ts-personal"
                checked={item.personalRelease}
                disabled={onClient}
                onCheckedChange={(v) => update.mutate({ personalRelease: v })}
              />
              <Label htmlFor="ts-personal">{t("Personal Release")}</Label>
              {onClient && <span className="text-muted-foreground text-xs">{t("(from the tag on the client)")}</span>}
            </div>
            <div className="flex justify-end">
              <Button
                disabled={!dirty || !tmdbValid || update.isPending}
                onClick={() =>
                  update.mutate({
                    notes,
                    ...(item.manual && name.trim() ? { name: name.trim() } : {}),
                    ...(tagsChanged ? { tags: tagList } : {}),
                    ...(tmdbChanged ? { tmdbId: tmdb } : {}),
                  })
                }
              >
                {t("Save")}
              </Button>
            </div>
          </Section>

          {!onClient && (
            <>
              <Separator />
              <AlertDialog>
                <AlertDialogTrigger asChild>
                  <Button variant="outline" className="text-destructive w-fit">
                    <Trash2 /> {t("Delete from bookrr")}
                  </Button>
                </AlertDialogTrigger>
                <AlertDialogContent>
                  <AlertDialogHeader>
                    <AlertDialogTitle>{t("Delete this torrent?")}</AlertDialogTitle>
                    <AlertDialogDescription>
                      {t("Its moves, adoptions, notes and alerts will be deleted from bookrr too. The files on the disks are not touched.")}
                    </AlertDialogDescription>
                  </AlertDialogHeader>
                  <AlertDialogFooter>
                    <AlertDialogCancel>{t("Cancel")}</AlertDialogCancel>
                    <AlertDialogAction
                      className="bg-destructive hover:bg-destructive/90 text-white"
                      onClick={() => del.mutate(undefined, { onSuccess: onClose })}
                    >
                      {t("Delete")}
                    </AlertDialogAction>
                  </AlertDialogFooter>
                </AlertDialogContent>
              </AlertDialog>
            </>
          )}
        </div>
      </SheetContent>
    </Sheet>
  )
}
