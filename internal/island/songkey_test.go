package island

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"jbnplayer/internal/songkey"
)

// skWorld is a fake Navidrome plus a fake songkey whose job "j1" moves
// through the states the test sets.
type skWorld struct {
	mu       sync.Mutex
	state    string // state of j1
	filedIn  bool   // the new song is in the DETODO playlist
	statusOK bool
	jobs     map[string]string // extra jobs: id -> JSON of /status?job=id
	targets  bool              // this songkey knows /playlists and /metube/clear
	gymAsked int               // times the Gym playlist was read from Navidrome
	asked    []string          // ids asked to /status?job=, in order
	s        *service
}

func newSkWorld(t *testing.T) *skWorld {
	t.Helper()
	w := &skWorld{state: "received", statusOK: true}
	nav := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		w.mu.Lock()
		defer w.mu.Unlock()
		switch {
		case strings.Contains(r.URL.Path, "search3"):
			if r.URL.Query().Get("songOffset") != "0" {
				io.WriteString(rw, `{"subsonic-response":{"status":"ok","searchResult3":{}}}`)
				return
			}
			io.WriteString(rw, `{"subsonic-response":{"status":"ok","searchResult3":{"song":[{"id":"s1","title":"Old","artist":"A"}]}}}`)
		case strings.Contains(r.URL.Path, "getPlaylists"):
			io.WriteString(rw, `{"subsonic-response":{"status":"ok","playlists":{"playlist":[{"id":"pl-all","name":"DETODO"}]}}}`)
		case strings.Contains(r.URL.Path, "getPlaylist"):
			if r.URL.Query().Get("id") == "gym" {
				w.gymAsked++
			}
			entries := `{"id":"s1","title":"Old","artist":"A"}`
			if w.filedIn {
				entries += `,{"id":"s9","title":"Tití Me Preguntó","artist":"Bad Bunny"}`
			}
			io.WriteString(rw, `{"subsonic-response":{"status":"ok","playlist":{"entry":[`+entries+`]}}}`)
		default:
			io.WriteString(rw, `{"subsonic-response":{"status":"ok"}}`)
		}
	}))
	t.Cleanup(nav.Close)
	sk := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		w.mu.Lock()
		defer w.mu.Unlock()
		if r.Header.Get("Authorization") != "Bearer tok" {
			rw.WriteHeader(http.StatusUnauthorized)
			io.WriteString(rw, `{"error":{"code":"unauthorized","message":"wrong or missing token"}}`)
			return
		}
		switch {
		case r.URL.Path == "/add":
			_ = r.ParseForm()
			if r.PostForm.Get("target") == "gym" && r.PostForm.Get("url") == "https://youtu.be/have" {
				rw.WriteHeader(http.StatusConflict)
				io.WriteString(rw, `{"result":"already_have","message":"ALREADY HAVE IT","target":{"id":"gym","name":"Gym","state":"added"}}`)
				return
			}
			switch r.PostForm.Get("url") {
			case "https://youtube.com/playlist?list=PL1":
				rw.WriteHeader(http.StatusAccepted)
				io.WriteString(rw, `{"result":"playlist_received","message":"PLAYLIST RECEIVED","playlist":{"id":"PL1","name":"Album"},"job":{"id":"p1","state":"received","title":"Album","playlist":"PL1","video_id":""}}`)
			case "https://youtu.be/have":
				rw.WriteHeader(http.StatusConflict)
				io.WriteString(rw, `{"result":"already_have","message":"ALREADY HAVE IT\nOld"}`)
			case "bad":
				rw.WriteHeader(http.StatusBadRequest)
				io.WriteString(rw, `{"error":{"code":"invalid_url","message":"could not read a YouTube video id from that link"}}`)
			default:
				rw.WriteHeader(http.StatusAccepted)
				io.WriteString(rw, `{"result":"queued","message":"QUEUED\nTití","job":{"id":"j1","state":"received","title":"Tití Me Preguntó","artist":"Bad Bunny"}}`)
			}
		case r.URL.Path == "/status" && r.URL.Query().Get("job") == "j1":
			reason := ""
			if w.state == "failed" {
				reason = `,"reason":"MeTube said no"`
			}
			io.WriteString(rw, `{"job":{"id":"j1","state":"`+w.state+`","title":"Tití Me Preguntó","artist":"Bad Bunny"`+reason+`}}`)
		case r.URL.Path == "/status" && w.jobs[r.URL.Query().Get("job")] != "":
			w.asked = append(w.asked, r.URL.Query().Get("job"))
			io.WriteString(rw, `{"job":`+w.jobs[r.URL.Query().Get("job")]+`}`)
		case r.URL.Path == "/status" && r.URL.Query().Get("job") != "":
			rw.WriteHeader(http.StatusNotFound)
			io.WriteString(rw, `{"error":{"code":"job_not_found","message":"no job with that id"}}`)
		case r.URL.Path == "/status":
			io.WriteString(rw, `{"playlist":{"id":"pl-all","name":"DETODO"},"indexed":1,"active":[{"id":"x1","state":"queued","title":"X"}],"recent":[{"id":"x2","state":"filed","title":"Y","updated":"`+time.Now().Format(time.RFC3339)+`"},{"id":"x3","state":"filed","title":"Z","updated":"2020-01-01T00:00:00Z"}]`)
			if w.targets {
				io.WriteString(rw, `,"features":["target","metube_clear"]`)
			}
			io.WriteString(rw, `}`)
		case r.URL.Path == "/metube/clear":
			_ = r.ParseForm()
			if r.PostForm.Get("what") == "all" {
				rw.WriteHeader(http.StatusBadGateway)
				io.WriteString(rw, `{"error":{"code":"metube_unreachable","message":"MeTube does not answer"}}`)
				return
			}
			io.WriteString(rw, `{"cleared":3,"kept":1}`)
		case r.URL.Path == "/playlists" && w.targets:
			io.WriteString(rw, `{"playlists":[{"id":"pl-all","name":"DETODO","song_count":1,"default":true},{"id":"gym","name":"Gym","song_count":0,"default":false}]}`)
		case r.URL.Path == "/playlists":
			http.NotFound(rw, r) // songkey before the target parameter
		case r.URL.Path == "/failed":
			now := time.Now().Format(time.RFC3339)
			io.WriteString(rw, `{"failed":[{"id":"j1","state":"failed","title":"T","reason":"gone","updated":"`+now+`"},{"id":"f2","state":"failed","title":"U","updated":"`+now+`"},{"id":"f3","state":"failed","title":"V","updated":"2020-01-01T00:00:00Z"}]}`)
		case r.URL.Path == "/retry":
			_ = r.ParseForm()
			switch {
			case r.PostForm.Get("job") == "j1":
				rw.WriteHeader(http.StatusAccepted)
				io.WriteString(rw, `{"retrying":[{"id":"n1","state":"received","title":"T","batch":"p1"}]}`)
			case r.PostForm.Get("job") == "f2":
				rw.WriteHeader(http.StatusAccepted)
				io.WriteString(rw, `{"retrying":[{"id":"n2","state":"received","title":"U"}]}`)
			default:
				rw.WriteHeader(http.StatusConflict)
				io.WriteString(rw, `{"error":{"code":"not_retryable","message":"only failed jobs can be retried"}}`)
			}
		}
	}))
	t.Cleanup(sk.Close)

	dir := t.TempDir()
	w.s = &service{path: filepath.Join(dir, "servers.json"), ipcPath: filepath.Join(dir, "ipc.json"), libDir: dir}
	if msg := w.s.SaveServer(serverInput{URL: nav.URL, User: "u", Password: "p"}); msg != "" {
		t.Fatal(msg)
	}
	if r := w.s.SaveSongkey(songkeyInput{URL: sk.URL + "/", Token: "tok"}); r.Error != "" {
		t.Fatal(r.Error)
	}
	return w
}

