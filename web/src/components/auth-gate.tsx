import { useEffect, useState, type ReactNode } from "react"
import { useQueryClient } from "@tanstack/react-query"
import { LogIn } from "lucide-react"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { logoUrl } from "@/lib/accent"
import { api, LOGGED_OUT } from "@/lib/api"
import { keys, useAuth } from "@/lib/queries"
import { useTheme } from "@/lib/theme"
import { t } from "@/lib/i18n"

/** Shows the login page instead of bookrr when a login is set and this browser is not in (#119). */
export function AuthGate({ children }: { children: ReactNode }) {
  const auth = useAuth()
  const qc = useQueryClient()
  useEffect(() => {
    // A 401 from any call: the session ended (logged out elsewhere, password changed).
    const onLoggedOut = () => qc.invalidateQueries({ queryKey: keys.auth })
    window.addEventListener(LOGGED_OUT, onLoggedOut)
    return () => window.removeEventListener(LOGGED_OUT, onLoggedOut)
  }, [qc])

  if (auth.isPending) return null
  // An error of the question itself: the pages say what is wrong.
  if (auth.data?.enabled && !auth.data.loggedIn) return <LoginPage />
  return children
}

function LoginPage() {
  const { accent } = useTheme()
  const qc = useQueryClient()
  const [username, setUsername] = useState("")
  const [password, setPassword] = useState("")
  const [error, setError] = useState("")
  const [busy, setBusy] = useState(false)

  const submit = async (e: React.FormEvent) => {
    e.preventDefault()
    setBusy(true)
    setError("")
    try {
      const info = await api.login(username, password)
      qc.setQueryData(keys.auth, info)
      // Everything asked while logged out is asked again.
      qc.invalidateQueries({ predicate: (q) => q.queryKey[0] !== "auth" })
    } catch (err) {
      setError((err as Error).message)
      setPassword("")
    } finally {
      setBusy(false)
    }
  }

  return (
    <main className="bg-muted/30 flex min-h-svh items-center justify-center p-4">
      <form onSubmit={submit} className="bg-card grid w-full max-w-sm gap-5 rounded-xl border p-6 shadow-sm">
        <div className="flex items-center gap-2 font-semibold">
          <img src={logoUrl(accent)} alt="" className="size-9" />
          <span className="text-xl">{t("bookrr")}</span>
        </div>
        <p className="text-muted-foreground text-sm">{t("Log in to use bookrr.")}</p>
        <div className="grid gap-2">
          <Label htmlFor="login-user">{t("Username")}</Label>
          <Input id="login-user" value={username} onChange={(e) => setUsername(e.target.value)} autoComplete="username" autoFocus required />
        </div>
        <div className="grid gap-2">
          <Label htmlFor="login-password">{t("Password")}</Label>
          <Input
            id="login-password"
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            autoComplete="current-password"
            required
          />
        </div>
        {error && (
          <p role="alert" className="text-destructive text-sm">
            {error}
          </p>
        )}
        <Button type="submit" disabled={busy || !username || !password}>
          <LogIn /> {busy ? t("Logging in…") : t("Log in")}
        </Button>
      </form>
    </main>
  )
}
