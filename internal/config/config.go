// Package config reads bookrr settings from environment variables.
package config

import (
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/tehmaat/bookrr/internal/auth"
)

type Config struct {
	Listen       string
	DataDir      string
	SyncInterval time.Duration
	// How often the S3 buckets of the cloud archives are listed.
	S3ScanInterval time.Duration
	ReleaseTag     string
	WebhookToken   string
	// The login set in the environment (issue #119): the password, or its
	// hash made by "bookrr user hash". Empty: the one saved from the UI, if any.
	AuthUser         string
	AuthPassword     string
	AuthPasswordHash string
	// UNIT3D tracker used to find the info hash of torrents added without one.
	Unit3DURL    string
	Unit3DAPIKey string
	// How often the user's uploads on the UNIT3D tracker are read.
	Unit3DReleasesInterval time.Duration
	// Radarr and Sonarr, where the films and series archived from a disk
	// listing are deleted.
	RadarrURL    string
	RadarrAPIKey string
	SonarrURL    string
	SonarrAPIKey string
	// Their addresses in the browser, for the links ("" = the ones above).
	RadarrLinkURL string
	SonarrLinkURL string
	// Scrob, where the archived films are kept in a list (issue #122), and
	// the name of the list.
	ScrobURL     string
	ScrobAPIKey  string
	ArchivedList string
	// Yamtrack, the same; with YamtrackPlanning the films it does not know
	// are first added to the user's, as planned.
	YamtrackURL      string
	YamtrackAPIKey   string
	YamtrackPlanning bool
	// The log files in the data folder: how many days to keep them (0 =
	// forever), the size past which a day goes on in a new file (0 = no
	// limit) and the minimum level written.
	LogRetentionDays int
	LogMaxSize       int64
	LogLevel         slog.Level
}

// LogDir is the folder of the log files.
func (c Config) LogDir() string { return filepath.Join(c.DataDir, "logs") }

func (c Config) DBPath() string { return filepath.Join(c.DataDir, "bookrr.db") }

// Load reads the configuration from the environment alone.
func Load() (Config, error) { return Resolve(nil) }

