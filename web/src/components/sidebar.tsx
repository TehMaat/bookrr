import { useState } from "react"
import { Check, Languages, Laptop, LogOut, Moon, Palette, RefreshCw, Settings, Sun } from "lucide-react"
import { toast } from "sonner"

import { useLogout } from "@/components/access-form"
import { SettingsDialog } from "@/components/settings-dialog"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip"
import { accents, logoUrl } from "@/lib/accent"
import { api } from "@/lib/api"
import { formatRelative } from "@/lib/format"
import { useAction, useAuth, useInfo, useSyncState } from "@/lib/queries"
import { useTheme } from "@/lib/theme"
import { cn } from "@/lib/utils"
import { chooseLang, lang, t, type Lang } from "@/lib/i18n"

export type NavItem = { id: string; label: string; icon: React.ElementType; count?: number }

/** Logo and menu of the pages on the left side; sync, preferences and version at the bottom. */
export function Sidebar({ items, active, onSelect }: { items: NavItem[]; active: string; onSelect: (id: string) => void }) {
  const { accent } = useTheme()

  return (
    <div className="flex h-full flex-col">
      <div className="flex h-16 shrink-0 items-center gap-2 border-b px-4 font-semibold">
        <img src={logoUrl(accent)} alt="" className="size-8" />
        <span className="text-lg">{t("bookrr")}</span>
      </div>
      <nav className="grid gap-1 overflow-y-auto p-3">
        {items.map((it) => (
          <button
            key={it.id}
            type="button"
            onClick={() => onSelect(it.id)}
            aria-current={it.id === active ? "page" : undefined}
            className={cn(
              "text-muted-foreground hover:bg-accent hover:text-foreground flex h-9 cursor-pointer items-center gap-2.5 rounded-md px-3 text-sm font-medium transition-colors [&_svg]:size-4 [&_svg]:shrink-0",
              it.id === active && "bg-primary/10 text-primary hover:bg-primary/15 hover:text-primary"
            )}
          >
            <it.icon />
            {it.label}
            {!!it.count && (
              <Badge variant="warning" className="ml-auto px-1.5">
                {it.count}
              </Badge>
            )}
          </button>
        ))}
      </nav>
      <SidebarFooter />
    </div>
  )
}

// Each language in its own name, as language pickers usually show them.
const LANG_NAMES: [Lang, string][] = [
  ["en", "English"],
  ["it", "Italiano"],
]

function SidebarFooter() {
  const { setTheme, accent, setAccent } = useTheme()
  const info = useInfo()
  const auth = useAuth()
  const logout = useLogout()
  const sync = useSyncState()
  const syncNow = useAction(() => api.syncNow())
  const running = sync.data?.running || syncNow.isPending
  const [settingsOpen, setSettingsOpen] = useState(false)

  return (
    <div className="mt-auto grid gap-2 border-t p-3">
      <Tooltip>
        <TooltipTrigger asChild>
          <span className="text-muted-foreground px-1 text-xs">{t("Sync")} {formatRelative(sync.data?.lastRunAt)}</span>
        </TooltipTrigger>
        <TooltipContent side="right">{sync.data?.lastResult || t("No sync yet")}</TooltipContent>
      </Tooltip>
      <Button
        variant="outline"
        size="sm"
        disabled={running}
        onClick={() =>
          syncNow.mutate(undefined, { onSuccess: (r) => toast.success(t("Sync complete"), { description: r.result }) })
        }
      >
        <RefreshCw className={cn(running && "animate-spin")} />
        {t("Sync now")}
      </Button>
      <div className="flex items-center gap-1">
        <Tooltip>
          <TooltipTrigger asChild>
            <Button variant="ghost" size="icon-sm" aria-label={t("Settings")} onClick={() => setSettingsOpen(true)}>
              <Settings />
            </Button>
          </TooltipTrigger>
          <TooltipContent>{t("Settings")}</TooltipContent>
        </Tooltip>
        <DropdownMenu>
          <Tooltip>
            <TooltipTrigger asChild>
              <DropdownMenuTrigger asChild>
                <Button variant="ghost" size="icon-sm" aria-label={t("Color")}>
                  <Palette />
                </Button>
              </DropdownMenuTrigger>
            </TooltipTrigger>
            <TooltipContent>{t("Color")}</TooltipContent>
          </Tooltip>
          <DropdownMenuContent side="top" align="start">
            <DropdownMenuLabel>{t("Saber color")}</DropdownMenuLabel>
            {accents.map((a) => (
              <DropdownMenuItem key={a.id} onClick={() => setAccent(a.id)}>
                <img src={logoUrl(a)} alt="" className="size-5" />
                <span>{a.label}</span>
                <span className="text-muted-foreground text-xs">{a.saber}</span>
                {a.id === accent.id && <Check className="ml-auto" />}
              </DropdownMenuItem>
            ))}
          </DropdownMenuContent>
        </DropdownMenu>
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button variant="ghost" size="icon-sm" aria-label={t("Theme")}>
              <Sun className="dark:hidden" />
              <Moon className="hidden dark:block" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent side="top" align="start">
            <DropdownMenuItem onClick={() => setTheme("light")}>
              <Sun /> {t("Light")}
            </DropdownMenuItem>
            <DropdownMenuItem onClick={() => setTheme("dark")}>
              <Moon /> {t("Dark")}
            </DropdownMenuItem>
            <DropdownMenuItem onClick={() => setTheme("system")}>
              <Laptop /> {t("System")}
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
        <DropdownMenu>
          <Tooltip>
            <TooltipTrigger asChild>
              <DropdownMenuTrigger asChild>
                <Button variant="ghost" size="icon-sm" aria-label={t("Language")}>
                  <Languages />
                </Button>
              </DropdownMenuTrigger>
            </TooltipTrigger>
            <TooltipContent>{t("Language")}</TooltipContent>
          </Tooltip>
          <DropdownMenuContent side="top" align="start">
            <DropdownMenuLabel>{t("Language")}</DropdownMenuLabel>
            {LANG_NAMES.map(([id, name]) => (
              <DropdownMenuItem key={id} lang={id} onClick={() => id !== lang() && chooseLang(id)}>
                <span>{name}</span>
                {id === lang() && <Check className="ml-auto" />}
              </DropdownMenuItem>
            ))}
          </DropdownMenuContent>
        </DropdownMenu>
        {auth.data?.session && (
          <Tooltip>
            <TooltipTrigger asChild>
              <Button variant="ghost" size="icon-sm" aria-label={t("Log out")} onClick={logout}>
                <LogOut />
              </Button>
            </TooltipTrigger>
            <TooltipContent>{t("Log out ({user})", { user: auth.data.username ?? "" })}</TooltipContent>
          </Tooltip>
        )}
        {info.data && (
          <Tooltip>
            <TooltipTrigger asChild>
              <Badge variant="brand" className="ml-auto font-mono">
                {info.data.version}
              </Badge>
            </TooltipTrigger>
            <TooltipContent>{t("bookrr version")}</TooltipContent>
          </Tooltip>
        )}
      </div>
      <SettingsDialog open={settingsOpen} onOpenChange={setSettingsOpen} />
    </div>
  )
}
