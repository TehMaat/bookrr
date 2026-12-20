package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tehmaat/bookrr/internal/config"
	"github.com/tehmaat/bookrr/internal/store"
	"github.com/tehmaat/bookrr/internal/syncer"
)

func TestDiskListing(t *testing.T) {
	ctx := context.Background()
	var mu sync.Mutex
	var deletes []string
	qb := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v2/torrents/delete" {
			r.ParseForm()
			mu.Lock()
			deletes = append(deletes, r.Form.Get("hashes")+" "+r.Form.Get("deleteFiles"))
			mu.Unlock()
		}
		fmt.Fprint(w, "Ok.")
	}))
	defer qb.Close()
	radarr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v3/history" && r.URL.Query().Get("downloadId") == strings.ToUpper(hashA):
			fmt.Fprint(w, `{"records":[{"eventType":"downloadFolderImported","movieId":5,"data":{"importedPath":"/movies/A/a.mkv"}}]}`)
		case r.URL.Path == "/api/v3/history":
			fmt.Fprint(w, `{"records":[]}`)
		case r.URL.Path == "/api/v3/movie/5" && r.Method == http.MethodGet:
			fmt.Fprint(w, `{"id":5,"title":"Film A","year":2020,"hasFile":true,"movieFile":{"path":"/movies/A/a.mkv"}}`)
		case r.URL.Path == "/api/v3/movie" && r.Method == http.MethodGet:
			fmt.Fprint(w, `[]`)
		case r.URL.Path == "/api/v3/movie/5" && r.Method == http.MethodDelete:
			mu.Lock()
			deletes = append(deletes, "radarr 5 "+r.URL.RawQuery)
			mu.Unlock()
		default:
			t.Errorf("radarr: unexpected %s %s", r.Method, r.URL)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer radarr.Close()

	st, err := store.Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	srv := New(config.Config{RadarrURL: radarr.URL, RadarrAPIKey: "K"}, st, syncer.New(st, "Personal Release", time.Minute),
		nil, nil, nil, nil, "test")
	h := srv.Handler()

	c, err := st.CreateClient(ctx, store.Client{Name: "seedbox", URL: qb.URL, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.ApplySnapshot(ctx, c, []store.SnapshotTorrent{
		{Hash: hashA, Name: "Film.A.2020.1080p-GRP", Size: 1000, SavePath: "/data", Progress: 1},
		{Hash: hashB, Name: "Film.B.2021.1080p-GRP", Size: 2000, SavePath: "/data", Progress: 1},
		{Hash: hashC, Name: "Film.C.2022.1080p-GRP.mkv", Size: 3000, SavePath: "/data", Progress: 1},
	}); err != nil {
		t.Fatal(err)
	}
	var disk struct {
		ID int64 `json:"id"`
	}
	call(t, h, "POST", "/api/disks", map[string]any{"label": "Archive 04", "kind": "HDD"}, &disk)

	text := "1000 Films/Film.A.2020.1080p-GRP/a.mkv\n1500 Films/Film.B.2021.1080p-GRP/b.mkv\n3000 Films/Film.C.2022.1080p-GRP.mkv\n10 notes.txt\n"
	var p listingPreview
	if code := call(t, h, "POST", fmt.Sprintf("/api/disks/%d/listing", disk.ID), map[string]any{"listing": text, "prefix": "/Archive/"}, &p); code != 200 {
		t.Fatalf("preview: %d %+v", code, p)
	}
	checks := map[string]string{}
	for _, it := range p.Items {
		checks[it.Name] = it.Check + " " + it.Path
	}
	want := map[string]string{
		"Film.A.2020.1080p-GRP":     "complete Archive/Films/Film.A.2020.1080p-GRP",
		"Film.B.2021.1080p-GRP":     "incomplete Archive/Films/Film.B.2021.1080p-GRP",
		"Film.C.2022.1080p-GRP.mkv": "complete Archive/Films/Film.C.2022.1080p-GRP.mkv",
	}
	if fmt.Sprint(checks) != fmt.Sprint(want) || len(p.Unmatched) != 1 || !p.Radarr || p.Sonarr {
		t.Fatalf("preview %+v", p)
	}
	if p.Items[0].Radarr == nil || p.Items[0].Radarr.ID != 5 || !p.Items[0].Radarr.SameFile {
		t.Fatalf("radarr %+v", p.Items[0].Radarr)
	}

	apply := map[string]any{"listing": text, "prefix": "Archive", "items": []map[string]any{
		{"hash": hashA, "clients": true, "radarr": true},
		{"hash": hashB, "clients": true},
		{"hash": hashC, "clients": true, "radarr": true},
	}}
	var bad map[string]string
	if code := call(t, h, "POST", fmt.Sprintf("/api/disks/%d/listing/apply", disk.ID), apply, &bad); code != http.StatusBadRequest {
		t.Fatalf("without the choice on the files: %d %v", code, bad)
	}
	apply["deleteFiles"] = false
	var res struct {
		Results []listingResult `json:"results"`
	}
	if code := call(t, h, "POST", fmt.Sprintf("/api/disks/%d/listing/apply", disk.ID), apply, &res); code != 200 {
		t.Fatalf("apply: %d", code)
	}
	out, _ := json.Marshal(res)
	if fmt.Sprint(deletes) != fmt.Sprintf("[%s false radarr 5 addImportExclusion=false&deleteFiles=true %s false]", hashA, hashC) {
		t.Fatalf("deletes %v\n%s", deletes, out)
	}
	steps := func(i int) string {
		var s []string
		for _, st := range res.Results[i].Steps {
			s = append(s, fmt.Sprintf("%s:%t", st.What, st.OK))
		}
		return strings.Join(s, " ")
	}
	if steps(0) != "Archive:true seedbox:true Radarr:true" || steps(1) != "Disk:false" || steps(2) != "Archive:true seedbox:true" {
		t.Fatalf("steps %s", out)
	}

	a, _ := st.GetTorrent(ctx, hashA)
	if len(a.Locations) != 0 || len(a.Archives) != 1 || a.Archives[0].Path != "Archive/Films/Film.A.2020.1080p-GRP" {
		t.Fatalf("A after: %+v", a)
	}
	b, _ := st.GetTorrent(ctx, hashB)
	if len(b.Locations) != 1 || len(b.Archives) != 0 {
		t.Fatalf("B must be untouched: %+v", b)
	}

	// Again: already archived, nothing left on the clients, so no choice on
	// the files is needed.
	call(t, h, "POST", fmt.Sprintf("/api/disks/%d/listing", disk.ID), map[string]any{"listing": text}, &p)
	if !p.Items[0].Archived || len(p.Items[0].Locations) != 0 {
		t.Fatalf("second preview %+v", p.Items[0])
	}
	again := map[string]any{"listing": text, "prefix": "Archive", "items": []map[string]any{{"hash": hashA, "clients": true}}}
	if code := call(t, h, "POST", fmt.Sprintf("/api/disks/%d/listing/apply", disk.ID), again, &res); code != 200 || steps(0) != "Archive:true" {
		t.Fatalf("again: %d %+v", code, res)
	}
}

const (
	hashA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	hashB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	hashC = "cccccccccccccccccccccccccccccccccccccccc"
)

// Copies of the files Radarr and Sonarr imported (renamed, through a
// hardlink) are recognized by the sizes of the torrent's files.
func TestDiskListingByContent(t *testing.T) {
	ctx := context.Background()
	const mb = int64(1) << 20
	var files sync.Map // hash → reads
	qb := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/torrents/files" {
			fmt.Fprint(w, "Ok.")
			return
		}
		h := r.URL.Query().Get("hash")
		n, _ := files.LoadOrStore(h, new(int))
		*n.(*int)++
		switch h {
		case hashA: // a film: the mkv, an nfo, a sample
			fmt.Fprintf(w, `[{"name":"Film.A/a.mkv","size":%d,"priority":1},{"name":"Film.A/a.nfo","size":900,"priority":1},{"name":"Film.A/sample.mkv","size":%d,"priority":1}]`, 4000*mb+1, 30*mb)
		case hashB: // a season of two episodes, one of them not downloaded
			fmt.Fprintf(w, `[{"name":"Show.S01/e01.mkv","size":%d,"priority":1},{"name":"Show.S01/e02.mkv","size":%d,"priority":1},{"name":"Show.S01/e03.mkv","size":%d,"priority":0}]`, 700*mb+3, 710*mb+5, 720*mb)
		default:
			fmt.Fprint(w, `[]`)
		}
	}))
	defer qb.Close()
	radarr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v3/movie":
			fmt.Fprintf(w, `[{"id":9,"title":"Film C","year":2022,"hasFile":true,"movieFile":{"size":%d,"path":"/movies/Film C (2022)/Film C (2022).mkv"}}]`, 3000*mb+7)
		case "/api/v3/history/movie":
			fmt.Fprintf(w, `[{"eventType":"downloadFolderImported","movieId":9,"downloadId":"%s","data":{"importedPath":"/movies/Film C (2022)/Film C (2022).mkv"}}]`, strings.ToUpper(hashC))
		case "/api/v3/history":
			fmt.Fprint(w, `{"records":[]}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer radarr.Close()

	st, err := store.Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	h := New(config.Config{RadarrURL: radarr.URL, RadarrAPIKey: "K"}, st, syncer.New(st, "Personal Release", time.Minute),
		nil, nil, nil, nil, "test").Handler()
	c, _ := st.CreateClient(ctx, store.Client{Name: "seedbox", URL: qb.URL, Enabled: true})
	st.ApplySnapshot(ctx, c, []store.SnapshotTorrent{
		{Hash: hashA, Name: "Film.A.2020.1080p-GRP", Size: 4030 * mb, Progress: 1},
		{Hash: hashB, Name: "Show.S01.1080p-GRP", Size: 1410 * mb, Progress: 1},
	})
	// Film C is no longer on a client: Radarr still has it.
	st.CreateManualTorrent(ctx, store.ManualInput{TorrentInput: store.TorrentInput{Hash: hashC, Name: "Film.C.2022.1080p-GRP", Size: 3000 * mb}})
	var disk struct {
		ID int64 `json:"id"`
	}
	call(t, h, "POST", "/api/disks", map[string]any{"label": "Archive 05", "kind": "HDD"}, &disk)

	text := fmt.Sprintf("%d Films/Film A (2020)/Film A (2020) Bluray-1080p.mkv\n12 Films/Film A (2020)/Film A (2020).it.srt\n%d TV/Show/Season 01/Show - S01E01.mkv\n%d TV/Show/Season 01/Show - S01E02.mkv\n%d Films/Film C (2022)/Film C (2022).mkv\n",
		4000*mb+1, 700*mb+3, 710*mb+5, 3000*mb+7)
	for range 2 {
		var p listingPreview
		if code := call(t, h, "POST", fmt.Sprintf("/api/disks/%d/listing", disk.ID), map[string]any{"listing": text}, &p); code != 200 {
			t.Fatalf("preview: %d", code)
		}
		got := map[string]string{}
		for _, it := range p.Items {
			got[it.Name] = it.Via + " " + it.Check + " " + it.Path
		}
		want := map[string]string{
			"Film.A.2020.1080p-GRP": "size complete Films/Film A (2020)",
			"Show.S01.1080p-GRP":    "size complete TV/Show/Season 01",
			"Film.C.2022.1080p-GRP": "radarr complete Films/Film C (2022)",
		}
		if fmt.Sprint(got) != fmt.Sprint(want) || len(p.Unmatched) != 0 || p.RadarrError != "" {
			t.Fatalf("preview\n got %v\nwant %v\n%+v", got, want, p)
		}
	}
	// The files of a torrent are read from the client once.
	if n, _ := files.Load(hashA); *n.(*int) != 1 {
		t.Errorf("files of A read %d times", *n.(*int))
	}
}

// A film Radarr imported by hand is found by the size of its file, any
// film can be chosen by hand, and both link to Radarr's interface.
func TestDiskListingRadarrBySizeAndByHand(t *testing.T) {
	ctx := context.Background()
	const mb = int64(1) << 20
	var mu sync.Mutex
	var deleted []string
	radarr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v3/history":
			fmt.Fprint(w, `{"records":[]}`)
		case r.URL.Path == "/api/v3/history/movie":
			// Imported by hand: no download.
			fmt.Fprint(w, `[{"eventType":"movieFileImported","movieId":1,"data":{}}]`)
		case r.URL.Path == "/api/v3/movie":
			fmt.Fprintf(w, `[{"id":1,"title":"Barbie","year":2023,"titleSlug":"barbie-2023","hasFile":true,"movieFile":{"size":%d,"path":"/m/Barbie (2023)/Barbie (2023) - Remux-2160p.mkv","originalFilePath":"Barbie-SEG_MainFeature_t01.mkv"}},
				{"id":2,"title":"Batman","year":1989,"titleSlug":"batman-1989","hasFile":true,"movieFile":{"size":5,"path":"/m/Batman (1989)/b.mkv"}}]`, 60000*mb+3)
		case r.URL.Path == "/api/v3/movie/2" && r.Method == http.MethodGet:
			fmt.Fprint(w, `{"id":2,"title":"Batman","year":1989,"titleSlug":"batman-1989","hasFile":true,"movieFile":{"size":5,"path":"/m/Batman (1989)/b.mkv"}}`)
		case strings.HasPrefix(r.URL.Path, "/api/v3/movie/") && r.Method == http.MethodDelete:
			mu.Lock()
			deleted = append(deleted, r.URL.Path)
			mu.Unlock()
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer radarr.Close()
	st, err := store.Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	cfg := config.Config{RadarrURL: radarr.URL, RadarrAPIKey: "K", RadarrLinkURL: "http://nas:7878"}
	h := New(cfg, st, nil, nil, nil, nil, nil, "test").Handler()
	for _, ti := range []store.TorrentInput{
		{Hash: hashA, Name: "BARBIE.2023.REMUX.2160P", Size: 60000*mb + 3},
		{Hash: hashB, Name: "Batman.1989.1080p", Size: 9000 * mb},
	} {
		if _, err := st.CreateManualTorrent(ctx, store.ManualInput{TorrentInput: ti}); err != nil {
			t.Fatal(err)
		}
	}
	var disk struct {
		ID int64 `json:"id"`
	}
	call(t, h, "POST", "/api/disks", map[string]any{"label": "Archive 06", "kind": "HDD"}, &disk)
	text := fmt.Sprintf("%d BARBIE.2023.REMUX.2160P/barbie.mkv\n%d Batman.1989.1080p/batman.mkv\n", 60000*mb+3, 9000*mb)

	var p listingPreview
	call(t, h, "POST", fmt.Sprintf("/api/disks/%d/listing", disk.ID), map[string]any{"listing": text}, &p)
	if len(p.Items) != 2 || p.Items[0].Radarr == nil || p.Items[0].Radarr.ID != 1 || p.Items[0].Radarr.Via != "size" ||
		p.Items[0].Radarr.URL != "http://nas:7878/movie/barbie-2023" || p.Items[1].Radarr != nil {
		t.Fatalf("preview %+v %+v", p.Items, p.Items[0].Radarr)
	}

	var found struct {
		Movies []struct {
			ID  int64  `json:"id"`
			URL string `json:"url"`
		} `json:"movies"`
	}
	call(t, h, "GET", "/api/radarr/movies?q=batman", nil, &found)
	if len(found.Movies) != 1 || found.Movies[0].ID != 2 || found.Movies[0].URL != "http://nas:7878/movie/batman-1989" {
		t.Fatalf("search %+v", found)
	}

	var res struct {
		Results []listingResult `json:"results"`
	}
	call(t, h, "POST", fmt.Sprintf("/api/disks/%d/listing/apply", disk.ID), map[string]any{"listing": text, "items": []map[string]any{
		{"hash": hashA, "radarr": true},
		{"hash": hashB, "radarr": true, "radarrId": 2},
	}}, &res)
	if fmt.Sprint(deleted) != "[/api/v3/movie/1 /api/v3/movie/2]" {
		t.Fatalf("deleted %v %+v", deleted, res)
	}
}

// The torrents on no client: a size written by hand ("58.3 GB") is checked
// within its last digit, and a torrent named like on the tracker is found
// by its exact size, never by a size written by hand.
func TestDiskListingOnNoClient(t *testing.T) {
	ctx := context.Background()
	const gb = int64(1) << 30
	st, err := store.Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	h := New(config.Config{}, st, nil, nil, nil, nil, nil, "test").Handler()
	for _, ti := range []store.TorrentInput{
		// Added by hand as "58.3 GB".
		{Hash: hashA, Name: "Film.D.2017.REMUX.2160P-GRP", Size: 62599148339},
		// From the tracker: its title, the exact size of its one file.
		{Hash: hashB, Name: "Film E 2021 2160p UHD VU REMUX-GRP", Size: 50083503234},
		// Added by hand as "52 GB": a file of 52 GB is not enough.
		{Hash: hashC, Name: "Film F 2009 2160p UHD VU REMUX-GRP", Size: 52 * gb},
	} {
		if _, err := st.CreateManualTorrent(ctx, store.ManualInput{TorrentInput: ti}); err != nil {
			t.Fatal(err)
		}
	}
	var disk struct {
		ID int64 `json:"id"`
	}
	call(t, h, "POST", "/api/disks", map[string]any{"label": "Archive 07", "kind": "HDD"}, &disk)
	text := fmt.Sprintf("%d Film.D.2017.REMUX.2160P-GRP/Film.D.2017.REMUX.2160P-GRP.mkv\n%d Film.E.2021.REMUX.2160P-GRP/Film.E.2021.REMUX.2160P-GRP.mkv\n%d Film.F.2009.REMUX.2160P-GRP/Film.F.2009.REMUX.2160P-GRP.mkv\n",
		62555790993, 50083503234, 52*gb)

	var p listingPreview
	if code := call(t, h, "POST", fmt.Sprintf("/api/disks/%d/listing", disk.ID), map[string]any{"listing": text}, &p); code != 200 {
		t.Fatalf("preview: %d", code)
	}
	got := map[string]string{}
	for _, it := range p.Items {
		got[it.Name] = it.Via + " " + it.Check + " " + it.Path
	}
	want := map[string]string{
		"Film.D.2017.REMUX.2160P-GRP":        "name complete Film.D.2017.REMUX.2160P-GRP",
		"Film E 2021 2160p UHD VU REMUX-GRP": "size complete Film.E.2021.REMUX.2160P-GRP",
	}
	if fmt.Sprint(got) != fmt.Sprint(want) || len(p.Unmatched) != 1 || p.Unmatched[0].Name != "Film.F.2009.REMUX.2160P-GRP" {
		t.Fatalf("preview\n got %v\nwant %v\n%+v", got, want, p.Unmatched)
	}
}

// bencoded .torrent file with this content name and these files.
func dotTorrent(name string, files ...int64) []byte {
	s := func(v string) string { return fmt.Sprintf("%d:%s", len(v), v) }
	info := "d"
	if len(files) == 1 {
		info += s("length") + fmt.Sprintf("i%de", files[0])
	} else {
		info += s("files") + "l"
		for i, f := range files {
			info += "d" + s("length") + fmt.Sprintf("i%de", f) + s("path") + "l" + s(fmt.Sprintf("f%d.mkv", i)) + "ee"
		}
		info += "e"
	}
	info += s("name") + s(name) + s("piece length") + "i16777216e" + s("pieces") + "0:" + "e"
	return []byte("d" + s("announce") + s("https://tracker.example.org/announce") + s("info") + info + "e")
}

// The uploads on the tracker are found on the disk by the name inside their
// .torrent file (not their title) or by their size, those bookrr does not
// have included, and a torrent of bookrr at the same place on no client is
// merged into the upload: one torrent, archived once.
func TestDiskListingUploads(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	h := New(config.Config{}, st, nil, nil, nil, nil, nil, "test").Handler()
	const (
		hashD = "dddddddddddddddddddddddddddddddddddddddd"
		hashE = "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"
		hashF = "ffffffffffffffffffffffffffffffffffffffff"
		hashG = "9999999999999999999999999999999999999999"
	)
	if _, err := st.SaveTrackerReleases(ctx, []store.TrackerUpload{
		{ID: 1, Name: "Film Uno 1984 2160p UHD VU REMUX DD 5.1-GRP", Size: 73533422347, PersonalRelease: true, DetailsLink: "https://tracker.example.org/torrents/1"},
		{ID: 2, Name: "Film Tre 2009 2160p UHD VU REMUX DTS-HD MA 5.1-GRP", Size: 55811203168, PersonalRelease: true, DetailsLink: "https://tracker.example.org/torrents/2"},
		{ID: 3, Name: "Film Quattro 2021 2160p UHD VU REMUX TrueHD 7.1-GRP", Size: 50083503234, PersonalRelease: true, DetailsLink: "https://tracker.example.org/torrents/3"},
		{ID: 4, Name: "Film Cinque 2013 2160p UHD VU REMUX MLP-GRP", Size: 54536083582, PersonalRelease: true, DetailsLink: "https://tracker.example.org/torrents/4"},
	}); err != nil {
		t.Fatal(err)
	}
	for _, r := range []struct {
		id   int64
		hash string
		file []byte
	}{
		{1, hashD, dotTorrent("Film.Uno.1984.REMUX.2160P-GRP", 73533422347, 1200)},
		{2, hashE, dotTorrent("Film.Tre.2009.REMUX.2160P-GRP.mkv", 55811203168)},
		{3, hashF, nil},
		{4, hashG, nil},
	} {
		if err := st.SetTrackerReleaseHash(ctx, r.id, r.hash, r.file); err != nil {
			t.Fatal(err)
		}
	}
	// Film Uno was imported by hand with the name of its folder and a
	// rounded size, and already archived on the disk.
	manual, err := st.CreateManualTorrent(ctx, store.ManualInput{TorrentInput: store.TorrentInput{
		Hash: store.ManualHashPrefix + "0001", Name: "Film.Uno.1984.REMUX.2160P-GRP", Size: 73578924933}})
	if err != nil {
		t.Fatal(err)
	}
	// Film Cinque too, not archived yet; its upload has no .torrent file.
	manual2, err := st.CreateManualTorrent(ctx, store.ManualInput{TorrentInput: store.TorrentInput{
		Hash: store.ManualHashPrefix + "0002", Name: "Film.Cinque.2013.REMUX.2160P-GRP", Size: 54546084659}})
	if err != nil {
		t.Fatal(err)
	}
	var disk struct {
		ID int64 `json:"id"`
	}
	call(t, h, "POST", "/api/disks", map[string]any{"label": "Archive 08", "kind": "HDD"}, &disk)
	if err := st.AddArchive(ctx, manual.Hash, store.ArchiveInput{DiskID: &disk.ID, Path: "Film.Uno.1984.REMUX.2160P-GRP"}); err != nil {
		t.Fatal(err)
	}
	text := fmt.Sprintf("%d Film.Uno.1984.REMUX.2160P-GRP/Film.Uno.1984.REMUX.2160P-GRP.mkv\n%d Film.Tre.2009.REMUX.2160P-GRP/Film.Tre.2009.REMUX.2160P-GRP.mkv\n%d Film.Quattro.2021.REMUX.2160P-GRP/Film.Quattro.2021.REMUX.2160P-GRP.mkv\n%d Film.Cinque.2013.REMUX.2160P-GRP/Film.Cinque.2013.REMUX.2160P-GRP.mkv\n",
		73533422347, 55811203168, 50083503234, 54536083582)

	var p listingPreview
	if code := call(t, h, "POST", fmt.Sprintf("/api/disks/%d/listing", disk.ID), map[string]any{"listing": text}, &p); code != 200 {
		t.Fatalf("preview: %d", code)
	}
	got := map[string]string{}
	for _, it := range p.Items {
		got[it.Hash] = fmt.Sprintf("%s %s %s release=%d merge=%v archived=%t", it.Via, it.Check, it.Path, it.ReleaseID, it.Merge, it.Archived)
	}
	want := map[string]string{
		hashD: fmt.Sprintf("name complete Film.Uno.1984.REMUX.2160P-GRP release=1 merge=[{%s Film.Uno.1984.REMUX.2160P-GRP}] archived=true", manual.Hash),
		hashE: "name complete Film.Tre.2009.REMUX.2160P-GRP release=2 merge=[] archived=false",
		hashF: "size complete Film.Quattro.2021.REMUX.2160P-GRP release=3 merge=[] archived=false",
		hashG: fmt.Sprintf("size complete Film.Cinque.2013.REMUX.2160P-GRP release=4 merge=[{%s Film.Cinque.2013.REMUX.2160P-GRP}] archived=false", manual2.Hash),
	}
	if fmt.Sprint(got) != fmt.Sprint(want) || len(p.Unmatched) != 0 {
		t.Fatalf("preview\n got %v\nwant %v\n%+v", got, want, p.Unmatched)
	}

	apply := map[string]any{"listing": text, "items": []map[string]any{{"hash": hashD}, {"hash": hashE}, {"hash": hashF}, {"hash": hashG}}}
	var res struct {
		Results []listingResult `json:"results"`
	}
	if code := call(t, h, "POST", fmt.Sprintf("/api/disks/%d/listing/apply", disk.ID), apply, &res); code != 200 {
		t.Fatalf("apply: %d", code)
	}
	for _, r := range res.Results {
		for _, s := range r.Steps {
			if !s.OK {
				t.Errorf("%s: %s %s", r.Name, s.What, s.Message)
			}
		}
	}
	ts, err := st.ListTorrents(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var rows []string
	for _, x := range ts {
		var arch []string
		for _, a := range x.Archives {
			arch = append(arch, a.Path)
		}
		rows = append(rows, fmt.Sprintf("%s %s %v", x.Hash[:1], x.Status, arch))
	}
	sort.Strings(rows)
	if fmt.Sprint(rows) != "[9 archived [Film.Cinque.2013.REMUX.2160P-GRP] d archived [Film.Uno.1984.REMUX.2160P-GRP] e archived [Film.Tre.2009.REMUX.2160P-GRP] f archived [Film.Quattro.2021.REMUX.2160P-GRP]]" {
		t.Fatalf("torrents %v", rows)
	}
	// Read again, the disk holds the same four torrents and nothing to do.
	call(t, h, "POST", fmt.Sprintf("/api/disks/%d/listing", disk.ID), map[string]any{"listing": text}, &p)
	for _, it := range p.Items {
		if it.ReleaseID != 0 || len(it.Merge) != 0 || !it.Archived {
			t.Errorf("read again: %+v", it)
		}
	}
	if len(p.Items) != 4 {
		t.Errorf("read again: %d rows", len(p.Items))
	}
}

// Only the torrents on no client that are not uploads are merged: a torrent
// on a client, or another upload, is really another torrent.
func TestOneRowPerCopy(t *testing.T) {
	onClient := []listingLocation{{ClientID: 1, ClientName: "seedbox"}}
	rows := oneRowPerCopy([]listingItem{
		{Hash: "manual", Path: "A", Merge: []listingMerge{}, Archived: true},
		{Hash: "upload", Path: "A", Merge: []listingMerge{}, release: true},
		{Hash: "client", Path: "A", Merge: []listingMerge{}, Locations: onClient},
		{Hash: "upload2", Path: "A", Merge: []listingMerge{}, release: true},
		{Hash: "alone", Path: "B", Merge: []listingMerge{}},
	})
	var got []string
	for _, r := range rows {
		got = append(got, fmt.Sprintf("%s %v %t", r.Hash, r.Merge, r.Archived))
	}
	if fmt.Sprint(got) != "[upload [{manual }] true client [] false upload2 [] false alone [] false]" {
		t.Fatalf("%v", got)
	}
}
