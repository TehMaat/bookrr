// The language of the page (#95), set before any other module of the app is evaluated: main.tsx
// imports this first, so that the texts translated when a module loads are already in it. The one
// chosen on this device (sidebar, Language), else the browser's.
import { browserLang, savedLang, setLang } from "@/lib/i18n"

setLang(savedLang() ?? browserLang())
