package config

import "os"

// Option is a setting that can be changed from the web UI, unless its
// environment variable is set (the environment wins). The address, the
// data folder, the login and the webhook token stay in the environment
// alone: they are needed before the database is open, or protect the UI.
type Option struct {
	Key     string `json:"key"` // the environment variable
	Group   string `json:"group"`
	Label   string `json:"label"`
	Default string `json:"default"`
	Help    string `json:"help"`
	// Never sent to the browser: the UI only knows whether it is set.
	Secret bool `json:"secret"`
	// On or off: the UI shows a switch.
	Bool bool `json:"bool"`
}

// Groups of the options, as shown in the UI.
const (
	GroupGeneral = "general"
	GroupUnit3D  = "unit3d"
	GroupArr     = "arr"
	GroupLists   = "lists"
)

var Options = []Option{
	{Key: "BOOKRR_RELEASE_TAG", Group: GroupGeneral, Label: "Tag of your releases", Default: "Personal Release",
		Help: "qBittorrent tag that marks your releases (case insensitive)."},
	{Key: "BOOKRR_SYNC_INTERVAL", Group: GroupGeneral, Label: "Client reads", Default: "5m",
		Help: "How often to read the qBittorrent clients (minimum 30s)."},
	{Key: "BOOKRR_S3_SCAN_INTERVAL", Group: GroupGeneral, Label: "S3 bucket reads", Default: "1h",
		Help: "How often to read the buckets of the cloud archives (minimum 1m)."},
	{Key: "BOOKRR_LOG_RETENTION", Group: GroupGeneral, Label: "Log retention", Default: "30d",
		Help: "How many days to keep the log files in the data folder (logs/): minimum 1d, 0 forever."},
	{Key: "BOOKRR_LOG_MAX_SIZE", Group: GroupGeneral, Label: "Maximum size of a log file", Default: "50MB",
		Help: "Past this size the day goes on in a new file (bookrr-YYYY-MM-DD.2.log); 0 for no limit."},
	{Key: "BOOKRR_LOG_LEVEL", Group: GroupGeneral, Label: "Log level", Default: "info",
		Help: "Minimum level of the messages written: debug, info, warn or error."},

	{Key: "BOOKRR_UNIT3D_URL", Group: GroupUnit3D, Label: "Tracker address",
		Help: "E.g. https://tracker.example: used to find the hash of torrents added without one and for the history of your releases."},
	{Key: "BOOKRR_UNIT3D_API_KEY", Group: GroupUnit3D, Label: "API key", Secret: true,
		Help: "On the tracker: Settings → API key."},
	{Key: "BOOKRR_UNIT3D_RELEASES_INTERVAL", Group: GroupUnit3D, Label: "Your uploads reads", Default: "6h",
		Help: "How often to read your uploads again for the release history (minimum 15m)."},

	{Key: "BOOKRR_RADARR_URL", Group: GroupArr, Label: "Radarr address",
		Help: "E.g. http://radarr:7878: when you archive films on a disk from its listing, bookrr deletes them from Radarr too."},
	{Key: "BOOKRR_RADARR_API_KEY", Group: GroupArr, Label: "Radarr API key", Secret: true,
		Help: "In Radarr: Settings → General → API Key."},
	{Key: "BOOKRR_RADARR_LINK_URL", Group: GroupArr, Label: "Radarr address in the browser",
		Help: "Optional: for the links to the films, when the address above works only for bookrr (e.g. http://radarr:7878 in Docker). E.g. http://192.168.1.10:7878."},
	{Key: "BOOKRR_SONARR_URL", Group: GroupArr, Label: "Sonarr address",
		Help: "E.g. http://sonarr:8989: when you archive seasons on a disk from its listing, bookrr deletes their episodes from Sonarr too."},
	{Key: "BOOKRR_SONARR_API_KEY", Group: GroupArr, Label: "Sonarr API key", Secret: true,
		Help: "In Sonarr: Settings → General → API Key."},
	{Key: "BOOKRR_SONARR_LINK_URL", Group: GroupArr, Label: "Sonarr address in the browser",
		Help: "Optional: for the links to the series, when the address above works only for bookrr. E.g. http://192.168.1.10:8989."},

	{Key: "BOOKRR_ARCHIVED_LIST", Group: GroupLists, Label: "Name of the list", Default: "Archiviati",
		Help: "The list with your archived films and seasons. With a new name bookrr uses another list, after you confirm it: the old one stays as it is."},
	{Key: "BOOKRR_SCROB_URL", Group: GroupLists, Label: "Scrob address",
		Help: "E.g. http://scrob:7330: the same address you open in the browser."},
	{Key: "BOOKRR_SCROB_API_KEY", Group: GroupLists, Label: "Scrob API key", Secret: true,
		Help: "In Scrob: Connections → API Key."},
	{Key: "BOOKRR_YAMTRACK_URL", Group: GroupLists, Label: "Yamtrack address",
		Help: "E.g. http://yamtrack:8000: the same address you open in the browser. Yamtrack needs API_ENABLED=True."},
	{Key: "BOOKRR_YAMTRACK_API_KEY", Group: GroupLists, Label: "Yamtrack token", Secret: true,
		Help: "In Yamtrack: Settings → Integrations."},
	{Key: "BOOKRR_YAMTRACK_PLANNING", Group: GroupLists, Label: "Add what is missing to Yamtrack", Default: "false", Bool: true,
		Help: "Yamtrack puts in a list only the films and seasons it knows. On, bookrr first adds the others to yours as “Planning”; off, it skips them."},
}

// IsOption reports whether an environment variable can be set from the UI.
func IsOption(key string) bool {
	for _, o := range Options {
		if o.Key == key {
			return true
		}
	}
	return false
}

// Locked reports whether an option is set in the environment: the UI shows
// it but cannot change it.
func Locked(key string) bool { return os.Getenv(key) != "" }