// Resolve reads the configuration from the environment and, for the
// options that can be set from the web UI (see Options) and are not in the
// environment, from stored (environment variable → value).
func Resolve(stored map[string]string) (Config, error) {
	get := func(key string) string {
		if v := os.Getenv(key); v != "" {
			return v
		}
		if IsOption(key) {
			return stored[key]
		}
		return ""
	}
	env := func(key, def string) string {
		if v := get(key); v != "" {
			return v
		}
		return def
	}
	c := Config{
		Listen:           env("BOOKRR_LISTEN", ":8080"),
		DataDir:          env("BOOKRR_DATA_DIR", "/data"),
		ReleaseTag:       env("BOOKRR_RELEASE_TAG", "Personal Release"),
		WebhookToken:     get("BOOKRR_WEBHOOK_TOKEN"),
		AuthUser:         get("BOOKRR_AUTH_USER"),
		AuthPassword:     get("BOOKRR_AUTH_PASSWORD"),
		AuthPasswordHash: strings.TrimSpace(get("BOOKRR_AUTH_PASSWORD_HASH")),
		Unit3DURL:        strings.TrimRight(strings.TrimSpace(get("BOOKRR_UNIT3D_URL")), "/"),
		Unit3DAPIKey:     strings.TrimSpace(get("BOOKRR_UNIT3D_API_KEY")),
		RadarrURL:        strings.TrimRight(strings.TrimSpace(get("BOOKRR_RADARR_URL")), "/"),
		RadarrAPIKey:     strings.TrimSpace(get("BOOKRR_RADARR_API_KEY")),
		SonarrURL:        strings.TrimRight(strings.TrimSpace(get("BOOKRR_SONARR_URL")), "/"),
		SonarrAPIKey:     strings.TrimSpace(get("BOOKRR_SONARR_API_KEY")),
		RadarrLinkURL:    strings.TrimRight(strings.TrimSpace(get("BOOKRR_RADARR_LINK_URL")), "/"),
		SonarrLinkURL:    strings.TrimRight(strings.TrimSpace(get("BOOKRR_SONARR_LINK_URL")), "/"),
		ScrobURL:         strings.TrimRight(strings.TrimSpace(get("BOOKRR_SCROB_URL")), "/"),
		ScrobAPIKey:      strings.TrimSpace(get("BOOKRR_SCROB_API_KEY")),
		YamtrackURL:      strings.TrimRight(strings.TrimSpace(get("BOOKRR_YAMTRACK_URL")), "/"),
		YamtrackAPIKey:   strings.TrimSpace(get("BOOKRR_YAMTRACK_API_KEY")),
		ArchivedList:     strings.TrimSpace(env("BOOKRR_ARCHIVED_LIST", "Archiviati")),
	}
	interval := env("BOOKRR_SYNC_INTERVAL", "5m")
	d, err := time.ParseDuration(interval)
	if err != nil {
		return c, fmt.Errorf("BOOKRR_SYNC_INTERVAL %q invalid: %w", interval, err)
	}
	if d < 30*time.Second {
		d = 30 * time.Second
	}
	c.SyncInterval = d
	interval = env("BOOKRR_S3_SCAN_INTERVAL", "1h")
	if d, err = time.ParseDuration(interval); err != nil {
		return c, fmt.Errorf("BOOKRR_S3_SCAN_INTERVAL %q invalid: %w", interval, err)
	}
	c.S3ScanInterval = max(d, time.Minute)
	interval = env("BOOKRR_UNIT3D_RELEASES_INTERVAL", "6h")
	if d, err = time.ParseDuration(interval); err != nil {
		return c, fmt.Errorf("BOOKRR_UNIT3D_RELEASES_INTERVAL %q invalid: %w", interval, err)
	}
	c.Unit3DReleasesInterval = max(d, 15*time.Minute)
	retention := env("BOOKRR_LOG_RETENTION", "30d")
	if d, err = days(retention); err != nil || d < 0 {
		return c, fmt.Errorf("BOOKRR_LOG_RETENTION %q invalid (e.g. 30d, 0 forever)", retention)
	}
	// Whole days, at least one.
	c.LogRetentionDays = int((d + 24*time.Hour - 1) / (24 * time.Hour))
	size := env("BOOKRR_LOG_MAX_SIZE", "50MB")
	if c.LogMaxSize, err = bytesize(size); err != nil {
		return c, fmt.Errorf("BOOKRR_LOG_MAX_SIZE %q invalid (e.g. 50MB, 0 for no limit)", size)
	}
	if c.LogMaxSize > 0 {
		c.LogMaxSize = max(c.LogMaxSize, 1<<20)
	}
	level := env("BOOKRR_LOG_LEVEL", "info")
	if err := c.LogLevel.UnmarshalText([]byte(strings.TrimSpace(level))); err != nil {
		return c, fmt.Errorf("BOOKRR_LOG_LEVEL %q invalid (debug, info, warn or error)", level)
	}
	if c.AuthPassword != "" && c.AuthPasswordHash != "" {
		return c, fmt.Errorf("set BOOKRR_AUTH_PASSWORD or BOOKRR_AUTH_PASSWORD_HASH, not both")
	}
	if (c.AuthUser == "") != (c.AuthPassword == "" && c.AuthPasswordHash == "") {
		return c, fmt.Errorf("BOOKRR_AUTH_USER and BOOKRR_AUTH_PASSWORD (or BOOKRR_AUTH_PASSWORD_HASH) must be set together")
	}
	if c.AuthUser != "" {
		if err := auth.CheckUsername(c.AuthUser); err != nil {
			return c, fmt.Errorf("BOOKRR_AUTH_USER: %w", err)
		}
	}
	if c.AuthPasswordHash != "" {
		if err := auth.ValidHash(c.AuthPasswordHash); err != nil {
			return c, fmt.Errorf("BOOKRR_AUTH_PASSWORD_HASH: %w", err)
		}
	}
	if (c.Unit3DURL == "") != (c.Unit3DAPIKey == "") {
		return c, fmt.Errorf("BOOKRR_UNIT3D_URL and BOOKRR_UNIT3D_API_KEY must be set together")
	}
	if c.Unit3DURL != "" {
		if u, err := url.Parse(c.Unit3DURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return c, fmt.Errorf("BOOKRR_UNIT3D_URL %q invalid (e.g. https://tracker.example)", c.Unit3DURL)
		}
	}
	for _, l := range []struct{ name, url string }{{"RADARR", c.RadarrLinkURL}, {"SONARR", c.SonarrLinkURL}} {
		if l.url != "" {
			if u, err := url.Parse(l.url); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
				return c, fmt.Errorf("BOOKRR_%s_LINK_URL %q invalid (e.g. http://192.168.1.10:7878)", l.name, l.url)
			}
		}
	}
	for _, s := range []struct{ name, url, key, example string }{
		{"RADARR", c.RadarrURL, c.RadarrAPIKey, "http://radarr:7878"},
		{"SONARR", c.SonarrURL, c.SonarrAPIKey, "http://sonarr:8989"},
		{"SCROB", c.ScrobURL, c.ScrobAPIKey, "http://scrob:7330"},
		{"YAMTRACK", c.YamtrackURL, c.YamtrackAPIKey, "http://yamtrack:8000"},
	} {
		if (s.url == "") != (s.key == "") {
			return c, fmt.Errorf("BOOKRR_%s_URL and BOOKRR_%s_API_KEY must be set together", s.name, s.name)
		}
		if s.url != "" {
			if u, err := url.Parse(s.url); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
				return c, fmt.Errorf("BOOKRR_%s_URL %q invalid (e.g. %s)", s.name, s.url, s.example)
			}
		}
	}
	planning := strings.TrimSpace(env("BOOKRR_YAMTRACK_PLANNING", "false"))
	if c.YamtrackPlanning, err = strconv.ParseBool(strings.ToLower(planning)); err != nil {
		return c, fmt.Errorf("BOOKRR_YAMTRACK_PLANNING %q invalid (true or false)", planning)
	}
	if n := len([]rune(c.ArchivedList)); n == 0 || n > 100 {
		return c, fmt.Errorf("BOOKRR_ARCHIVED_LIST must have 1 to 100 characters")
	}
	return c, nil
}

