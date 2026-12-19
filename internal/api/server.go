// Package api exposes the bookrr REST API, the qBittorrent webhook and the web UI.
package api

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/tehmaat/bookrr/internal/bucket"
	"github.com/tehmaat/bookrr/internal/config"
	"github.com/tehmaat/bookrr/internal/gaps"
	"github.com/tehmaat/bookrr/internal/logs"
	"github.com/tehmaat/bookrr/internal/prowlarr"
	"github.com/tehmaat/bookrr/internal/qbit"
	"github.com/tehmaat/bookrr/internal/smart"
	"github.com/tehmaat/bookrr/internal/store"
	"github.com/tehmaat/bookrr/internal/syncer"
	"github.com/tehmaat/bookrr/internal/tmdb"
	"github.com/tehmaat/bookrr/internal/unit3d"
	"github.com/tehmaat/bookrr/internal/wayfinderr"
)

// Services are what runs with the current configuration. They change when
// the configuration is saved from the web UI (see Reconfigure).
type Services struct {
	Config  config.Config
	Syncer  *syncer.Syncer
	Buckets *bucket.Scanner
	Hashes  *unit3d.Resolver // nil when no UNIT3D tracker is configured
	History *unit3d.History  // nil when no UNIT3D tracker is configured
	Missing *gaps.Checker    // nil without UNIT3D tracker or TMDB key
	Best    *prowlarr.Finder // nil without UNIT3D tracker or Prowlarr
	TMDB    *tmdb.Client     // nil without TMDB key
}

type Server struct {
	store   *store.Store
	web     fs.FS
	version string
	// Reconfigure starts again, with cfg, the services whose options
	// changed; nil when they cannot be (the tests).
	Reconfigure func(cfg config.Config) Services
	// The log files; nil when they are not written.
	Logs *logs.Writer

	mu     sync.RWMutex
	svc    Services
	saveMu sync.Mutex // one change of the configuration at a time
	// The sizes of the files of the torrents ([]int64 by hash), read from
	// the clients for the disk listings: they never change.
	torrentFiles sync.Map
}

func New(cfg config.Config, s *store.Store, sy *syncer.Syncer, buckets *bucket.Scanner, hashes *unit3d.Resolver, history *unit3d.History, missing *gaps.Checker, best *prowlarr.Finder, web fs.FS, version string) *Server {
	return &Server{store: s, web: web, version: version,
		svc: Services{Config: cfg, Syncer: sy, Buckets: buckets, Hashes: hashes, History: history, Missing: missing, Best: best}}
}

// SetServices replaces the services running now (keeping the configuration).
func (s *Server) SetServices(svc Services) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg := s.svc.Config
	s.svc = svc
	s.svc.Config = cfg
}

