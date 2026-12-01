import { useEffect, useMemo, useState } from "react"
import { HandHeart, Pencil, Plus, Search, Trash2, X } from "lucide-react"

import { AdopterFormDialog } from "@/components/adopter-form-dialog"
import { PersonalBadge } from "@/components/torrent-badges"
import { TorrentSheet } from "@/components/torrent-sheet"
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
import { Button } from "@/components/ui/button"
import { Card, CardAction, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Skeleton } from "@/components/ui/skeleton"
import { api, type Adopter, type Alert, type Torrent } from "@/lib/api"
import { formatBytes } from "@/lib/format"
import { useAction, useAdopters, useTorrents } from "@/lib/queries"
import { t } from "@/lib/i18n"

export function AdoptersPage({ onResolve }: { onResolve: (a: Alert) => void }) {
  const adopters = useAdopters()
  const torrents = useTorrents()
  const [editing, setEditing] = useState<Adopter | null>(null)
  const [open, setOpen] = useState(false)
  const [deleting, setDeleting] = useState<Adopter | null>(null)
  const [adding, setAdding] = useState<Adopter | null>(null)
  const [selected, setSelected] = useState<string | null>(null)
  const del = useAction((id: number) => api.deleteAdopter(id), t("Adopter deleted"))
  const unadopt = useAction((id: number) => api.deleteAdoption(id), t("Adoption removed"))

  const all = useMemo(() => torrents.data ?? [], [torrents.data])
  const byAdopter = useMemo(() => {
    const m = new Map<number, { item: Torrent; adoptionId: number }[]>()
    for (const item of all)
      for (const a of item.adoptions) {
        const list = m.get(a.adopterId) ?? []
        list.push({ item, adoptionId: a.id })
        m.set(a.adopterId, list)
      }
    return m
  }, [all])
  const selectedTorrent = selected ? (all.find((item) => item.hash === selected) ?? null) : null

  return (
    <div className="grid gap-4">
      <div className="flex items-center gap-2">
        <p className="text-muted-foreground text-sm">{t("People who adopted your releases and keep seeding them.")}</p>
        <Button
          className="ml-auto"
          onClick={() => {
            setEditing(null)
            setOpen(true)
          }}
        >
          <Plus /> {t("New adopter")}
        </Button>
      </div>

      {adopters.isLoading && <Skeleton className="h-32 w-full" />}
      {adopters.data?.length === 0 && (
        <Card>
          <CardContent className="text-muted-foreground py-6 text-center text-sm">
            {t("No adopters yet. Add one to pick it on your torrents.")}
          </CardContent>
        </Card>
      )}

      <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        {adopters.data?.map((a) => {
          const adopted = byAdopter.get(a.id) ?? []
          return (
            <Card key={a.id} className="gap-4">
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  <HandHeart className="size-4 text-emerald-600" />
                  {a.name}
                </CardTitle>
                <CardDescription className="break-all">{a.contact || t("No contact")}</CardDescription>
                <CardAction className="flex gap-1">
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    aria-label={t("Edit")}
                    onClick={() => {
                      setEditing(a)
                      setOpen(true)
                    }}
                  >
                    <Pencil />
                  </Button>
                  <Button variant="ghost" size="icon-sm" aria-label={t("Delete")} onClick={() => setDeleting(a)}>
                    <Trash2 />
                  </Button>
                </CardAction>
              </CardHeader>
              <CardContent className="grid gap-3 text-sm">
                <div className="flex items-center gap-2">
                  <span>
                    <span className="font-medium">{a.adoptedCount}</span> {a.adoptedCount === 1 ? "torrent" : "torrents"} · {formatBytes(a.adoptedSize)}
                  </span>
                  <Button size="sm" variant="outline" className="ml-auto" onClick={() => setAdding(a)}>
                    <Plus /> {t("Add torrents")}
                  </Button>
                </div>
                {adopted.length > 0 && (
                  <ul className="max-h-56 divide-y overflow-y-auto rounded-lg border">
                    {adopted.map(({ item, adoptionId }) => (
                      <li key={adoptionId} className="flex items-center gap-1 py-1 pr-1 pl-3">
                        <button
                          type="button"
                          className="min-w-0 flex-1 truncate text-left hover:underline"
                          title={item.name}
                          onClick={() => setSelected(item.hash)}
                        >
                          {item.name}
                        </button>
                        <span className="text-muted-foreground shrink-0 text-xs tabular-nums">{formatBytes(item.size)}</span>
                        <Button
                          variant="ghost"
                          size="icon-sm"
                          className="size-7 shrink-0"
                          aria-label={t("Remove adoption")}
                          onClick={() => unadopt.mutate(adoptionId)}
                        >
                          <X />
                        </Button>
                      </li>
                    ))}
                  </ul>
                )}
                {a.notes && <p className="text-muted-foreground text-xs whitespace-pre-wrap">{a.notes}</p>}
              </CardContent>
            </Card>
          )
        })}
      </div>

      <AdopterFormDialog open={open} adopter={editing} onOpenChange={setOpen} />
      <AddTorrentsDialog adopter={adding} torrents={all} onClose={() => setAdding(null)} />
      <TorrentSheet
        torrent={selectedTorrent}
        onClose={() => setSelected(null)}
        onResolve={onResolve}
        onHashChange={setSelected}
      />
      <AlertDialog open={deleting !== null} onOpenChange={(o) => !o && setDeleting(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{t("Delete the adopter \"")}{deleting?.name}"?</AlertDialogTitle>
            <AlertDialogDescription>
              {deleting?.adoptedCount
                ? t("Their {adoptedCount} adoptions will be removed too.", { adoptedCount: deleting.adoptedCount })
                : t("They have not adopted any torrent.")}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{t("Cancel")}</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive hover:bg-destructive/90 text-white"
              onClick={() => deleting && del.mutate(deleting.id)}
            >
              {t("Delete")}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}

/** Search the known torrents and add them, one click each, to an adopter. */
function AddTorrentsDialog({
  adopter,
  torrents,
  onClose,
}: {
  adopter: Adopter | null
  torrents: Torrent[]
  onClose: () => void
}) {
  const [query, setQuery] = useState("")
  const add = useAction((hash: string) => api.addAdoption(hash, { adopterId: adopter!.id, notes: "" }), t("Adoption added"))

  useEffect(() => {
    if (adopter) setQuery("")
  }, [adopter])

  const results = useMemo(() => {
    if (!adopter) return []
    const q = query.trim().toLowerCase()
    return torrents
      .filter((item) => !item.adoptions.some((a) => a.adopterId === adopter.id))
      .filter((item) => !q || item.name.toLowerCase().includes(q) || item.hash.includes(q))
      .sort((a, b) => Number(b.personalRelease) - Number(a.personalRelease))
      .slice(0, 50)
  }, [adopter, torrents, query])

  return (
    <Dialog open={adopter !== null} onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>{t("Torrents adopted by")} {adopter?.name}</DialogTitle>
          <DialogDescription>{t("Search a torrent and press \"Add\". Your releases are at the top.")}</DialogDescription>
        </DialogHeader>
        <div className="relative">
          <Search className="text-muted-foreground absolute top-1/2 left-2.5 size-4 -translate-y-1/2" />
          <Input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder={t("Search by name or hash…")}
            className="pl-8"
            autoFocus
          />
        </div>
        <ul className="max-h-[50vh] divide-y overflow-y-auto rounded-lg border">
          {results.length === 0 && (
            <li className="text-muted-foreground py-6 text-center text-sm">{t("No torrents to add.")}</li>
          )}
          {results.map((item) => (
            <li key={item.hash} className="flex items-center gap-2 py-1.5 pr-1.5 pl-3 text-sm">
              <span className="min-w-0 flex-1 truncate" title={item.name}>
                {item.name}
              </span>
              {item.personalRelease && <PersonalBadge />}
              <span className="text-muted-foreground shrink-0 text-xs tabular-nums">{formatBytes(item.size)}</span>
              <Button size="sm" variant="outline" disabled={add.isPending} onClick={() => add.mutate(item.hash)}>
                <Plus /> {t("Add")}
              </Button>
            </li>
          ))}
        </ul>
      </DialogContent>
    </Dialog>
  )
}