func (w *skWorld) set(state string, filed bool) {
	w.mu.Lock()
	w.state, w.filedIn = state, filed
	w.mu.Unlock()
}

func TestSongkeySettingsKeepTheTokenOutOfThePage(t *testing.T) {
	w := newSkWorld(t)
	v := w.s.GetSongkey()
	if !v.Configured || !v.HasToken || strings.HasSuffix(v.URL, "/") {
		t.Fatalf("got %+v", v)
	}
	// An empty token keeps the saved one; a wrong one is refused unless forced.
	if r := w.s.SaveSongkey(songkeyInput{URL: v.URL}); r.Error != "" || !r.HasToken {
		t.Fatalf("keep token: %+v", r)
	}
	if r := w.s.SaveSongkey(songkeyInput{URL: v.URL, Token: "wrong"}); !strings.Contains(r.Error, "wrong or missing token") {
		t.Fatalf("bad token must be reported: %+v", r)
	}
	if r := w.s.SaveSongkey(songkeyInput{URL: "ftp://x"}); r.Error == "" {
		t.Fatal("only http(s) URLs")
	}
	if r := w.s.SaveSongkey(songkeyInput{}); r.Error != "" || r.Configured {
		t.Fatalf("empty URL removes it: %+v", r)
	}
	if r := w.s.SongkeyAdd("https://youtu.be/x", ""); r.Error != "songkey is not set up" {
		t.Fatalf("got %+v", r)
	}
}