// current returns the services running now.
func (s *Server) current() Services {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.svc
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, map[string]string{"status": "ok"}) })
	mux.HandleFunc("GET /api/info", s.info)

	mux.HandleFunc("GET /api/torrents", s.listTorrents)
	mux.HandleFunc("POST /api/torrents", s.createTorrent)
	mux.HandleFunc("POST /api/torrents/import", s.importTorrents)
	mux.HandleFunc("POST /api/torrents/never-archive", s.neverArchive)
	mux.HandleFunc("GET /api/torrents/{hash}", s.getTorrent)
	mux.HandleFunc("PATCH /api/torrents/{hash}", s.updateTorrent)
	mux.HandleFunc("DELETE /api/torrents/{hash}", s.deleteTorrent)
	mux.HandleFunc("DELETE /api/torrents/{hash}/locations/{clientId}", s.removeFromClient)
	mux.HandleFunc("POST /api/torrents/{hash}/lookup-hash", s.lookupHash)
	mux.HandleFunc("GET /api/torrents/{hash}/tracker-candidates", s.trackerCandidates)
	mux.HandleFunc("POST /api/torrents/{hash}/tracker-match", s.trackerMatch)
	mux.HandleFunc("GET /api/torrents/{hash}/torrent-file", s.torrentFile)
	mux.HandleFunc("POST /api/torrents/{hash}/archives", s.addArchive)
	mux.HandleFunc("PUT /api/archives/{id}", s.updateArchive)
	mux.HandleFunc("DELETE /api/archives/{id}", s.deleteArchive)
	mux.HandleFunc("POST /api/torrents/{hash}/adoptions", s.addAdoption)
	mux.HandleFunc("DELETE /api/adoptions/{id}", s.deleteAdoption)

	mux.HandleFunc("GET /api/releases", s.listReleases)
	mux.HandleFunc("POST /api/releases/sync", s.syncReleases)
	mux.HandleFunc("POST /api/releases/add", s.addReleases)
	mux.HandleFunc("POST /api/releases/unflag", s.unflagReleases)
	mux.HandleFunc("GET /api/missing/series", s.missingSeries)
	mux.HandleFunc("GET /api/missing/sagas", s.missingSagas)
	mux.HandleFunc("GET /api/missing/lists", s.missingLists)
	mux.HandleFunc("POST /api/missing/lists/sources", s.addMissingList)
	mux.HandleFunc("DELETE /api/missing/lists/sources/{id}", s.deleteMissingList)
	mux.HandleFunc("POST /api/missing/check", s.checkMissing)
	mux.HandleFunc("PUT /api/missing/banned-groups", s.saveBannedGroups)
	mux.HandleFunc("PUT /api/missing/{kind}/prefs", s.saveMissingPrefs)
	mux.HandleFunc("POST /api/missing/{kind}/marks", s.setMissingMark)
	mux.HandleFunc("DELETE /api/missing/{kind}/marks", s.deleteMissingMark)

	mux.HandleFunc("GET /api/plan", s.listPlan)
	mux.HandleFunc("GET /api/plan/lookup", s.lookupPlan)
	mux.HandleFunc("POST /api/plan", s.addPlan)
	mux.HandleFunc("POST /api/plan/bulk", s.addPlanBulk)
	mux.HandleFunc("PATCH /api/plan/{id}", s.updatePlan)
	mux.HandleFunc("DELETE /api/plan/{id}", s.deletePlan)
	mux.HandleFunc("POST /api/plan/{id}/search", s.searchPlanNow)
	mux.HandleFunc("GET /api/plan/{id}/discs", s.planDiscs)
	mux.HandleFunc("POST /api/plan/{id}/discs", s.searchPlanDiscs)
	mux.HandleFunc("POST /api/plan/{id}/discs/{disc}/load", s.loadPlanDisc)
	mux.HandleFunc("POST /api/plan/{id}/torrents", s.addPlanTorrent)
	mux.HandleFunc("POST /api/plan/{id}/torrents/send", s.sendPlanTorrents)
	mux.HandleFunc("PUT /api/plan/{id}/torrents/{position}", s.replacePlanTorrent)
	mux.HandleFunc("PATCH /api/plan/{id}/torrents/{position}", s.updatePlanTorrent)
	mux.HandleFunc("DELETE /api/plan/{id}/torrents/{position}", s.deletePlanTorrent)
	mux.HandleFunc("GET /api/plan/{id}/torrents/{position}/file", s.planTorrentFile)
	mux.HandleFunc("POST /api/plan/{id}/torrents/{position}/wayfinderr", s.sendPlanTorrentToWayfinderr)
	mux.HandleFunc("POST /api/plan/{id}/merge-plan", s.planMerge)
	mux.HandleFunc("DELETE /api/plan/{id}/merge-plan", s.removeMerge)
	mux.HandleFunc("POST /api/plan/{id}/merge-plan/pair", s.pairMergeAgain)

	mux.HandleFunc("GET /api/alerts", s.listAlerts)
	mux.HandleFunc("POST /api/alerts/{id}/resolve", s.resolveAlert)
	mux.HandleFunc("POST /api/alerts/resolve", s.resolveAlerts)

	mux.HandleFunc("GET /api/disks", s.listDisks)
	mux.HandleFunc("POST /api/disks", s.createDisk)
	mux.HandleFunc("POST /api/disks/smart", s.importSmart)
	mux.HandleFunc("POST /api/disks/test-s3", s.testS3)
	mux.HandleFunc("PUT /api/disks/{id}", s.updateDisk)
	mux.HandleFunc("DELETE /api/disks/{id}", s.deleteDisk)
	mux.HandleFunc("POST /api/disks/{id}/scan", s.scanDisk)
	mux.HandleFunc("POST /api/disks/{id}/listing", s.previewListing)
	mux.HandleFunc("POST /api/disks/{id}/listing/apply", s.applyListing)
	mux.HandleFunc("GET /api/radarr/movies", s.searchRadarr)
	mux.HandleFunc("GET /api/disks/{id}/bucket-entries", s.bucketEntries)

	mux.HandleFunc("GET /api/adopters", s.listAdopters)
	mux.HandleFunc("POST /api/adopters", s.createAdopter)
	mux.HandleFunc("PUT /api/adopters/{id}", s.updateAdopter)
	mux.HandleFunc("DELETE /api/adopters/{id}", s.deleteAdopter)

	mux.HandleFunc("GET /api/clients", s.listClients)
	mux.HandleFunc("POST /api/clients", s.createClient)
	mux.HandleFunc("PUT /api/clients/{id}", s.updateClient)
	mux.HandleFunc("DELETE /api/clients/{id}", s.deleteClient)
	mux.HandleFunc("POST /api/clients/test", s.testClient)

	mux.HandleFunc("GET /api/config", s.getConfig)
	mux.HandleFunc("PUT /api/config", s.saveConfig)
	mux.HandleFunc("POST /api/config/test", s.testConfig)
	mux.HandleFunc("GET /api/settings", s.getSettings)
	mux.HandleFunc("PUT /api/settings", s.saveSettings)
	mux.HandleFunc("PUT /api/settings/plan-moved", s.setPlanMoved)
	mux.HandleFunc("GET /api/export/plan", s.exportPublish)

	mux.HandleFunc("GET /api/logs", s.readLogs)
	mux.HandleFunc("GET /api/logs/files", s.logFiles)
	mux.HandleFunc("GET /api/logs/files/{name}", s.downloadLog)

	mux.HandleFunc("GET /api/sync", s.syncState)
	mux.HandleFunc("POST /api/sync", s.syncNow)

	mux.HandleFunc("POST /api/webhook/qbit", s.webhook)
	mux.HandleFunc("GET /api/webhook/qbit", s.webhook)

	mux.Handle("/", s.static())
	return s.logging(s.auth(compress(s.planMovedGuard(mux))))
}

