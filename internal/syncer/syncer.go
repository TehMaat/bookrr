// Package syncer periodically pulls torrents from every qBittorrent client.
package syncer

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/tehmaat/bookrr/internal/qbit"
	"github.com/tehmaat/bookrr/internal/store"
)

type Syncer struct {
	store      *store.Store
	releaseTag string
	interval   time.Duration

	mu       sync.Mutex // serializes runs
	clientMu sync.Mutex
	clients  map[int64]cachedClient

	stateMu sync.RWMutex
	state   State
}

type cachedClient struct {
	key string
	c   *qbit.Client
}

type State struct {
	Running    bool    `json:"running"`
	LastRunAt  *string `json:"lastRunAt"`
	LastResult string  `json:"lastResult"`
	NextRunAt  *string `json:"nextRunAt"`
}

func New(s *store.Store, releaseTag string, interval time.Duration) *Syncer {
	return &Syncer{store: s, releaseTag: releaseTag, interval: interval, clients: map[int64]cachedClient{}}
}

func (s *Syncer) State() State {
	s.stateMu.RLock()
	defer s.stateMu.RUnlock()
	return s.state
}

// Run syncs immediately and then on every tick until ctx is done.
func (s *Syncer) Run(ctx context.Context) {
	t := time.NewTicker(s.interval)
	defer t.Stop()
	for {
		s.setNext(time.Now().Add(s.interval))
		if _, err := s.SyncAll(ctx); err != nil && ctx.Err() == nil {
			slog.Error("sync failed", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func (s *Syncer) setNext(t time.Time) {
	s.stateMu.Lock()
	v := t.UTC().Format(time.RFC3339)
	s.state.NextRunAt = &v
	s.stateMu.Unlock()
}

// Qbit returns a (cached) API client for a configured client.
func (s *Syncer) Qbit(c store.Client) *qbit.Client {
	key := fmt.Sprintf("%s\x00%s\x00%s\x00%t", c.URL, c.Username, c.Password, c.SkipTLSVerify)
	s.clientMu.Lock()
	defer s.clientMu.Unlock()
	if cc, ok := s.clients[c.ID]; ok && cc.key == key {
		return cc.c
	}
	q := qbit.New(c.URL, c.Username, c.Password, c.SkipTLSVerify)
	s.clients[c.ID] = cachedClient{key: key, c: q}
	return q
}

// SyncAll pulls every enabled client. Clients that fail keep their previous
// locations so a temporary outage never looks like a mass removal.
func (s *Syncer) SyncAll(ctx context.Context) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.stateMu.Lock()
	s.state.Running = true
	s.stateMu.Unlock()
	result, err := s.syncAll(ctx)
	s.stateMu.Lock()
	ts := time.Now().UTC().Format(time.RFC3339)
	s.state.Running = false
	s.state.LastRunAt = &ts
	if err != nil {
		s.state.LastResult = err.Error()
	} else {
		s.state.LastResult = result
	}
	s.stateMu.Unlock()
	return result, err
}

func (s *Syncer) syncAll(ctx context.Context) (string, error) {
	clients, err := s.store.ListClients(ctx)
	if err != nil {
		return "", err
	}
	var removed []store.Removal
	ok, failed, total := 0, 0, 0
	for _, c := range clients {
		if !c.Enabled {
			continue
		}
		cctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		ts, err := s.Qbit(c).Torrents(cctx)
		cancel()
		if err != nil {
			failed++
			slog.Warn("client unreachable", "client", c.Name, "err", err)
			if err := s.store.SetClientSyncResult(ctx, c.ID, 0, err); err != nil {
				return "", err
			}
			continue
		}
		snap := make([]store.SnapshotTorrent, 0, len(ts))
		for _, t := range ts {
			hash := strings.ToLower(t.Hash)
			if hash == "" {
				continue
			}
			size := t.Size
			if t.TotalSize > size {
				size = t.TotalSize
			}
			snap = append(snap, store.SnapshotTorrent{
				Hash: hash, Name: t.Name, Size: size, Tags: store.NormalizeTags(t.Tags), Category: t.Category,
				Tracker: t.Tracker, SavePath: t.SavePath, State: t.State, Progress: t.Progress, Ratio: t.Ratio, AddedOn: t.AddedOn,
			})
		}
		r, err := s.store.ApplySnapshot(ctx, c, snap)
		if err != nil {
			return "", fmt.Errorf("saving %s: %w", c.Name, err)
		}
		removed = append(removed, r...)
		ok++
		total += len(snap)
	}
	alerts, err := s.store.FinalizeSync(ctx, removed, s.releaseTag)
	if err != nil {
		return "", err
	}
	// The clients seeding the uploads changed: so did who else seeds them.
	if err := s.store.RefreshArchivable(ctx); err != nil {
		return "", err
	}
	downloaded, toWayfinderr, dropped, pairs, err := s.syncPlan(ctx)
	if err != nil {
		return "", err
	}
	result := fmt.Sprintf("%d clients synced, %d with errors, %d torrents, %d new alerts", ok, failed, total, alerts)
	if downloaded > 0 {
		result += fmt.Sprintf(", %d plan films downloaded", downloaded)
	}
	if toWayfinderr > 0 {
		result += fmt.Sprintf(", %d .torrent files sent to Wayfinderr", toWayfinderr)
	}
	if dropped > 0 {
		result += fmt.Sprintf(", %d released .torrent files dropped", dropped)
	}
	if pairs > 0 {
		result += fmt.Sprintf(", %d merge pairs planned on Wayfinderr", pairs)
	}
	slog.Info("sync complete", "ok", ok, "failed", failed, "torrents", total, "removed", len(removed), "alerts", alerts,
		"planDownloaded", downloaded)
	return result, nil
}

// syncPlan moves the release plan on after a sync of the clients, unless the
// plan moved to Wayfinderr (issue #109): then it is left as it is.
func (s *Syncer) syncPlan(ctx context.Context) (downloaded, toWayfinderr, dropped, pairs int, err error) {
	moved, err := s.store.PlanMoved(ctx)
	if err != nil || moved {
		return 0, 0, 0, 0, err
	}
	// The films of the plan whose torrents are now complete.
	downloaded, err = s.store.PromoteDownloadedPlan(ctx)
	if err != nil {
		return 0, 0, 0, 0, fmt.Errorf("release plan: %w", err)
	}
	// The .torrent files of the plan for the Wayfinderr of the clients: a
	// Wayfinderr that does not answer never fails the sync.
	toWayfinderr, dropped, err = Wayfinderr(ctx, s.store)
	if err != nil {
		if ctx.Err() != nil {
			return 0, 0, 0, 0, err
		}
		slog.Error("plan torrents for Wayfinderr", "err", err)
	}
	// The pairs of the merge films on Wayfinderr: planned, read again.
	pairs, err = MergePlans(ctx, s.store)
	if err != nil {
		if ctx.Err() != nil {
			return 0, 0, 0, 0, err
		}
		slog.Error("merge pairs on Wayfinderr", "err", err)
	}
	return downloaded, toWayfinderr, dropped, pairs, nil
}