// Removed are the variables of what moved to Wayfinderr (issue #110): the
// missing films, the plan and the best resolutions. They are no longer
// read; a compose that still sets them only gets a warning.
var Removed = []string{
	"BOOKRR_TMDB_API_KEY",
	"BOOKRR_MDBLIST_API_KEY",
	"BOOKRR_MISSING_CHECK_AT",
	"BOOKRR_PROWLARR_URL",
	"BOOKRR_PROWLARR_API_KEY",
	"BOOKRR_PROWLARR_RECHECK",
}

// RemovedInEnv returns the removed variables still set in the environment.
func RemovedInEnv() []string {
	var out []string
	for _, k := range Removed {
		if os.Getenv(k) != "" {
			out = append(out, k)
		}
	}
	return out
}

// LinkURL is the address of a service in the browser: link, or else base.
func LinkURL(link, base string) string {
	if link != "" {
		return link
	}
	return base
}

// bytesize reads a size in bytes, also with a unit ("50MB", "1GB", "512KB";
// powers of 1024).
func bytesize(s string) (int64, error) {
	s = strings.ToUpper(strings.TrimSpace(s))
	mult := int64(1)
	for _, u := range []struct {
		suffix string
		n      int64
	}{{"GB", 1 << 30}, {"MB", 1 << 20}, {"KB", 1 << 10}, {"G", 1 << 30}, {"M", 1 << 20}, {"K", 1 << 10}, {"B", 1}} {
		if n, ok := strings.CutSuffix(s, u.suffix); ok {
			s, mult = strings.TrimSpace(n), u.n
			break
		}
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || v < 0 {
		return 0, fmt.Errorf("invalid size %q", s)
	}
	return int64(v * float64(mult)), nil
}

// days reads a duration that may also be in days ("7d").
func days(s string) (time.Duration, error) {
	if n, ok := strings.CutSuffix(strings.TrimSpace(s), "d"); ok {
		v, err := strconv.Atoi(n)
		if err != nil {
			return 0, err
		}
		return time.Duration(v) * 24 * time.Hour, nil
	}
	return time.ParseDuration(s)
}