// auth applies optional HTTP basic auth to everything except the health
// check and the webhook, which has its own token.
func (s *Server) auth(next http.Handler) http.Handler {
	svc := s.current()
	if svc.Config.AuthUser == "" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/health" || strings.HasPrefix(r.URL.Path, "/api/webhook/") {
			next.ServeHTTP(w, r)
			return
		}
		u, p, ok := r.BasicAuth()
		if !ok || subtle.ConstantTimeCompare([]byte(u), []byte(svc.Config.AuthUser)) != 1 ||
			subtle.ConstantTimeCompare([]byte(p), []byte(svc.Config.AuthPassword)) != 1 {
			w.Header().Set("WWW-Authenticate", `Basic realm="bookrr"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		if strings.HasPrefix(r.URL.Path, "/api/") && r.Method != http.MethodGet {
			slog.Info("api", "method", r.Method, "path", r.URL.Path, "dur", time.Since(start).Round(time.Millisecond))
		}
	})
}

func (s *Server) static() http.Handler {
	files := http.FileServerFS(s.web)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			writeError(w, http.StatusNotFound, "no such endpoint")
			return
		}
		p := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if p == "" {
			p = "index.html"
		}
		if _, err := fs.Stat(s.web, p); err != nil {
			// SPA fallback.
			index, err := fs.ReadFile(s.web, "index.html")
			if err != nil {
				http.Error(w, "frontend not built (run npm run build in web/)", http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-cache")
			w.Write(index)
			return
		}
		if strings.HasPrefix(p, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		files.ServeHTTP(w, r)
	})
}

// --- helpers ---

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (s *Server) fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, store.ErrExists), errors.Is(err, store.ErrOnClient), errors.Is(err, store.ErrAlreadyAdopted), errors.Is(err, store.ErrLastCopy):
		writeError(w, http.StatusConflict, err.Error())
	case strings.Contains(err.Error(), "UNIQUE"):
		writeError(w, http.StatusConflict, "an item with this name already exists")
	default:
		slog.Error("api error", "err", err)
		writeError(w, http.StatusInternalServerError, err.Error())
	}
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	return decodeLimit(w, r, v, 1<<20)
}

func decodeLimit(w http.ResponseWriter, r *http.Request, v any, limit int64) bool {
	dec := json.NewDecoder(io.LimitReader(r.Body, limit))
	if err := dec.Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return false
	}
	return true
}

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return 0, false
	}
	return id, true
}

func (s *Server) info(w http.ResponseWriter, r *http.Request) {
	svc := s.current()
	writeJSON(w, 200, map[string]any{
		"version":              s.version,
		"releaseTag":           svc.Config.ReleaseTag,
		"syncInterval":         shortDuration(svc.Config.SyncInterval),
		"s3ScanInterval":       shortDuration(svc.Config.S3ScanInterval),
		"webhookTokenRequired": svc.Config.WebhookToken != "",
		"unit3d":               svc.Hashes != nil,
		"releasesInterval":     shortDuration(svc.Config.Unit3DReleasesInterval),
	})
}

// shortDuration renders 5m0s as "5m" and 1h0m0s as "1h".
func shortDuration(d time.Duration) string {
	s := d.String()
	if strings.HasSuffix(s, "m0s") {
		s = strings.TrimSuffix(s, "0s")
	}
	if strings.HasSuffix(s, "h0m") {
		s = strings.TrimSuffix(s, "0m")
	}
	return s
}

// --- torrents ---

func (s *Server) listTorrents(w http.ResponseWriter, r *http.Request) {
	ts, err := s.store.ListTorrents(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, ts)
}

func (s *Server) getTorrent(w http.ResponseWriter, r *http.Request) {
	t, err := s.store.GetTorrent(r.Context(), r.PathValue("hash"))
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, t)
}

var hashRe = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)

// normalizeManual cleans up a hand-entered torrent the same way for the
// "Add" form and for the bulk import.
func normalizeManual(in *store.ManualInput) error {
	in.Name = strings.TrimSpace(in.Name)
	in.Hash = strings.ToLower(strings.TrimSpace(in.Hash))
	tags := []string{}
	for _, t := range in.Tags {
		if t = strings.TrimSpace(t); t != "" {
			tags = append(tags, t)
		}
	}
	in.Tags = tags
	if in.Name == "" {
		return errors.New("the name is required")
	}
	if in.Hash != "" && !hashRe.MatchString(in.Hash) {
		return errors.New("invalid info hash: 40 or 64 hex characters needed")
	}
	if in.Hash == "" {
		b := make([]byte, 8)
		rand.Read(b)
		in.Hash = store.ManualHashPrefix + hex.EncodeToString(b)
	}
	return nil
}

func (s *Server) createTorrent(w http.ResponseWriter, r *http.Request) {
	var in store.ManualInput
	if !decode(w, r, &in) {
		return
	}
	if err := normalizeManual(&in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	t, err := s.store.CreateManualTorrent(r.Context(), in)
	if err != nil {
		s.fail(w, err)
		return
	}
	s.findHashes(in.Hash)
	writeJSON(w, http.StatusCreated, t)
}

// findHashes starts the background lookup on the tracker if one of the
// new torrents was added without its info hash.
func (s *Server) findHashes(hashes ...string) {
	svc := s.current()
	if svc.Hashes == nil {
		return
	}
	for _, h := range hashes {
		if store.IsManualHash(h) {
			svc.Hashes.Wake()
			return
		}
	}
}

// lookupHash looks up on the tracker, right now, the info hash of a torrent
// added without one, and returns the torrent under its new hash.
func (s *Server) lookupHash(w http.ResponseWriter, r *http.Request) {
	svc := s.current()
	hash, ok := s.placeholder(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	newHash, err := svc.Hashes.Resolve(ctx, hash)
	s.writeFound(w, r, newHash, err)
}

// trackerCandidates lists the tracker torrents the user can pick when the
// hash was not found automatically. ?q= searches something else than the
// torrent's name.
func (s *Server) trackerCandidates(w http.ResponseWriter, r *http.Request) {
	svc := s.current()
	hash, ok := s.placeholder(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	cs, err := svc.Hashes.Candidates(ctx, hash, r.URL.Query().Get("q"))
	if err != nil {
		s.trackerFail(w, err)
		return
	}
	writeJSON(w, 200, cs)
}

// trackerMatch gives the torrent the hash of the tracker torrent the user
// picked ({"id": "123"}), and returns it under its new hash.
func (s *Server) trackerMatch(w http.ResponseWriter, r *http.Request) {
	svc := s.current()
	hash, ok := s.placeholder(w, r)
	if !ok {
		return
	}
	var in struct {
		ID string `json:"id"`
	}
	if !decode(w, r, &in) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	newHash, err := svc.Hashes.Choose(ctx, hash, strings.TrimSpace(in.ID))
	s.writeFound(w, r, newHash, err)
}

// placeholder checks that a tracker is configured and that the torrent in
// the path still has a placeholder hash.
func (s *Server) placeholder(w http.ResponseWriter, r *http.Request) (string, bool) {
	svc := s.current()
	if svc.Hashes == nil {
		writeError(w, http.StatusBadRequest, "no UNIT3D tracker configured: set it in Settings, Tracker tab")
		return "", false
	}
	hash := r.PathValue("hash")
	if !store.IsManualHash(hash) {
		writeError(w, http.StatusBadRequest, "the torrent already has its info hash")
		return "", false
	}
	return hash, true
}

func (s *Server) writeFound(w http.ResponseWriter, r *http.Request, newHash string, err error) {
	if err != nil {
		s.trackerFail(w, err)
		return
	}
	t, err := s.store.GetTorrent(r.Context(), newHash)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, t)
}

func (s *Server) trackerFail(w http.ResponseWriter, err error) {
	var rl *unit3d.RateLimitError
	switch {
	case errors.Is(err, store.ErrNotFound):
		s.fail(w, err)
	case unit3d.Final(err), errors.As(err, &rl):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	default:
		writeError(w, http.StatusBadGateway, err.Error())
	}
}

// torrentFile downloads the .torrent file saved from the tracker.
func (s *Server) torrentFile(w http.ResponseWriter, r *http.Request) {
	t, err := s.store.GetTorrent(r.Context(), r.PathValue("hash"))
	if err != nil {
		s.fail(w, err)
		return
	}
	data, err := s.store.TorrentFile(r.Context(), t.Hash)
	if err != nil {
		s.fail(w, err)
		return
	}
	name := strings.Map(func(r rune) rune {
		if strings.ContainsRune(`/\:*?"<>|`, r) || r < 0x20 {
			return '_'
		}
		return r
	}, t.Name) + ".torrent"
	w.Header().Set("Content-Type", "application/x-bittorrent")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	w.Write(data)
}

