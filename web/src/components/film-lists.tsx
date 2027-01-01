import { useEffect, useState, type ReactNode } from "react"
import { CircleCheck, CirclePause, Eye, ListVideo, LoaderCircle, RefreshCw, Square } from "lucide-react"

import { Alert, AlertDescription } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"
import { api, type ArchivedTitle, type FilmList, type FilmListPreview } from "@/lib/api"
import { formatDate } from "@/lib/format"
import { t, tn } from "@/lib/i18n"
import { useAction, useFilmListPreview, useFilmLists } from "@/lib/queries"

/** The lists of the archived films and seasons in the programs configured (#122, #124): state, preview, start and stop. */
export function FilmLists({ open }: { open: boolean }) {
  const lists = useFilmLists(open)
  if (lists.isLoading) return <Skeleton className="h-24 w-full" />
  if (lists.isError) return <p className="text-destructive text-sm">{t("Loading failed: {message}", { message: lists.error.message })}</p>
  if (!lists.data?.lists.length) {
    return <p className="text-muted-foreground text-sm">{t("Save the address and the API key to see the preview here.")}</p>
  }
  return lists.data.lists.map((l) => <ListCard key={l.service} list={l} open={open} />)
}

function ListCard({ list, open }: { list: FilmList; open: boolean }) {
  const { service, label, state } = list
  const [previewing, setPreviewing] = useState(false)
  useEffect(() => {
    if (!open) setPreviewing(false)
  }, [open])
  const preview = useFilmListPreview(service, open && previewing)
  const sync = useAction((seasons: boolean) => api.syncFilmList(service, seasons))
  const stop = useAction(() => api.stopFilmList(service), t("Stopped: what was sent stays in the list"))
  const start = (seasons: boolean) => sync.mutate(seasons, { onSuccess: () => setPreviewing(false) })
  const waiting = list.active && list.newSeasons > 0
  const StateIcon = state.running ? LoaderCircle : list.active ? CircleCheck : CirclePause

  return (
    <section className="grid gap-3 rounded-lg border p-3 text-sm" aria-label={label}>
      <div className="flex flex-wrap items-center gap-2">
        <ListVideo className="text-muted-foreground size-4" />
        <h3 className="font-semibold">{t("“{list}” in {program}", { list: list.list, program: label })}</h3>
        <span className="text-muted-foreground ml-auto inline-flex items-center gap-1.5 text-xs">
          <StateIcon className={state.running ? "size-3.5 animate-spin" : list.active ? "text-primary size-3.5" : "size-3.5"} />
          {state.running
            ? state.total > 0
              ? t("Sending: {done} of {total}", { done: state.done, total: state.total })
              : t("Comparing…")
            : list.active
              ? t("Kept up to date")
              : t("Not started: nothing is sent")}
        </span>
      </div>

      {state.lastRunAt && (
        <p className="text-muted-foreground text-xs">
          {t("Last time: {date}", { date: formatDate(state.lastRunAt) })}
          {state.lastResult && ` · ${state.lastResult}`}
        </p>
      )}
      {state.lastError && (
        <Alert variant="destructive">
          <AlertDescription>
            {state.lastError}
            {list.active && ` · ${t("bookrr tries again in a few minutes.")}`}
          </AlertDescription>
        </Alert>
      )}
      {waiting && (
        <Alert>
          <AlertDescription>
            {tn(
              list.newSeasons,
              "{n} archived season is waiting: this list was started with the films alone. Open the preview to add it.",
              "{n} archived seasons are waiting: this list was started with the films alone. Open the preview to add them."
            )}
          </AlertDescription>
        </Alert>
      )}
      {state.refused.length > 0 && (
        <Names title={tn(state.refused.length, "{n} title refused by {program}", "{n} titles refused by {program}", { program: label })} open>
          {state.refused.map((r) => (
            <li key={`${r.tmdbId}/${r.season}`}>
              {r.name} <Tmdb title={r} /> <span className="text-muted-foreground">· {r.error}</span>
            </li>
          ))}
        </Names>
      )}
      {state.unknown.length > 0 && (
        <Titles
          title={tn(state.unknown.length, "{n} title skipped: {program} does not know it", "{n} titles skipped: {program} does not know them", {
            program: label,
          })}
          titles={state.unknown}
        />
      )}

      {previewing && (
        <PreviewPanel
          active={list.active}
          program={label}
          loading={preview.isFetching}
          error={preview.error?.message}
          data={preview.data}
        />
      )}

      <div className="flex flex-wrap justify-end gap-2">
        {list.active && (
          <Button type="button" variant="outline" size="sm" className="mr-auto" disabled={stop.isPending} onClick={() => stop.mutate(undefined)}>
            <Square /> {t("Stop")}
          </Button>
        )}
        <Button
          type="button"
          variant="outline"
          size="sm"
          disabled={preview.isFetching}
          onClick={() => (previewing ? preview.refetch() : setPreviewing(true))}
        >
          <Eye /> {preview.isFetching ? t("Comparing…") : t("Preview")}
        </Button>
        {waiting && previewing && preview.data && !preview.isFetching && (
          <Button type="button" size="sm" disabled={state.running || sync.isPending} onClick={() => start(true)}>
            <ListVideo /> {t("Add the seasons too")}
          </Button>
        )}
        {list.active ? (
          <Button type="button" variant={waiting && previewing ? "outline" : "default"} size="sm" disabled={state.running || sync.isPending} onClick={() => start(false)}>
            <RefreshCw /> {t("Update now")}
          </Button>
        ) : (
          // Only from the preview: the user sees what is sent before it is.
          previewing &&
          preview.data &&
          !preview.isFetching && (
            <Button type="button" size="sm" disabled={sync.isPending} onClick={() => start(true)}>
              <ListVideo /> {preview.data.exists ? t("Start") : t("Create the list and start")}
            </Button>
          )
        )}
      </div>
    </section>
  )
}

