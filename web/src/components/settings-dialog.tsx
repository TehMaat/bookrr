import { useEffect, useState } from "react"
import { Archive, ArrowRightLeft, Download, FileDown } from "lucide-react"

import { ConfigForm } from "@/components/config-form"
import { Button } from "@/components/ui/button"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Switch } from "@/components/ui/switch"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { api, type ConfigGroup, type Settings } from "@/lib/api"
import { useAction, useClients, useInfo, useSettings } from "@/lib/queries"
import { t } from "@/lib/i18n"

type ArchiveFields = Pick<Settings, "archiveMinSeeders" | "archiveMinCompleted" | "archiveDays">

const MAX_DAYS = 3650

const fields: { key: keyof ArchiveFields; label: string; hint: string; max?: number }[] = [
  { key: "archiveMinSeeders", label: t("Other seeders"), hint: t("Seeders on the tracker minus your clients seeding it complete.") },
  { key: "archiveMinCompleted", label: t("Completed"), hint: t("Completed downloads on the tracker.") },
  { key: "archiveDays", label: t("Days in a row"), hint: t("How long both thresholds must hold; 0 = right away."), max: MAX_DAYS },
]

/** The groups of the options of the configuration, after the archive rule. */
const groups: { group: ConfigGroup; label: string; intro: string }[] = [
  { group: "general", label: t("General"), intro: t("Releases, how often to read clients and buckets, and logs.") },
  { group: "unit3d", label: t("Tracker"), intro: t("The UNIT3D tracker: hashes of torrents added without one, release history, archivable.") },
  { group: "missing", label: t("Missing"), intro: t("TMDB and MDBList, for missing seasons, sagas and collections.") },
  { group: "prowlarr", label: t("Prowlarr"), intro: t("The best existing version of your uploaded films.") },
  {
    group: "arr",
    label: t("Radarr / Sonarr"),
    intro: t("When you archive torrents on a disk from its listing, the films are deleted from Radarr and the episodes from Sonarr."),
  },
]

const toForm = (s: ArchiveFields) => ({
  archiveMinSeeders: String(s.archiveMinSeeders),
  archiveMinCompleted: String(s.archiveMinCompleted),
  archiveDays: String(s.archiveDays),
})

/** A whole number from 0 to max, or null. */
function parse(v: string, max = Number.MAX_SAFE_INTEGER) {
  if (!/^\d+$/.test(v.trim())) return null
  const n = Number(v)
  return n <= max ? n : null
}