// neverArchive marks uploads the user keeps on the clients, never to be
// archivable: {"hashes": ["…"], "never": true}; "never": false undoes it.
func (s *Server) neverArchive(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Hashes []string `json:"hashes"`
		Never  bool     `json:"never"`
	}
	if !decode(w, r, &in) {
		return
	}
	if len(in.Hashes) == 0 {
		writeError(w, http.StatusBadRequest, "no torrent given")
		return
	}
	n, err := s.store.SetNeverArchive(r.Context(), in.Hashes, in.Never)
	if err != nil {
		s.fail(w, err)
		return
	}
	slog.Info("torrents never to archive", "never", in.Never, "count", n)
	writeJSON(w, 200, map[string]int{"updated": n})
}

type importRow struct {
	Row   int    `json:"row"`
	Hash  string `json:"hash"`
	Name  string `json:"name"`
	Error string `json:"error,omitempty"`
}

// importTorrents adds many archived torrents at once. Each item has the same
// shape as the body of POST /api/torrents and is stored exactly like a
// torrent added from the form. Nothing is written unless every item is
// valid; with dryRun nothing is written at all and the per-row check is
// returned.
func (s *Server) importTorrents(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Items  []store.ManualInput `json:"items"`
		DryRun bool                `json:"dryRun"`
	}
	if !decodeLimit(w, r, &in, 32<<20) {
		return
	}
	if len(in.Items) == 0 {
		writeError(w, http.StatusBadRequest, "no torrents to import")
		return
	}
	ctx := r.Context()
	rows := make([]importRow, len(in.Items))
	seen := map[string]int{}
	disks := map[int64]bool{}
	adopters := map[int64]bool{}
	failed := false
	for i := range in.Items {
		item := &in.Items[i]
		err := s.checkImportItem(ctx, item, seen, disks, adopters)
		rows[i] = importRow{Row: i, Hash: item.Hash, Name: item.Name}
		if err != nil {
			rows[i].Error = err.Error()
			failed = true
		} else {
			seen[item.Hash] = i
		}
	}
	if failed {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"rows": rows, "imported": 0})
		return
	}
	if in.DryRun {
		writeJSON(w, 200, map[string]any{"rows": rows, "imported": 0})
		return
	}
	if err := s.store.ImportManualTorrents(ctx, in.Items); err != nil {
		var re *store.RowError
		if !errors.As(err, &re) {
			s.fail(w, err)
			return
		}
		rows[re.Row].Error = re.Err.Error()
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"rows": rows, "imported": 0})
		return
	}
	slog.Info("archived torrents imported", "count", len(in.Items))
	hashes := make([]string, len(in.Items))
	for i, item := range in.Items {
		hashes[i] = item.Hash
	}
	s.findHashes(hashes...)
	writeJSON(w, http.StatusCreated, map[string]any{"rows": rows, "imported": len(in.Items)})
}

func (s *Server) checkImportItem(ctx context.Context, item *store.ManualInput, seen map[string]int, disks, adopters map[int64]bool) error {
	if err := normalizeManual(item); err != nil {
		return err
	}
	if !item.HasArchive() {
		return errors.New("give the disk or the path where it is archived")
	}
	if i, dup := seen[item.Hash]; dup {
		return fmt.Errorf("repeated hash (row %d)", i+1)
	}
	exists, err := s.store.TorrentExists(ctx, item.Hash)
	if err != nil {
		return err
	}
	if exists {
		return errors.New("torrent already in bookrr")
	}
	if id := item.Archive.DiskID; id != nil {
		ok, known := disks[*id]
		if !known {
			_, err := s.store.GetDisk(ctx, *id)
			if err != nil && !errors.Is(err, store.ErrNotFound) {
				return err
			}
			ok = err == nil
			disks[*id] = ok
		}
		if !ok {
			return errors.New("no such disk")
		}
	}
	if item.HasAdoption() {
		id := item.Adoption.AdopterID
		ok, known := adopters[id]
		if !known {
			_, err := s.store.GetAdopter(ctx, id)
			if err != nil && !errors.Is(err, store.ErrNotFound) {
				return err
			}
			ok = err == nil
			adopters[id] = ok
		}
		if !ok {
			return errors.New("no such adopter")
		}
	}
	return nil
}

func (s *Server) updateTorrent(w http.ResponseWriter, r *http.Request) {
	var p store.TorrentPatch
	if !decode(w, r, &p) {
		return
	}
	t, err := s.store.UpdateTorrent(r.Context(), r.PathValue("hash"), p)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, t)
}

