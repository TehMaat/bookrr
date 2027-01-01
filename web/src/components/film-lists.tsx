import { useEffect, useState, type ReactNode } from "react"
import { CircleCheck, CirclePause, Eye, ListVideo, LoaderCircle, RefreshCw, Square } from "lucide-react"

import { Alert, AlertDescription } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"
import { api, type ArchivedFilm, type FilmList, type FilmListPreview } from "@/lib/api"
import { formatDate } from "@/lib/format"
import { t, tn } from "@/lib/i18n"
import { useAction, useFilmListPreview, useFilmLists } from "@/lib/queries"

/** The lists of the archived films in the programs configured (#122): state, preview, start and stop. */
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
  const sync = useAction(() => api.syncFilmList(service))
  const stop = useAction(() => api.stopFilmList(service), t("Stopped: what was sent stays in the list"))
  const start = () => sync.mutate(undefined, { onSuccess: () => setPreviewing(false) })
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
      {state.refused.length > 0 && (
        <Names title={tn(state.refused.length, "{n} film refused by {program}", "{n} films refused by {program}", { program: label })} open>
          {state.refused.map((r) => (
            <li key={r.tmdbId}>
              {r.name} <Tmdb id={r.tmdbId} /> <span className="text-muted-foreground">· {r.error}</span>
            </li>
          ))}
        </Names>
      )}
      {state.unknown.length > 0 && (
        <Films
          title={tn(state.unknown.length, "{n} film skipped: {program} does not know it", "{n} films skipped: {program} does not know them", {
            program: label,
          })}
          films={state.unknown}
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
        {list.active ? (
          <Button type="button" size="sm" disabled={state.running || sync.isPending} onClick={start}>
            <RefreshCw /> {t("Update now")}
          </Button>
        ) : (
          // Only from the preview: the user sees what is sent before it is.
          previewing &&
          preview.data &&
          !preview.isFetching && (
            <Button type="button" size="sm" disabled={sync.isPending} onClick={start}>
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
  const toCheck = data.excluded.filter((e) => !e.notFilm)
  const notFilms = data.excluded.filter((e) => e.notFilm)
  return (
    <div className="bg-muted/40 grid gap-2 rounded-md p-3">
      <p className="text-muted-foreground text-xs">
        {t("This is only a preview: nothing was changed in bookrr or in {program}.", { program })}{" "}
        {data.exists
          ? t("The list “{list}” is already there.", { list: data.list })
          : t("The list “{list}” is not there yet: starting creates it.", { list: data.list })}
      </p>
      <Films title={tn(data.add.length, "{n} film to add", "{n} films to add")} films={data.add} open />
      {data.tracks ? (
        <Films
          title={tn(
            data.untracked.length,
            "{n} film to add, putting it first among your films in {program} as “Planning”",
            "{n} films to add, putting them first among your films in {program} as “Planning”",
            { program }
          )}
          films={data.untracked}
          open
        />
      ) : (
        <Films
          title={tn(
            data.untracked.length,
            "{n} film not among yours in {program}: skipped",
            "{n} films not among yours in {program}: skipped",
            { program }
          )}
          films={data.untracked}
          note={t(
            "They enter when you add them to {program}, or with “{option}” turned on. A film it already knows enters anyway.",
            { program, option: t("Add the missing films to Yamtrack") }
          )}
          open
        />
      )}
      <Films title={tn(data.present.length, "{n} film already in the list", "{n} films already in the list")} films={data.present} />
      <Films title={tn(data.remove.length, "{n} film to remove, no longer archived", "{n} films to remove, no longer archived")} films={data.remove} open />
      {toCheck.length > 0 && (
        <Names title={tn(toCheck.length, "{n} archived torrent left out", "{n} archived torrents left out")} open>
          <li className="text-muted-foreground list-none">
            {t("For a film, open the torrent and type its TMDB id: it enters the list.")}
          </li>
          {toCheck.map((e) => (
            <li key={e.hash}>
              {e.name} <span className="text-muted-foreground">· {e.reason}</span>
            </li>
          ))}
        </Names>
      )}
      {notFilms.length > 0 && (
        <Names title={tn(notFilms.length, "{n} archived torrent that is not a film", "{n} archived torrents that are not films")}>
          {notFilms.map((e) => (
            <li key={e.hash}>
              {e.name} {e.category && <span className="text-muted-foreground">· {e.category}</span>}
            </li>
          ))}
        </Names>
      )}
      {data.others > 0 && (
        <p className="text-muted-foreground text-xs">
          {tn(
            data.others,
            "{n} film of the list was not put there by bookrr: it stays.",
            "{n} films of the list were not put there by bookrr: they stay."
          )}
        </p>
      )}
      {active && <p className="text-muted-foreground text-xs">{t("The list is kept up to date by itself: “Update now” does it at once.")}</p>}
    </div>
  )
}

function Films({ title, films, note, open }: { title: string; films: ArchivedFilm[]; note?: string; open?: boolean }) {
  if (films.length === 0) return null
  return (
    <Names title={title} open={open}>
      {note && <li className="text-muted-foreground list-none">{note}</li>}
      {films.map((f) => (
        <li key={f.tmdbId}>
          {f.names[0]} <Tmdb id={f.tmdbId} />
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

function Tmdb({ id }: { id: number }) {
  return (
    <a
      href={`https://www.themoviedb.org/movie/${id}`}
      target="_blank"
      rel="noreferrer"
      className="text-primary underline-offset-2 hover:underline"
    >
      TMDB {id}
    </a>
  )
}