export function SettingsDialog({ open, onOpenChange }: { open: boolean; onOpenChange: (o: boolean) => void }) {
  const settings = useSettings()
  const info = useInfo()
  const [form, setForm] = useState<Record<keyof ArchiveFields, string>>(() => toForm(settings.data ?? defaults))
  useEffect(() => {
    if (open && settings.data) setForm(toForm(settings.data))
  }, [open, settings.data])

  const values = Object.fromEntries(fields.map((f) => [f.key, parse(form[f.key], f.max)])) as Record<
    keyof ArchiveFields,
    number | null
  >
  const valid = fields.every((f) => values[f.key] !== null)
  const changed = !!settings.data && fields.some((f) => values[f.key] !== settings.data[f.key])
  const save = useAction(() => api.saveSettings(values as ArchiveFields), t("Settings saved"))

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>{t("Settings")}</DialogTitle>
          <DialogDescription>
            {t("They apply to the whole bookrr instance, right away, without a restart. Options set as environment variables in the docker-compose take precedence and can't be changed here.")}
          </DialogDescription>
        </DialogHeader>
        <Tabs defaultValue="archive">
          <TabsList className="h-auto w-full flex-wrap">
            <TabsTrigger value="archive">{t("Archivable")}</TabsTrigger>
            <TabsTrigger value="plan">{t("Plan")}</TabsTrigger>
            {groups.map((g) => (
              <TabsTrigger key={g.group} value={g.group}>
                {g.label}
              </TabsTrigger>
            ))}
          </TabsList>
          <TabsContent value="archive" className="pt-2">
            <form
              className="grid gap-4"
              onSubmit={(e) => {
                e.preventDefault()
                if (valid && changed) save.mutate(undefined)
              }}
            >
              <section className="grid gap-3">
                <div className="flex items-center gap-2">
                  <Archive className="text-muted-foreground size-4" />
                  <h3 className="text-sm font-semibold">{t("Archivable releases")}</h3>
                </div>
                <p className="text-muted-foreground text-sm">
                  {t("One of your releases still on a client is archivable when others are already seeding it: you can remove it from the clients and archive it. Find them with the \"Archivable\" filter in Torrents and Releases.")}
                  {info.data && !info.data.unit3d && t(" Needs a UNIT3D tracker to be configured.")}
                </p>
                <div className="grid gap-3 sm:grid-cols-3">
                  {fields.map((f) => (
                    <div key={f.key} className="grid content-start gap-1.5">
                      <Label htmlFor={f.key}>{t("{label} (min.)", { label: f.label })}</Label>
                      <Input
                        id={f.key}
                        type="number"
                        inputMode="numeric"
                        min={0}
                        max={f.max}
                        step={1}
                        value={form[f.key]}
                        onChange={(e) => setForm((s) => ({ ...s, [f.key]: e.target.value }))}
                        aria-invalid={values[f.key] === null}
                        className="tabular-nums"
                      />
                      <p className="text-muted-foreground text-xs">{f.hint}</p>
                    </div>
                  ))}
                </div>
              </section>
              <div className="flex justify-end">
                <Button type="submit" disabled={!valid || !changed || save.isPending}>
                  {t("Save")}
                </Button>
              </div>
            </form>
          </TabsContent>
          <TabsContent value="plan" className="grid gap-6 pt-2">
            <PlanSettings open={open} />
            <MoveToWayfinderr />
          </TabsContent>
          {groups.map((g) => (
            <TabsContent key={g.group} value={g.group} className="grid gap-4 pt-2">
              <p className="text-muted-foreground text-sm">{g.intro}</p>
              <ConfigForm group={g.group} open={open} />
            </TabsContent>
          ))}
        </Tabs>
        <DialogFooter>
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
            {t("Close")}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

const defaults: ArchiveFields = { archiveMinSeeders: 1, archiveMinCompleted: 1, archiveDays: 0 }

/** The client the .torrent files of the plan go to without asking. */
function PlanSettings({ open }: { open: boolean }) {
  const settings = useSettings()
  const clients = useClients()
  const [clientId, setClientId] = useState("0")
  useEffect(() => {
    if (open && settings.data) setClientId(String(settings.data.planClientId))
  }, [open, settings.data])
  const save = useAction(() => api.saveSettings({ planClientId: Number(clientId) }), t("Settings saved"))
  const changed = !!settings.data && Number(clientId) !== settings.data.planClientId
  const list = clients.data ?? []
  // A default client removed in the meantime still shows, to be changed.
  const missing = clientId !== "0" && !list.some((c) => String(c.id) === clientId)
  return (
    <form
      className="grid gap-4"
      onSubmit={(e) => {
        e.preventDefault()
        if (changed) save.mutate(undefined)
      }}
    >
      <section className="grid gap-3">
        <div className="flex items-center gap-2">
          <Download className="text-muted-foreground size-4" />
          <h3 className="text-sm font-semibold">{t("Downloads of the plan")}</h3>
        </div>
        <p className="text-muted-foreground text-sm">
          {t("The client the .torrent files loaded in the plan go to when you press Download. With \"Ask every time\" you choose it each time, with category, tags and folder under Advanced.")}
        </p>
        <div className="grid max-w-sm gap-1.5">
          <Label>{t("Default client")}</Label>
          <Select value={clientId} onValueChange={setClientId}>
            <SelectTrigger className="w-full">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="0">{t("Ask every time")}</SelectItem>
              {list.map((c) => (
                <SelectItem key={c.id} value={String(c.id)}>
                  {c.name}
                  {!c.enabled && " (disabled)"}
                </SelectItem>
              ))}
              {missing && <SelectItem value={clientId}>{t("Removed client")}</SelectItem>}
            </SelectContent>
          </Select>
        </div>
      </section>
      <div className="flex justify-end">
        <Button type="submit" disabled={!changed || save.isPending}>
          {t("Save")}
        </Button>
      </div>
    </form>
  )
}

/**
 * The move of the plan and of the missing films to Wayfinderr (#109): their
 * export for Wayfinderr to import, and the switch that turns them off here.
 */
function MoveToWayfinderr() {
  const settings = useSettings()
  const moved = settings.data?.planMoved ?? false
  const toggle = useAction(
    (on: boolean) => api.setPlanMoved(on),
    moved ? t("Plan and missing films back on") : t("Plan and missing films switched off"),
  )
  return (
    <section className="grid gap-3 border-t pt-4">
      <div className="flex items-center gap-2">
        <ArrowRightLeft className="text-muted-foreground size-4" />
        <h3 className="text-sm font-semibold">{t("Move to Wayfinderr")}</h3>
      </div>
      <p className="text-muted-foreground text-sm">
        {t("Download the plan and the missing films (films, notes, versions, .torrent files, merges, marks, minimum qualities, lists, banned groups) and import the file in Wayfinderr. Then switch on \"Plan moved\": here the plan and the missing films stop (no checks, no Prowlarr searches, nothing sent to Wayfinderr) and their pages become read only. Switched off, everything starts again.")}
      </p>
      <div className="flex flex-wrap items-center gap-4">
        <Button variant="outline" asChild>
          <a href={api.exportPlanUrl} download>
            <FileDown /> {t("Export plan and missing films")}
          </a>
        </Button>
        <Label className="flex items-center gap-2 font-normal">
          <Switch
            checked={moved}
            disabled={!settings.data || toggle.isPending}
            onCheckedChange={(on) => toggle.mutate(on)}
          />
          {t("Plan moved")}
        </Label>
      </div>
    </section>
  )
}