func (s *Server) deleteTorrent(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DeleteTorrent(r.Context(), r.PathValue("hash")); err != nil {
		s.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// removeFromClient deletes a duplicate torrent from one client, as long as
// another client keeps a complete copy. ?deleteFiles=1 also deletes the
// downloaded data on that client.
func (s *Server) removeFromClient(w http.ResponseWriter, r *http.Request) {
	svc := s.current()
	hash := r.PathValue("hash")
	clientID, err := strconv.ParseInt(r.PathValue("clientId"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid client id")
		return
	}
	deleteFiles := r.URL.Query().Get("deleteFiles") == "1"
	if err := s.store.CheckRemovableLocation(r.Context(), hash, clientID); err != nil {
		s.fail(w, err)
		return
	}
	c, err := s.store.GetClient(r.Context(), clientID)
	if err != nil {
		s.fail(w, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	if err := svc.Syncer.Qbit(c).DeleteTorrent(ctx, hash, deleteFiles); err != nil {
		writeError(w, http.StatusBadGateway, "removal from "+c.Name+" failed: "+err.Error())
		return
	}
	if err := s.store.RemoveLocation(r.Context(), hash, clientID); err != nil {
		s.fail(w, err)
		return
	}
	slog.Info("torrent removed from the client", "hash", hash, "client", c.Name, "deleteFiles", deleteFiles)
	t, err := s.store.GetTorrent(r.Context(), hash)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, t)
}

func (s *Server) addArchive(w http.ResponseWriter, r *http.Request) {
	var in store.ArchiveInput
	if !decode(w, r, &in) {
		return
	}
	hash := r.PathValue("hash")
	if err := s.store.AddArchive(r.Context(), hash, in); err != nil {
		s.fail(w, err)
		return
	}
	t, err := s.store.GetTorrent(r.Context(), hash)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

func (s *Server) updateArchive(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in store.ArchiveInput
	if !decode(w, r, &in) {
		return
	}
	if err := s.store.UpdateArchive(r.Context(), id, in); err != nil {
		s.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) deleteArchive(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.store.DeleteArchive(r.Context(), id); err != nil {
		s.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) addAdoption(w http.ResponseWriter, r *http.Request) {
	var in store.AdoptionInput
	if !decode(w, r, &in) {
		return
	}
	hash := r.PathValue("hash")
	if err := s.store.AddAdoption(r.Context(), hash, in); err != nil {
		s.fail(w, err)
		return
	}
	t, err := s.store.GetTorrent(r.Context(), hash)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

func (s *Server) deleteAdoption(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.store.DeleteAdoption(r.Context(), id); err != nil {
		s.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- alerts ---

func (s *Server) listAlerts(w http.ResponseWriter, r *http.Request) {
	open := r.URL.Query().Get("open") != "0"
	as, err := s.store.ListAlerts(r.Context(), open, "")
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, as)
}

func (s *Server) resolveAlert(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in store.ResolveInput
	if !decode(w, r, &in) {
		return
	}
	if err := s.store.ResolveAlert(r.Context(), id, in); err != nil {
		s.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) resolveAlerts(w http.ResponseWriter, r *http.Request) {
	var in struct {
		IDs []int64 `json:"ids"`
		store.ResolveInput
	}
	if !decode(w, r, &in) {
		return
	}
	if len(in.IDs) == 0 {
		writeError(w, 400, "no alerts selected")
		return
	}
	if err := s.store.ResolveAlerts(r.Context(), in.IDs, in.ResolveInput); err != nil {
		s.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- settings ---

func (s *Server) getSettings(w http.ResponseWriter, r *http.Request) {
	st, err := s.store.GetSettings(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, st)
}

// saveSettings changes the options sent; the ones left out keep their value.
func (s *Server) saveSettings(w http.ResponseWriter, r *http.Request) {
	st, err := s.store.GetSettings(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	if !decode(w, r, &st) {
		return
	}
	u, err := normalizePublicURL(st.PublicURL)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	st.PublicURL = u
	if st.PlanClientID > 0 {
		if _, err := s.store.GetClient(r.Context(), st.PlanClientID); errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusBadRequest, "the default client of the plan does not exist")
			return
		} else if err != nil {
			s.fail(w, err)
			return
		}
	}
	st, err = s.store.SaveSettings(r.Context(), st)
	if errors.Is(err, store.ErrInvalidSettings) {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, st)
}

// normalizePublicURL accepts "192.168.1.10:8080" or "http://nas.lan:8080/"
// and returns it as an http(s) URL without the trailing slash.
func normalizePublicURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("invalid address %q (e.g. http://192.168.1.10:8080)", raw)
	}
	return strings.TrimRight(u.String(), "/"), nil
}

// --- disks ---

func (s *Server) listDisks(w http.ResponseWriter, r *http.Request) {
	ds, err := s.store.ListDisks(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, ds)
}

// diskInput is a disk as sent by the form. The secret key of the bucket is
// write-only: nil keeps the stored one.
type diskInput struct {
	store.Disk
	S3 *s3Input `json:"s3"`
}

type s3Input struct {
	Endpoint  string  `json:"endpoint"`
	Region    string  `json:"region"`
	Bucket    string  `json:"bucket"`
	Prefix    string  `json:"prefix"`
	AccessKey string  `json:"accessKey"`
	SecretKey *string `json:"secretKey"`
}

// bucket validates the bucket settings and returns them with the secret
// key, taken from old when it was not sent again.
func (in *s3Input) bucket(old *store.DiskS3) (*store.DiskS3, error) {
	b := &store.DiskS3{
		Endpoint:  strings.TrimRight(strings.TrimSpace(in.Endpoint), "/"),
		Region:    strings.TrimSpace(in.Region),
		Bucket:    strings.TrimSpace(in.Bucket),
		Prefix:    bucket.NormalizePrefix(in.Prefix),
		AccessKey: strings.TrimSpace(in.AccessKey),
	}
	if b.Endpoint != "" && !strings.Contains(b.Endpoint, "://") {
		b.Endpoint = "https://" + b.Endpoint
	}
	if in.SecretKey != nil {
		b.SecretKey = strings.TrimSpace(*in.SecretKey)
	} else if old != nil {
		b.SecretKey = old.SecretKey
	}
	switch {
	case b.Endpoint == "" || b.Bucket == "":
		return nil, errors.New("endpoint and bucket are required")
	case strings.ContainsAny(b.Bucket, "/ "):
		return nil, fmt.Errorf("invalid bucket name %q: put the folder in the prefix", b.Bucket)
	case b.AccessKey == "" || b.SecretKey == "":
		return nil, errors.New("access key and secret key are required")
	}
	if _, err := bucket.Client(b); err != nil {
		return nil, err
	}
	return b, nil
}

func validDisk(w http.ResponseWriter, in *diskInput, old *store.DiskS3) bool {
	d := &in.Disk
	d.Label = strings.TrimSpace(d.Label)
	d.Serial = strings.TrimSpace(d.Serial)
	if d.Label == "" {
		writeError(w, http.StatusBadRequest, "the disk name is required")
		return false
	}
	d.S3 = nil
	if in.S3 != nil {
		b, err := in.S3.bucket(old)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return false
		}
		d.S3 = b
		if d.Kind == "" {
			d.Kind = "Cloud"
		}
	}
	if d.Kind == "" {
		d.Kind = "HDD"
	}
	return true
}

func (s *Server) createDisk(w http.ResponseWriter, r *http.Request) {
	var in diskInput
	if !decode(w, r, &in) || !validDisk(w, &in, nil) {
		return
	}
	d, err := s.store.CreateDisk(r.Context(), in.Disk)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, d)
}

func (s *Server) updateDisk(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	old, err := s.store.GetDisk(r.Context(), id)
	if err != nil {
		s.fail(w, err)
		return
	}
	var in diskInput
	if !decode(w, r, &in) || !validDisk(w, &in, old.S3) {
		return
	}
	in.ID = id
	d, err := s.store.UpdateDisk(r.Context(), in.Disk)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, d)
}

// scanDisk reads the disk's bucket now and returns what changed.
func (s *Server) scanDisk(w http.ResponseWriter, r *http.Request) {
	svc := s.current()
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	d, err := s.store.GetDisk(r.Context(), id)
	if err != nil {
		s.fail(w, err)
		return
	}
	if d.S3 == nil || svc.Buckets == nil {
		writeError(w, http.StatusBadRequest, "this archive is not linked to a bucket")
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 15*time.Minute)
	defer cancel()
	res, err := svc.Buckets.Scan(ctx, d)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	if d, err = s.store.GetDisk(r.Context(), id); err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"added": res.Added, "removed": res.Removed, "alerts": res.Alerts, "disk": d})
}

func (s *Server) bucketEntries(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	es, err := s.store.BucketEntries(r.Context(), id)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, es)
}

// testS3 checks the bucket settings of the form by reading the first page
// of the bucket. When editing an archive, the stored secret key is used if
// none was typed.
func (s *Server) testS3(w http.ResponseWriter, r *http.Request) {
	var in struct {
		s3Input
		ID *int64 `json:"id"`
	}
	if !decode(w, r, &in) {
		return
	}
	var old *store.DiskS3
	if in.ID != nil {
		if d, err := s.store.GetDisk(r.Context(), *in.ID); err == nil {
			old = d.S3
		}
	}
	b, err := in.bucket(old)
	if err != nil {
		writeJSON(w, 200, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	c, _ := bucket.Client(b)
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	page, err := c.ListPage(ctx, b.Prefix, "", 1000)
	if err != nil {
		writeJSON(w, 200, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "objects": len(page.Objects), "more": page.Truncated})
}

func (s *Server) deleteDisk(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.store.DeleteDisk(r.Context(), id); err != nil {
		s.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// importSmart creates or updates a disk from a SMART report sent as the raw
// request body (smartctl text or JSON output, CrystalDiskInfo export).
// The disk is ?id=N, a new one with ?new=1 (named ?label=…), or by default
// the one with the report's serial number, created if missing.
// ?dryRun=1 returns the result without saving it.
func (s *Server) importSmart(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := r.URL.Query()
	dryRun := q.Get("dryRun") == "1"
	body, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	info, err := smart.Parse(body)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var d store.Disk
	created := false
	switch {
	case q.Get("id") != "":
		id, err := strconv.ParseInt(q.Get("id"), 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}
		if d, err = s.store.GetDisk(ctx, id); err != nil {
			s.fail(w, err)
			return
		}
	case q.Get("new") == "1":
		created = true
	default:
		d, err = s.store.FindDiskBySerial(ctx, info.Serial)
		switch {
		case errors.Is(err, store.ErrNotFound):
			if info.Serial == "" && !dryRun {
				writeError(w, http.StatusBadRequest, "no serial number in the SMART data: give the disk to update (?id=) or create a new one (?new=1)")
				return
			}
			created = true
		case err != nil:
			s.fail(w, err)
			return
		}
	}
	if created {
		d = store.Disk{Label: firstNonEmpty(q.Get("label"), info.Model, info.Serial, "New disk"), Kind: "HDD"}
	}
	mergeSmart(&d, info)

	if !dryRun {
		if d, err = s.store.SaveDiskSmart(ctx, d); err != nil {
			s.fail(w, err)
			return
		}
		slog.Info("SMART data imported", "disk", d.Label, "serial", d.Serial, "created", created)
	}
	status := http.StatusOK
	if created && !dryRun {
		status = http.StatusCreated
	}
	writeJSON(w, status, map[string]any{"created": created, "disk": d, "smart": info})
}

// mergeSmart copies onto d what the SMART report knows, keeping everything
// else (name, place, notes) as the user set it.
func mergeSmart(d *store.Disk, info smart.Info) {
	if info.Model != "" {
		d.Model = info.Model
	}
	if info.Serial != "" {
		d.Serial = info.Serial
	}
	if info.Capacity > 0 {
		d.Capacity = info.Capacity
	}
	if info.Firmware != "" {
		d.Firmware = info.Firmware
	}
	if info.Health != "" {
		d.Health = info.Health
	}
	if info.PowerOnHours > 0 {
		d.PowerOnHours = info.PowerOnHours
	}
	// SMART can't tell a USB enclosure or a NAS apart: keep such a kind.
	switch d.Kind {
	case "", "HDD", "SSD", "NVMe":
		if info.Kind != "" {
			d.Kind = info.Kind
		}
	}
}

func firstNonEmpty(vs ...string) string {
	for _, v := range vs {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return ""
}

// --- adopters ---

func (s *Server) listAdopters(w http.ResponseWriter, r *http.Request) {
	as, err := s.store.ListAdopters(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, as)
}

func validAdopter(w http.ResponseWriter, a *store.Adopter) bool {
	a.Name = strings.TrimSpace(a.Name)
	a.Contact = strings.TrimSpace(a.Contact)
	if a.Name == "" {
		writeError(w, http.StatusBadRequest, "the adopter name is required")
		return false
	}
	return true
}

func (s *Server) createAdopter(w http.ResponseWriter, r *http.Request) {
	var a store.Adopter
	if !decode(w, r, &a) || !validAdopter(w, &a) {
		return
	}
	a, err := s.store.CreateAdopter(r.Context(), a)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, a)
}

func (s *Server) updateAdopter(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var a store.Adopter
	if !decode(w, r, &a) || !validAdopter(w, &a) {
		return
	}
	a.ID = id
	a, err := s.store.UpdateAdopter(r.Context(), a)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, a)
}

func (s *Server) deleteAdopter(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.store.DeleteAdopter(r.Context(), id); err != nil {
		s.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- clients ---

type clientInput struct {
	Name          string  `json:"name"`
	URL           string  `json:"url"`
	Username      string  `json:"username"`
	Password      *string `json:"password"` // nil = keep current
	SkipTLSVerify bool    `json:"skipTlsVerify"`
	Enabled       *bool   `json:"enabled"`
	// The Wayfinderr this client's downloads go to ("" none) and its API
	// key (nil = keep current).
	WayfinderrURL    string  `json:"wayfinderrUrl"`
	WayfinderrAPIKey *string `json:"wayfinderrApiKey"`
}

func (in *clientInput) validate(w http.ResponseWriter) bool {
	in.Name = strings.TrimSpace(in.Name)
	in.URL = strings.TrimRight(strings.TrimSpace(in.URL), "/")
	if in.Name == "" || in.URL == "" {
		writeError(w, http.StatusBadRequest, "name and URL are required")
		return false
	}
	u, err := url.Parse(in.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		writeError(w, http.StatusBadRequest, "invalid URL (e.g. http://192.168.1.10:8080)")
		return false
	}
	in.WayfinderrURL = strings.TrimRight(strings.TrimSpace(in.WayfinderrURL), "/")
	if in.WayfinderrAPIKey != nil {
		k := strings.TrimSpace(*in.WayfinderrAPIKey)
		in.WayfinderrAPIKey = &k
	}
	if in.WayfinderrURL != "" {
		u, err := url.Parse(in.WayfinderrURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			writeError(w, http.StatusBadRequest, "invalid Wayfinderr address (e.g. http://192.168.1.10:3000)")
			return false
		}
	}
	return true
}

// applyWayfinderr sets the Wayfinderr of c from in: no address, no key.
func (in *clientInput) applyWayfinderr(c *store.Client) {
	c.WayfinderrURL = in.WayfinderrURL
	if in.WayfinderrAPIKey != nil {
		c.WayfinderrAPIKey = *in.WayfinderrAPIKey
	}
	if c.WayfinderrURL == "" {
		c.WayfinderrAPIKey = ""
	}
}

func (s *Server) listClients(w http.ResponseWriter, r *http.Request) {
	cs, err := s.store.ListClients(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, cs)
}

func (s *Server) createClient(w http.ResponseWriter, r *http.Request) {
	var in clientInput
	if !decode(w, r, &in) || !in.validate(w) {
		return
	}
	c := store.Client{Name: in.Name, URL: in.URL, Username: in.Username, SkipTLSVerify: in.SkipTLSVerify, Enabled: true}
	if in.Password != nil {
		c.Password = *in.Password
	}
	if in.Enabled != nil {
		c.Enabled = *in.Enabled
	}
	in.applyWayfinderr(&c)
	if c.WayfinderrURL != "" && c.WayfinderrAPIKey == "" {
		writeError(w, http.StatusBadRequest, "the API key of Wayfinderr is required (its account menu, API key)")
		return
	}
	c, err := s.store.CreateClient(r.Context(), c)
	if err != nil {
		s.fail(w, err)
		return
	}
	s.syncInBackground()
	writeJSON(w, http.StatusCreated, c)
}

func (s *Server) updateClient(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in clientInput
	if !decode(w, r, &in) || !in.validate(w) {
		return
	}
	c, err := s.store.GetClient(r.Context(), id)
	if err != nil {
		s.fail(w, err)
		return
	}
	c.Name, c.URL, c.Username, c.SkipTLSVerify = in.Name, in.URL, in.Username, in.SkipTLSVerify
	if in.Password != nil {
		c.Password = *in.Password
	}
	if in.Enabled != nil {
		c.Enabled = *in.Enabled
	}
	in.applyWayfinderr(&c)
	if c.WayfinderrURL != "" && c.WayfinderrAPIKey == "" {
		writeError(w, http.StatusBadRequest, "the API key of Wayfinderr is required (its account menu, API key)")
		return
	}
	c, err = s.store.UpdateClient(r.Context(), c)
	if err != nil {
		s.fail(w, err)
		return
	}
	s.syncInBackground()
	writeJSON(w, 200, c)
}

func (s *Server) deleteClient(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.store.DeleteClient(r.Context(), id); err != nil {
		s.fail(w, err)
		return
	}
	s.syncInBackground()
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) testClient(w http.ResponseWriter, r *http.Request) {
	var in struct {
		clientInput
		ID *int64 `json:"id"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Name == "" {
		in.Name = "test"
	}
	if !in.validate(w) {
		return
	}
	password, wayfinderrKey := "", ""
	if in.Password != nil {
		password = *in.Password
	}
	if in.WayfinderrAPIKey != nil {
		wayfinderrKey = *in.WayfinderrAPIKey
	}
	if in.ID != nil {
		// Editing an existing client without retyping the password or the key.
		if c, err := s.store.GetClient(r.Context(), *in.ID); err == nil {
			if in.Password == nil {
				password = c.Password
			}
			if in.WayfinderrAPIKey == nil {
				wayfinderrKey = c.WayfinderrAPIKey
			}
		}
	}
	// The Wayfinderr of the client, when it has one: tested beside it.
	var wf map[string]any
	if in.WayfinderrURL != "" {
		wf = map[string]any{"ok": false}
		if wayfinderrKey == "" {
			wf["error"] = "the API key is missing"
		} else {
			wctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
			user, err := wayfinderr.New(in.WayfinderrURL, wayfinderrKey).Ping(wctx)
			cancel()
			if err != nil {
				wf["error"] = err.Error()
			} else {
				wf["ok"], wf["user"] = true, user
			}
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	q := qbit.New(in.URL, in.Username, password, in.SkipTLSVerify)
	v, err := q.Version(ctx)
	if err != nil {
		writeJSON(w, 200, map[string]any{"ok": false, "error": err.Error(), "wayfinderr": wf})
		return
	}
	ts, err := q.Torrents(ctx)
	if err != nil {
		writeJSON(w, 200, map[string]any{"ok": false, "error": err.Error(), "wayfinderr": wf})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "version": v, "torrents": len(ts), "wayfinderr": wf})
}

// --- sync ---

func (s *Server) syncState(w http.ResponseWriter, r *http.Request) {
	svc := s.current()
	writeJSON(w, 200, svc.Syncer.State())
}

func (s *Server) syncNow(w http.ResponseWriter, r *http.Request) {
	svc := s.current()
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 5*time.Minute)
	defer cancel()
	res, err := svc.Syncer.SyncAll(ctx)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, map[string]string{"result": res})
}

func (s *Server) syncInBackground() {
	svc := s.current()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		if _, err := svc.Syncer.SyncAll(ctx); err != nil {
			slog.Error("sync failed", "err", err)
		}
	}()
}

// --- webhook ---

// webhook accepts a "torrent removed" notification as JSON, form data or
// query parameters, so it can be called from qBittorrent scripts, curl,
// qbit_manage, n8n and similar tools.
func (s *Server) webhook(w http.ResponseWriter, r *http.Request) {
	svc := s.current()
	if svc.Config.WebhookToken != "" {
		tok := r.Header.Get("X-Bookrr-Token")
		if tok == "" {
			tok = r.URL.Query().Get("token")
		}
		if auth := r.Header.Get("Authorization"); tok == "" && strings.HasPrefix(auth, "Bearer ") {
			tok = strings.TrimPrefix(auth, "Bearer ")
		}
		if subtle.ConstantTimeCompare([]byte(tok), []byte(svc.Config.WebhookToken)) != 1 {
			writeError(w, http.StatusUnauthorized, "invalid token")
			return
		}
	}
	fields, err := webhookFields(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	pick := func(keys ...string) string {
		for _, k := range keys {
			if v := strings.TrimSpace(fields[k]); v != "" {
				return v
			}
		}
		return ""
	}
	hash := strings.ToLower(pick("hash", "infohash", "info_hash", "infohash_v1", "hash_v1", "torrent_hash", "id"))
	if hash == "" {
		writeError(w, http.StatusBadRequest, "the torrent hash is missing ('hash' field)")
		return
	}
	size, _ := strconv.ParseInt(pick("size", "total_size"), 10, 64)
	ev := store.WebhookRemoval{
		Hash:       hash,
		Name:       pick("name", "torrent_name", "title"),
		Tags:       store.NormalizeTags(pick("tags", "tag")),
		Category:   pick("category"),
		Size:       size,
		ClientName: pick("client", "client_name", "instance"),
	}
	created, err := s.store.HandleWebhookRemoval(r.Context(), ev, svc.Config.ReleaseTag)
	if err != nil {
		s.fail(w, err)
		return
	}
	slog.Info("removal webhook", "hash", hash, "name", ev.Name, "client", ev.ClientName, "alert", created)
	writeJSON(w, 200, map[string]any{"ok": true, "alert": created})
}

func webhookFields(r *http.Request) (map[string]string, error) {
	out := map[string]string{}
	for k, v := range r.URL.Query() {
		if len(v) > 0 {
			out[strings.ToLower(k)] = v[0]
		}
	}
	if r.Method != http.MethodPost || r.ContentLength == 0 {
		return out, nil
	}
	ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	switch ct {
	case "application/x-www-form-urlencoded", "multipart/form-data":
		if err := r.ParseMultipartForm(1 << 20); err != nil && !errors.Is(err, http.ErrNotMultipart) {
			return nil, err
		}
		for k, v := range r.PostForm {
			if len(v) > 0 {
				out[strings.ToLower(k)] = v[0]
			}
		}
	default:
		var body map[string]any
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
			if errors.Is(err, io.EOF) {
				return out, nil
			}
			return nil, errors.New("invalid JSON body")
		}
		flatten(out, body)
	}
	return out, nil
}

// flatten copies scalar values (also from one level of nesting, e.g.
// {"torrent": {"hash": ...}}) into out.
func flatten(out map[string]string, m map[string]any) {
	for k, v := range m {
		k = strings.ToLower(k)
		switch x := v.(type) {
		case string:
			out[k] = x
		case float64:
			out[k] = strconv.FormatFloat(x, 'f', -1, 64)
		case []any:
			parts := []string{}
			for _, p := range x {
				if s, ok := p.(string); ok {
					parts = append(parts, s)
				}
			}
			out[k] = strings.Join(parts, ",")
		case map[string]any:
			nested := map[string]string{}
			flatten(nested, x)
			for nk, nv := range nested {
				if _, exists := out[nk]; !exists {
					out[nk] = nv
				}
			}
		}
	}
}
