import { useEffect, useState } from "react"
import { useQueryClient } from "@tanstack/react-query"
import { Lock, LockOpen, LogOut, ShieldCheck } from "lucide-react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Separator } from "@/components/ui/separator"
import { Skeleton } from "@/components/ui/skeleton"
import { api } from "@/lib/api"
import { keys, useAuth } from "@/lib/queries"
import { t } from "@/lib/i18n"

const MIN_PASSWORD = 8

/** Closes the session of this browser: the login page comes back. */
export function useLogout() {
  const qc = useQueryClient()
  return async () => {
    try {
      await api.logout()
    } catch (e) {
      toast.error((e as Error).message)
    }
    // The login page comes back; the data of bookrr is not kept for whoever logs in next.
    await qc.invalidateQueries({ queryKey: keys.auth })
    qc.removeQueries({ predicate: (q) => q.queryKey[0] !== "auth" })
  }
}

/** The login of bookrr (#119): turn it on, change user and password, turn it off, log out. */
export function AccessForm({ open }: { open: boolean }) {
  const auth = useAuth()
  const qc = useQueryClient()
  const logout = useLogout()
  const info = auth.data
  const [username, setUsername] = useState("")
  const [password, setPassword] = useState("")
  const [again, setAgain] = useState("")
  const [current, setCurrent] = useState("")
  const [removeWith, setRemoveWith] = useState("")
  const [busy, setBusy] = useState(false)
  useEffect(() => {
    if (!open) return
    setUsername(info?.username ?? "admin")
    setPassword("")
    setAgain("")
    setCurrent("")
    setRemoveWith("")
  }, [open, info?.username])

  if (auth.isPending) return <Skeleton className="h-40 w-full" />
  if (!info) return <p className="text-destructive text-sm">{t("Loading failed: {message}", { message: auth.error?.message ?? "" })}</p>

  const saved = info.source === "app"
  const short = password !== "" && password.length < MIN_PASSWORD
  const differ = again !== "" && again !== password
  const valid = username.trim() !== "" && password.length >= MIN_PASSWORD && again === password && (!saved || current !== "")

  const run = async (fn: () => Promise<unknown>, done: string) => {
    setBusy(true)
    try {
      const r = await fn()
      if (r && typeof r === "object") qc.setQueryData(keys.auth, r)
      else qc.invalidateQueries({ queryKey: keys.auth })
      toast.success(done)
      setPassword("")
      setAgain("")
      setCurrent("")
      setRemoveWith("")
    } catch (e) {
      toast.error((e as Error).message)
    } finally {
      setBusy(false)
    }
  }

  const cli = (
    <p className="text-muted-foreground text-xs">
      {t("Also from the command line:")} <code className="bg-muted rounded px-1">docker exec -it bookrr bookrr user set admin</code>{" "}
      {t("and, if you lose the password,")} <code className="bg-muted rounded px-1">docker exec bookrr bookrr user reset</code>.
    </p>
  )

  return (
    <div className="grid gap-4">
      <div className="flex items-start gap-2">
        {info.enabled ? <ShieldCheck className="text-primary mt-0.5 size-4 shrink-0" /> : <LockOpen className="text-warning mt-0.5 size-4 shrink-0" />}
        <p className="text-sm">
          {!info.enabled
            ? t("No login: whoever reaches bookrr can use it, and see and change its settings.")
            : t("Login active: you are logged in as {user}.", { user: info.username ?? "" })}
        </p>
      </div>

      {info.source === "env" ? (
        <p className="text-muted-foreground flex items-start gap-1.5 text-sm">
          <Lock className="mt-0.5 size-3.5 shrink-0" />
          {t("Set by the environment variables BOOKRR_AUTH_USER and BOOKRR_AUTH_PASSWORD (or BOOKRR_AUTH_PASSWORD_HASH): remove them from the docker-compose to change it here.")}
        </p>
      ) : (
        <form
          className="grid gap-3"
          onSubmit={(e) => {
            e.preventDefault()
            if (!valid) return
            run(
              () => api.setUser({ username: username.trim(), password, currentPassword: saved ? current : undefined }),
              saved ? t("Login changed: the other sessions are closed") : t("Login active")
            )
          }}
        >
          <h3 className="text-sm font-semibold">{saved ? t("Change user or password") : t("Turn on the login")}</h3>
          <div className="grid gap-3 sm:grid-cols-2">
            <div className="grid content-start gap-1.5">
              <Label htmlFor="access-user">{t("Username")}</Label>
              <Input id="access-user" value={username} onChange={(e) => setUsername(e.target.value)} autoComplete="username" />
            </div>
            <div />
            <div className="grid content-start gap-1.5">
              <Label htmlFor="access-password">{saved ? t("New password") : t("Password")}</Label>
              <Input
                id="access-password"
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                autoComplete="new-password"
                aria-invalid={short}
              />
              <p className="text-muted-foreground text-xs">{t("At least {n} characters.", { n: MIN_PASSWORD })}</p>
            </div>
            <div className="grid content-start gap-1.5">
              <Label htmlFor="access-again">{t("Password again")}</Label>
              <Input
                id="access-again"
                type="password"
                value={again}
                onChange={(e) => setAgain(e.target.value)}
                autoComplete="new-password"
                aria-invalid={differ}
              />
              {differ && <p className="text-destructive text-xs">{t("The two passwords are different.")}</p>}
            </div>
            {saved && (
              <div className="grid content-start gap-1.5">
                <Label htmlFor="access-current">{t("Current password")}</Label>
                <Input id="access-current" type="password" value={current} onChange={(e) => setCurrent(e.target.value)} autoComplete="current-password" />
              </div>
            )}
          </div>
          <div className="flex justify-end">
            <Button type="submit" disabled={!valid || busy}>
              {saved ? t("Save") : t("Turn on the login")}
            </Button>
          </div>
        </form>
      )}

      {saved && (
        <>
          <Separator />
          <form
            className="grid gap-3"
            onSubmit={(e) => {
              e.preventDefault()
              if (removeWith) run(() => api.removeUser(removeWith), t("Login turned off: bookrr is open"))
            }}
          >
            <h3 className="text-sm font-semibold">{t("Turn off the login")}</h3>
            <div className="flex flex-wrap items-end gap-3">
              <div className="grid min-w-56 flex-1 gap-1.5">
                <Label htmlFor="access-remove">{t("Current password")}</Label>
                <Input id="access-remove" type="password" value={removeWith} onChange={(e) => setRemoveWith(e.target.value)} autoComplete="current-password" />
              </div>
              <Button type="submit" variant="destructive" disabled={!removeWith || busy}>
                {t("Turn off")}
              </Button>
            </div>
          </form>
        </>
      )}

      {info.session && (
        <>
          <Separator />
          <div className="flex flex-wrap items-center justify-between gap-3">
            <p className="text-muted-foreground text-sm">{t("Close the session of this browser.")}</p>
            <Button type="button" variant="outline" onClick={logout}>
              <LogOut /> {t("Log out")}
            </Button>
          </div>
        </>
      )}
      {info.source !== "env" && cli}
    </div>
  )
}
