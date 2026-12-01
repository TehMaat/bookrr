import { t } from "@/lib/i18n"
/**
 * The versions of a film for its release name on Wayfinderr: bookrr's own copy of
 * Wayfinderr's list (moverr's). Free text is fine too.
 */
export const VERSIONS = [
  t("Theatrical"),
  t("Extended"),
  "Director's Cut",
  t("Unrated"),
  "Special Edition",
  t("Remastered"),
  "IMAX",
  "Final Cut",
  t("Uncut"),
  "Anniversary Edition",
]

/** "" is the standard version, chosen on purpose. */
export const versionLabel = (v: string) => v || t("None")

export const MAX_VERSION = 60
