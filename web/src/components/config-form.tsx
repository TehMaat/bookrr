import { useEffect, useState } from "react"
import { Lock, PlugZap, X } from "lucide-react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Skeleton } from "@/components/ui/skeleton"
import { Switch } from "@/components/ui/switch"
import { api, type ConfigGroup, type ConfigOption, type ConfigService, type ConfigValues } from "@/lib/api"
import { useAction, useConfig } from "@/lib/queries"
import { t } from "@/lib/i18n"

/** The connections each group can try, with the label of their button. */
const tests: Record<ConfigGroup, { service: ConfigService; label: string }[]> = {
  general: [],
  unit3d: [{ service: "unit3d", label: t("Test the tracker") }],
  arr: [
    { service: "radarr", label: t("Test Radarr") },
    { service: "sonarr", label: t("Test Sonarr") },
  ],
  lists: [
    { service: "scrob", label: t("Test Scrob") },
    { service: "yamtrack", label: t("Test Yamtrack") },
  ],
}

/** An option on or off, as bookrr reads it from the environment too. */
const isOn = (v: string) => ["1", "t", "true"].includes(v.trim().toLowerCase())

/** What the form holds for an option: the value typed and, for a secret, whether it is to be removed. */
type Field = { value: string; clear: boolean }

const toForm = (opts: ConfigOption[]) =>
  Object.fromEntries(opts.map((o) => [o.key, { value: o.secret ? "" : o.value, clear: false }])) as Record<string, Field>

/** The options changed: a secret only when retyped or removed. */
function changes(opts: ConfigOption[], form: Record<string, Field>): ConfigValues {
  const out: ConfigValues = {}
  for (const o of opts) {
    const f = form[o.key]
    if (!f || o.locked) continue
    if (o.secret) {
      if (f.clear) out[o.key] = ""
      else if (f.value.trim()) out[o.key] = f.value.trim()
    } else if (f.value.trim() !== o.value) out[o.key] = f.value.trim()
  }
  return out
}

/** The options of the configuration of a group, with their connection tests. */
export function ConfigForm({ group, open }: { group: ConfigGroup; open: boolean }) {
  const config = useConfig(open)
  const opts = (config.data?.options ?? []).filter((o) => o.group === group)
  const [form, setForm] = useState<Record<string, Field>>({})
  useEffect(() => {
    if (open && config.data) setForm(toForm(config.data.options.filter((o) => o.group === group)))
  }, [open, config.data, group])

  const values = changes(opts, form)
  const changed = Object.keys(values).length > 0
  const save = useAction(() => api.saveConfig(values), t("Configuration saved and applied"))
  const [testing, setTesting] = useState<ConfigService | null>(null)
  const test = async (service: ConfigService) => {
    setTesting(service)
    try {
      const r = await api.testConfig(service, values)
      if (r.ok) toast.success(r.message ?? t("Connection successful"))
      else toast.error(t("Connection failed"), { description: r.error })
    } catch (e) {
      toast.error((e as Error).message)
    } finally {
      setTesting(null)
    }
  }
  // A saved key goes only to its saved address: when that changes, the key is to be typed again.
  const movedAddress = (key: string) => {
    const url = key.replace(/_API_KEY$/, "_URL")
    return url !== key && !!values[url]
  }
  const set = (key: string, f: Partial<Field>) => setForm((s) => ({ ...s, [key]: { ...s[key], ...f } }))

  if (config.isLoading) return <Skeleton className="h-40 w-full" />
  if (config.isError) return <p className="text-destructive text-sm">{t("Loading failed: {message}", { message: config.error.message })}</p>

  return (
    <form
      className="grid gap-4"
      onSubmit={(e) => {
        e.preventDefault()
        if (changed) save.mutate(undefined)
      }}
    >
      {opts.map((o) => {
        const f = form[o.key] ?? { value: "", clear: false }
        return (
          <div key={o.key} className="grid gap-1.5">
            <div className="flex flex-wrap items-baseline gap-x-2">
              <Label htmlFor={o.key}>{t(o.label)}</Label>
              <code className="text-muted-foreground text-[11px]">{o.key}</code>
            </div>
            {o.bool ? (
              <Switch
                id={o.key}
                disabled={o.locked}
                checked={isOn(o.locked ? o.value : f.value)}
                // Off is the default: nothing to keep.
                onCheckedChange={(on) => set(o.key, { value: on ? "true" : "" })}
              />
            ) : (
              <div className="flex items-center gap-2">
                <Input
                  id={o.key}
                  type={o.secret ? "password" : "text"}
                  autoComplete="off"
                  disabled={o.locked || f.clear}
                  value={o.locked && !o.secret ? o.value : f.value}
                  placeholder={
                    o.secret
                      ? o.locked
                        ? t("set by the environment")
                        : f.clear
                          ? t("will be removed")
                          : o.set && movedAddress(o.key)
                            ? t("new address: type it again")
                            : o.set
                              ? t("set: leave empty to keep it")
                              : ""
                      : o.default
                  }
                  onChange={(e) => set(o.key, { value: e.target.value })}
                />
                {o.secret && o.set && !o.locked && (
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon-sm"
                    aria-label={f.clear ? t("Keep") : t("Remove")}
                    title={f.clear ? t("Keep") : t("Remove")}
                    onClick={() => set(o.key, { clear: !f.clear, value: "" })}
                  >
                    <X />
                  </Button>
                )}
              </div>
            )}
            <p className="text-muted-foreground text-xs">
              {o.locked && (
                <span className="text-foreground mr-1 inline-flex items-center gap-1">
                  <Lock className="size-3" /> {t("Set by the environment variable: remove it from the docker-compose to change it.")}
                </span>
              )}
              {t(o.help)}
            </p>
          </div>
        )
      })}
      <div className="flex flex-wrap items-center gap-2">
        {tests[group].map((item) => (
          <Button key={item.service} type="button" variant="outline" disabled={testing !== null} onClick={() => test(item.service)}>
            <PlugZap /> {testing === item.service ? t("Testing…") : item.label}
          </Button>
        ))}
        <Button type="submit" className="ml-auto" disabled={!changed || save.isPending}>
          {save.isPending ? "Applying…" : t("Save")}
        </Button>
      </div>
    </form>
  )
}