func TestSongkeyAlreadyHaveAndErrors(t *testing.T) {
	w := newSkWorld(t)
	if r := w.s.SongkeyAdd("https://youtu.be/have", ""); r.Error != "" || r.Result != "already_have" || r.Message == "" {
		t.Fatalf("already_have is a normal outcome: %+v", r)
	}
	if r := w.s.SongkeyAdd("bad", ""); r.Error != "could not read a YouTube video id from that link" {
		t.Fatalf("got %+v", r)
	}
	if r := w.s.SongkeyAdd("   ", ""); r.Error == "" {
		t.Fatal("an empty link must not reach the server")
	}
	if j := w.s.SongkeyJobs(); len(j.Jobs) != 0 {
		t.Fatalf("nothing to follow: %+v", j)
	}
}

func TestSongkeyJobIsFollowedUntilFiledThenThePlaylistIsRefreshed(t *testing.T) {
	w := newSkWorld(t)
	if info := w.s.SyncLibrary(); info.Error != "" {
		t.Fatal(info.Error)
	}
	r := w.s.SongkeyAdd("https://youtu.be/Cr8K88UcO5s", "")
	if r.Error != "" || r.Result != "queued" || r.Job == nil || r.Job.ID != "j1" {
		t.Fatalf("add: %+v", r)
	}
	w.set("downloaded", false)
	j := w.s.SongkeyJobs()
	if j.Error != "" || len(j.Jobs) != 1 || j.Jobs[0].State != "downloaded" || len(j.Filed) != 0 {
		t.Fatalf("in progress: %+v", j)
	}
	// The list survives the window closing (a new service = a new window).
	w.s = &service{path: w.s.path, ipcPath: w.s.ipcPath, libDir: w.s.libDir}
	w.set("filed", true)
	j = w.s.SongkeyJobs()
	if j.Error != "" || len(j.Jobs) != 0 || len(j.Filed) != 1 || j.Filed[0] != "Bad Bunny - Tití Me Preguntó" || !j.Refreshed {
		t.Fatalf("filed: %+v", j)
	}
	pl := w.s.PlaylistTracks("pl-all")
	if len(pl.Items) != 2 || pl.Items[1].Title != "Tití Me Preguntó" {
		t.Fatalf("DETODO must hold the new song: %+v", pl)
	}
	if s := w.s.Songs("titi", 0, 10); s.Total != 1 {
		t.Fatalf("the new song must be searchable: %+v", s)
	}
}