function PreviewPanel({
  active,
  program,
  loading,
  error,
  data,
}: {
  active: boolean
  program: string
  loading: boolean
  error?: string
  data?: FilmListPreview
}) {
  if (loading) return <Skeleton className="h-28 w-full" />
  if (error) {
    return (
      <Alert variant="destructive">
        <AlertDescription>{error}</AlertDescription>
      </Alert>
    )
  }
  if (!data) return null
  const toCheck = data.excluded.filter((e) => e.fixable)
  const others = data.excluded.filter((e) => !e.fixable)
  return (
    <div className="bg-muted/40 grid gap-2 rounded-md p-3">
      <p className="text-muted-foreground text-xs">
        {t("This is only a preview: nothing was changed in bookrr or in {program}.", { program })}{" "}
        {data.exists
          ? t("The list “{list}” is already there.", { list: data.list })
          : t("The list “{list}” is not there yet: starting creates it.", { list: data.list })}
      </p>
      <Titles title={tn(data.add.length, "{n} title to add", "{n} titles to add")} titles={data.add} open />
      {data.tracks ? (
        <Titles
          title={tn(
            data.untracked.length,
            "{n} title to add, putting it first among yours in {program} as “Planning”",
            "{n} titles to add, putting them first among yours in {program} as “Planning”",
            { program }
          )}
          titles={data.untracked}
          open
        />
      ) : (
        <Titles
          title={tn(
            data.untracked.length,
            "{n} title not among yours in {program}: skipped",
            "{n} titles not among yours in {program}: skipped",
            { program }
          )}
          titles={data.untracked}
          note={t(
            "They enter when you add them to {program}, or with “{option}” turned on. What it already knows enters anyway.",
            { program, option: t("Add what is missing to Yamtrack") }
          )}
          open
        />
      )}
      <Titles title={tn(data.present.length, "{n} title already in the list", "{n} titles already in the list")} titles={data.present} />
      <Titles title={tn(data.remove.length, "{n} title to remove, no longer archived", "{n} titles to remove, no longer archived")} titles={data.remove} open />
      {toCheck.length > 0 && (
        <Names title={tn(toCheck.length, "{n} archived torrent left out", "{n} archived torrents left out")} open>
          <li className="text-muted-foreground list-none">
            {t("For a film or a season, open the torrent and type the TMDB id of the film or of the series: it enters the list.")}
          </li>
          {toCheck.map((e) => (
            <li key={e.hash}>
              {e.name} <span className="text-muted-foreground">· {e.reason}</span>
            </li>
          ))}
        </Names>
      )}
      {others.length > 0 && (
        <Names title={tn(others.length, "{n} archived torrent that does not enter the list", "{n} archived torrents that do not enter the list")}>
          {others.map((e) => (
            <li key={e.hash}>
              {e.name} <span className="text-muted-foreground">· {[e.category, e.reason].filter(Boolean).join(" · ")}</span>
            </li>
          ))}
        </Names>
      )}
      {data.others > 0 && (
        <p className="text-muted-foreground text-xs">
          {tn(
            data.others,
            "{n} title of the list was not put there by bookrr: it stays.",
            "{n} titles of the list were not put there by bookrr: they stay."
          )}
        </p>
      )}
      {active && <p className="text-muted-foreground text-xs">{t("The list is kept up to date by itself: “Update now” does it at once.")}</p>}
    </div>
  )
}

function Titles({ title, titles, note, open }: { title: string; titles: ArchivedTitle[]; note?: string; open?: boolean }) {
  if (titles.length === 0) return null
  return (
    <Names title={title} open={open}>
      {note && <li className="text-muted-foreground list-none">{note}</li>}
      {titles.map((f) => (
        <li key={`${f.tmdbId}/${f.season}`}>
          {f.names[0]} {f.season >= 0 && <span className="text-muted-foreground">· {t("season {n}", { n: f.season })} </span>}
          <Tmdb title={f} />
          {f.names.length > 1 && <span className="text-muted-foreground"> · {t("{n} copies", { n: f.names.length })}</span>}
        </li>
      ))}
    </Names>
  )
}

/** A list of names that opens and closes, scrolling when it is long. */
function Names({ title, open, children }: { title: string; open?: boolean; children: ReactNode }) {
  return (
    <details open={open}>
      <summary className="cursor-pointer font-medium">{title}</summary>
      <ul className="mt-1 grid max-h-48 list-disc gap-0.5 overflow-y-auto pl-5 text-xs break-words [overflow-wrap:anywhere]">{children}</ul>
    </details>
  )
}

function Tmdb({ title: { tmdbId, season } }: { title: { tmdbId: number; season: number } }) {
  return (
    <a
      href={`https://www.themoviedb.org/${season >= 0 ? `tv/${tmdbId}/season/${season}` : `movie/${tmdbId}`}`}
      target="_blank"
      rel="noreferrer"
      className="text-primary underline-offset-2 hover:underline"
    >
      TMDB {tmdbId}
    </a>
  )
}