func TestSongkeyFailedJobStaysUntilDismissed(t *testing.T) {
	w := newSkWorld(t)
	w.s.SongkeyAdd("https://youtu.be/Cr8K88UcO5s", "")
	w.set("failed", false)
	j := w.s.SongkeyJobs()
	if len(j.Jobs) != 1 || j.Jobs[0].State != "failed" || j.Jobs[0].Reason != "MeTube said no" {
		t.Fatalf("failed: %+v", j)
	}
	if j = w.s.SongkeyJobs(); len(j.Jobs) != 1 {
		t.Fatal("a failed job stays visible")
	}
	if j = w.s.SongkeyDismiss("j1"); len(j.Jobs) != 0 {
		t.Fatalf("dismissed: %+v", j)
	}
	if _, err := os.Stat(filepath.Join(w.s.libDir, "songkey-jobs.json")); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

func TestSongkeyForgottenJobBecomesFailed(t *testing.T) {
	w := newSkWorld(t)
	w.s.SongkeyAdd("https://youtu.be/Cr8K88UcO5s", "")
	w.s.skJobsMu.Lock()
	jobs := w.s.loadSkJobs()
	jobs[0].ID = "gone"
	w.s.saveSkJobs(jobs)
	w.s.skJobsMu.Unlock()
	j := w.s.SongkeyJobs()
	if len(j.Jobs) != 1 || j.Jobs[0].State != "failed" || j.Jobs[0].Reason == "" {
		t.Fatalf("got %+v", j)
	}
}

func TestSongkeyTokenIsNotCarriedToAnotherHost(t *testing.T) {
	w := newSkWorld(t)
	old := w.s.GetSongkey().URL
	if r := w.s.SaveSongkey(songkeyInput{URL: old + "/sub", Force: true}); r.Error != "" || !r.HasToken {
		t.Fatalf("same host keeps the token: %+v", r)
	}
	r := w.s.SaveSongkey(songkeyInput{URL: "https://elsewhere.example", Force: true})
	if r.Error != "" || r.HasToken {
		t.Fatalf("a new host must not get the old token: %+v", r)
	}
}

// setJobs replaces the extra jobs and forgets what was asked so far.
func (w *skWorld) setJobs(jobs map[string]string) {
	w.mu.Lock()
	w.jobs, w.asked = jobs, nil
	w.mu.Unlock()
}

func states(r skJobsResult) string {
	var out []string
	for _, j := range r.Jobs {
		out = append(out, j.ID+"="+j.State)
	}
	return strings.Join(out, " ")
}

const skList = "https://youtube.com/playlist?list=PL1"

func TestSongkeyPlaylistIsReplacedByItsSongsUntilTheyAreFiled(t *testing.T) {
	w := newSkWorld(t)
	if info := w.s.SyncLibrary(); info.Error != "" {
		t.Fatal(info.Error)
	}
	if r := w.s.SongkeyAdd(skList, ""); r.Error != "" || r.Job == nil || r.Job.ID != "p1" {
		t.Fatalf("add: %+v", r)
	}
	// "have" was skipped by songkey: it is in the library, so it gets no row.
	w.setJobs(map[string]string{"p1": `{"id":"p1","state":"expanded","title":"Album","songs":[
		{"id":"a","state":"queued","title":"A","batch":"p1"},
		{"id":"b","state":"received","title":"B","batch":"p1"},
		{"id":"have","state":"duplicate","title":"H","batch":"p1"}]}`})
	if j := w.s.SongkeyJobs(); j.Error != "" || states(j) != "a=queued b=received" || len(j.Filed) != 0 {
		t.Fatalf("expanded: %+v", j)
	}
	// One request follows every song of the playlist.
	w.setJobs(map[string]string{"p1": `{"id":"p1","state":"expanded","title":"Album","songs":[
		{"id":"a","state":"filed","title":"A","artist":"X","batch":"p1"},
		{"id":"b","state":"failed","title":"B","reason":"gone","batch":"p1"}]}`})
	w.set("received", true)
	j := w.s.SongkeyJobs()
	if j.Error != "" || states(j) != "b=failed" || j.Jobs[0].Reason != "gone" || len(j.Filed) != 1 || j.Filed[0] != "X - A" || !j.Refreshed {
		t.Fatalf("filed: %+v", j)
	}
	if len(w.asked) != 1 {
		t.Fatalf("the playlist must be asked once, got %v", w.asked)
	}
}

func TestSongkeyPlaylistWithNothingNewSaysSoAndCanBeDismissed(t *testing.T) {
	w := newSkWorld(t)
	w.s.SongkeyAdd(skList, "")
	w.setJobs(map[string]string{"p1": `{"id":"p1","state":"expanded","title":"Album","reason":"1 songs found downloading: 0 already had: 1",
		"songs":[{"id":"have","state":"duplicate","title":"H","batch":"p1"}]}`})
	if j := w.s.SongkeyJobs(); states(j) != "p1=expanded" || j.Jobs[0].Reason == "" {
		t.Fatalf("got %+v", j)
	}
	if w.s.SongkeyJobs(); len(w.asked) != 1 {
		t.Fatalf("expanded is final, it must not be asked again: %v", w.asked)
	}
	if j := w.s.SongkeyDismiss("p1"); len(j.Jobs) != 0 {
		t.Fatalf("dismissed: %+v", j)
	}
}

func TestSongkeyRetryingIsStillFollowedAndSaysWhen(t *testing.T) {
	w := newSkWorld(t)
	w.s.SongkeyAdd(skList, "")
	// The songs of a playlist come with a zero next_try; the job itself has it.
	const at = "2999-01-01T10:00:00Z"
	w.setJobs(map[string]string{
		"p1": `{"id":"p1","state":"expanded","songs":[{"id":"a","state":"retrying","title":"A","reason":"boom","next_try":"0001-01-01T00:00:00Z"}]}`,
		"a":  `{"id":"a","state":"retrying","title":"A","reason":"boom","next_try":"` + at + `"}`,
	})
	for i := 0; i < 2; i++ {
		if j := w.s.SongkeyJobs(); states(j) != "a=retrying" || j.Jobs[0].NextTry != at || j.Jobs[0].Reason != "boom" {
			t.Fatalf("pass %d: %+v", i, j)
		}
	}
	if got := strings.Join(w.asked, " "); got != "p1 a p1" {
		t.Fatalf("a known time must not be asked again: %s", got)
	}
}

func TestSongkeySavedURLDropsTheEndpoint(t *testing.T) {
	w := newSkWorld(t)
	base := w.s.GetSongkey().URL
	if r := w.s.SaveSongkey(songkeyInput{URL: base + "/add"}); r.Error != "" || r.URL != base {
		t.Fatalf("got %+v, want %s", r, base)
	}
}

func TestSongkeyDownloadsShowsEverythingSongkeyIsDoing(t *testing.T) {
	w := newSkWorld(t)
	d := w.s.SongkeyDownloads()
	if d.Error != "" || len(d.Active) != 1 || d.Active[0].ID != "x1" || len(d.Recent) != 1 || len(d.Failed) != 2 || d.Failed[0].Reason != "gone" {
		t.Fatalf("got %+v", d)
	}
}

func TestSongkeyRetryFollowsTheNewJobInsteadOfTheOldOne(t *testing.T) {
	w := newSkWorld(t)
	w.s.SongkeyAdd("https://youtu.be/Cr8K88UcO5s", "") // j1
	w.set("failed", false)
	w.s.SongkeyJobs()
	if r := w.s.SongkeyRetry([]string{"nope"}); r.Error != "only failed jobs can be retried" || states(r) != "j1=failed" {
		t.Fatalf("refused: %+v", r)
	}
	if r := w.s.SongkeyRetry([]string{"j1"}); r.Error != "" || states(r) != "n1=received" || r.Jobs[0].Batch != "p1" {
		t.Fatalf("retry: %+v", r)
	}
}

// "Retry all" sends the songs on screen, never all=1: songkey would also
// download again the ones that are in the library.
func TestSongkeyRetrySeveralOneByOne(t *testing.T) {
	w := newSkWorld(t)
	w.s.SongkeyAdd("https://youtu.be/Cr8K88UcO5s", "")
	w.set("failed", false)
	w.s.SongkeyJobs()
	r := w.s.SongkeyRetry([]string{"j1", "nope", "f2"})
	if states(r) != "n1=received n2=received" || r.Error != "1 of 3 could not be retried: only failed jobs can be retried" {
		t.Fatalf("got %+v", r)
	}
	if got := w.s.loadSkJobs(); len(got) != 2 {
		t.Fatalf("what did start must be followed: %+v", got)
	}
	if r := w.s.SongkeyRetry(nil); r.Error != "" || len(r.Jobs) != 2 {
		t.Fatalf("nothing to retry: %+v", r)
	}
}

func TestSongkeyPlaylistsAreOfferedOnlyWhenSongkeyKnowsThem(t *testing.T) {
	w := newSkWorld(t)
	if r := w.s.SongkeyPlaylists(); r.Error != "" || len(r.Items) != 0 {
		t.Fatalf("an older songkey offers nothing and is not an error: %+v", r)
	}
	w.targets = true
	r := w.s.SongkeyPlaylists()
	if r.Error != "" || len(r.Items) != 2 || !r.Items[0].Default || r.Items[1].ID != "gym" || r.Items[1].Name != "Gym" {
		t.Fatalf("got %+v", r)
	}
}

func TestSongkeyTargetOfAnOwnedSongIsRefreshed(t *testing.T) {
	w := newSkWorld(t)
	if info := w.s.SyncLibrary(); info.Error != "" {
		t.Fatal(info.Error)
	}
	w.gymAsked = 0
	r := w.s.SongkeyAdd("https://youtu.be/have", "gym")
	if r.Error != "" || r.Message != "ALREADY HAVE IT\nAdded to Gym" || !r.Refreshed || w.gymAsked != 1 {
		t.Fatalf("got %+v, gym read %d times", r, w.gymAsked)
	}
}

func TestSongkeyFiledSongReportsItsTargets(t *testing.T) {
	w := newSkWorld(t)
	if info := w.s.SyncLibrary(); info.Error != "" {
		t.Fatal(info.Error)
	}
	w.s.SongkeyAdd(skList, "gym")
	w.setJobs(map[string]string{"p1": `{"id":"p1","state":"expanded","songs":[
		{"id":"a","state":"queued","title":"A","targets":[{"id":"gym","name":"Gym","state":"pending"}]},
		{"id":"b","state":"queued","title":"B","targets":[{"id":"gym","name":"Gym","state":"pending"}]}]}`})
	if j := w.s.SongkeyJobs(); states(j) != "a=queued b=queued" || j.Jobs[0].Target != "Gym" {
		t.Fatalf("pending: %+v", j)
	}
	w.gymAsked = 0
	w.setJobs(map[string]string{"p1": `{"id":"p1","state":"expanded","songs":[
		{"id":"a","state":"filed","title":"A","targets":[{"id":"gym","name":"Gym","state":"added"}]},
		{"id":"b","state":"filed","title":"B","targets":[{"id":"gym","name":"Gym","state":"failed","reason":"no such playlist"}]}]}`})
	j := w.s.SongkeyJobs()
	// Both songs are in the library; the one that missed its target says so.
	if len(j.Filed) != 2 || !j.Refreshed || w.gymAsked != 1 || states(j) != "b=filed" || j.Jobs[0].Reason != "not added to Gym: no such playlist" {
		t.Fatalf("filed: %+v, gym read %d times", j, w.gymAsked)
	}
}

func TestSongkeyClearMeTube(t *testing.T) {
	w := newSkWorld(t)
	if w.s.SongkeyDownloads().CanClear {
		t.Fatal("an older songkey cannot clear MeTube")
	}
	w.targets = true
	if d := w.s.SongkeyDownloads(); d.Error != "" || !d.CanClear {
		t.Fatalf("got %+v", d)
	}
	if r := w.s.SongkeyClear("finished", nil); r.Error != "" || r.Cleared != 3 || r.Kept != 1 {
		t.Fatalf("got %+v", r)
	}
	if r := w.s.SongkeyClear("all", nil); r.Error != "MeTube does not answer" {
		t.Fatalf("got %+v", r)
	}
}

func TestRecentJobsLeavesOldOnesOut(t *testing.T) {
	now := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	got := recentJobs([]songkey.Job{
		{ID: "today", Updated: "2026-12-17T09:00:00Z"},
		{ID: "yesterday", Updated: "2026-12-16T05:30:00-05:00"}, // 23.5 h ago
		{ID: "old", Updated: "2026-12-16T09:59:00Z"},
		{ID: "undated"},
	}, now)
	if len(got) != 2 || got[0].ID != "today" || got[1].ID != "yesterday" {
		t.Fatalf("got %+v", got)
	}
}

func TestSongkeyFailedLeavesOutWhatTheLibraryHas(t *testing.T) {
	w := newSkWorld(t)
	if info := w.s.SyncLibrary(); info.Error != "" { // it has "Old" by A
		t.Fatal(info.Error)
	}
	got, err := w.s.missing([]songkey.Job{
		{ID: "have", Title: "OLD ", Artist: "a"},
		{ID: "other", Title: "Old", Artist: "B"},
		{ID: "gone", Title: "New", Artist: "A"},
		{ID: "untitled"},
	})
	if err != nil || len(got) != 3 || got[0].ID != "other" || got[1].ID != "gone" || got[2].ID != "untitled" {
		t.Fatalf("got %+v %v", got, err)
	}
}

// Songs of a playlist that were already owned are followed only until they
// reach the chosen playlist.
func TestSongkeyOwnedSongsLeaveOnceInTheirTarget(t *testing.T) {
	w := newSkWorld(t)
	if info := w.s.SyncLibrary(); info.Error != "" {
		t.Fatal(info.Error)
	}
	w.s.SongkeyAdd(skList, "gym")
	w.setJobs(map[string]string{"p1": `{"id":"p1","state":"expanded","songs":[
		{"id":"a","state":"downloaded","title":"A","targets":[{"id":"gym","name":"Gym","state":"pending"}]},
		{"id":"b","state":"downloaded","title":"B","targets":[{"id":"gym","name":"Gym","state":"pending"}]},
		{"id":"c","state":"queued","title":"C"},
		{"id":"d","state":"duplicate","title":"D","targets":[{"id":"gym","name":"Gym","state":"failed","reason":"gone"}]}]}`})
	if j := w.s.SongkeyJobs(); states(j) != "a=downloaded b=downloaded c=queued d=duplicate" || j.Jobs[3].Reason != "not added to Gym: gone" {
		t.Fatalf("expanded: %+v", j)
	}
	w.gymAsked = 0
	w.setJobs(map[string]string{"p1": `{"id":"p1","state":"expanded","songs":[
		{"id":"a","state":"duplicate","title":"A","reason":"owned","targets":[{"id":"gym","name":"Gym","state":"added"}]},
		{"id":"b","state":"duplicate","title":"B","reason":"owned","targets":[{"id":"gym","name":"Gym","state":"failed","reason":"gone"}]},
		{"id":"c","state":"duplicate","title":"C","reason":"owned"}]}`})
	j := w.s.SongkeyJobs()
	if states(j) != "b=duplicate c=duplicate d=duplicate" || j.Jobs[0].Reason != "not added to Gym: gone" || j.Jobs[1].Reason != "owned" {
		t.Fatalf("done: %+v", j)
	}
	if len(j.Filed) != 0 || !j.Refreshed || w.gymAsked != 1 {
		t.Fatalf("Gym must be re-read: %+v, read %d times", j, w.gymAsked)
	}
}

func TestSongkeyClearHidesTheSongsForGood(t *testing.T) {
	w := newSkWorld(t) // an older songkey, which cannot clear MeTube
	w.s.SongkeyAdd("https://youtu.be/Cr8K88UcO5s", "")
	w.set("failed", false)
	w.s.SongkeyJobs() // j1 is followed too
	if r := w.s.SongkeyClear("failed", []string{"j1"}); r.Error != "" {
		t.Fatalf("got %+v", r)
	}
	// A new service is a new window.
	w.s = &service{path: w.s.path, ipcPath: w.s.ipcPath, libDir: w.s.libDir}
	d := w.s.SongkeyDownloads()
	if len(d.Failed) != 1 || d.Failed[0].ID != "f2" || len(d.Recent) != 1 {
		t.Fatalf("got %+v", d)
	}
	if j := w.s.SongkeyJobs(); len(j.Jobs) != 0 {
		t.Fatalf("its followed row goes too: %+v", j)
	}
	w.targets = true
	if r := w.s.SongkeyClear("finished", []string{"x2"}); r.Error != "" || r.Cleared != 3 {
		t.Fatalf("MeTube is cleared as well: %+v", r)
	}
	if d := w.s.SongkeyDownloads(); len(d.Recent) != 0 || len(d.Failed) != 1 {
		t.Fatalf("got %+v", d)
	}
}
