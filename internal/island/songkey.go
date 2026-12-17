package island

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"jbnplayer/internal/songkey"
	"jbnplayer/internal/store"
	"jbnplayer/internal/subsonic"
)

// songkey: paste a YouTube link, songkey downloads it into the library. All
// HTTP calls happen here in Go; the token never reaches the page.

type songkeyView struct {
	URL        string `json:"url"`
	HasToken   bool   `json:"hasToken"`
	Configured bool   `json:"configured"`
	Error      string `json:"error"`
}

type songkeyInput struct {
	URL   string `json:"url"`
	Token string `json:"token"` // empty keeps the saved one
	Force bool   `json:"force"` // save even if the test call fails
}

type skJobView struct {
	ID     string `json:"id"`
	State  string `json:"state"`
	Title  string `json:"title"`
	Artist string `json:"artist"`
	Reason string `json:"reason"`
	// NextTry says when a retrying job is tried again (RFC 3339).
	NextTry string `json:"nextTry,omitempty"`
	// Target names the playlists it also goes to.
	Target string `json:"target,omitempty"`
	// Batch is the playlist job this song came with: asking about it once
	// answers for all its songs.
	Batch string `json:"batch,omitempty"`
}

type skAddResult struct {
	Result  string     `json:"result"`
	Message string     `json:"message"`
	Job     *skJobView `json:"job,omitempty"`
	// Refreshed: the chosen playlist took a song right away and was re-read.
	Refreshed bool   `json:"refreshed"`
	Error     string `json:"error"`
}

type skPlaylists struct {
	Items []songkey.TargetPlaylist `json:"items"` // empty: songkey cannot choose one
	Error string                   `json:"error"`
}

type skJobsResult struct {
	Jobs      []skJobView `json:"jobs"`      // followed jobs: in progress, or finished but not dismissed
	Filed     []string    `json:"filed"`     // songs that reached the playlist in this call
	Refreshed bool        `json:"refreshed"` // the library playlist was re-read
	Error     string      `json:"error"`
}

func skView(d store.Data) songkeyView {
	return songkeyView{URL: songkey.BaseURL(d.Songkey.URL), HasToken: d.Songkey.Token != "", Configured: d.Songkey.Configured()}
}

// GetSongkey returns the songkey settings (never the token itself).
func (s *service) GetSongkey() songkeyView {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, err := store.Load(s.path)
	if err != nil {
		return songkeyView{Error: err.Error()}
	}
	return skView(d)
}

// SaveSongkey stores the songkey URL and token. An empty URL removes songkey.
// Unless forced, the settings are tried first, so a typo shows up right away.
func (s *service) SaveSongkey(in songkeyInput) songkeyView {
	in.URL = songkey.BaseURL(in.URL)
	in.Token = strings.TrimSpace(in.Token)
	if in.URL != "" {
		u, err := url.Parse(in.URL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return songkeyView{Error: "URL must start with http:// or https://"}
		}
	}
	s.mu.Lock()
	d, err := store.Load(s.path)
	s.mu.Unlock()
	if err != nil {
		return songkeyView{Error: err.Error()}
	}
	cfg := store.Songkey{URL: in.URL, Token: in.Token}
	// An empty token field keeps the saved token, but only for the same
	// server: a new host must be given its token explicitly.
	if cfg.Token == "" && in.URL != "" && sameOrigin(in.URL, d.Songkey.URL) {
		cfg.Token = d.Songkey.Token
	}
	if in.URL != "" && !in.Force {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := songkey.New(cfg.URL, cfg.Token).Status(ctx); err != nil {
			v := skView(d)
			v.Error = err.Error()
			return v
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if d, err = store.Load(s.path); err != nil { // re-read: servers may have changed meanwhile
		return songkeyView{Error: err.Error()}
	}
	d.Songkey = cfg
	if err := store.Save(s.path, d); err != nil {
		return songkeyView{Error: err.Error()}
	}
	return skView(d)
}

// sameOrigin reports whether two URLs share scheme and host.
func sameOrigin(a, b string) bool {
	ua, errA := url.Parse(a)
	ub, errB := url.Parse(b)
	return errA == nil && errB == nil && ua.Scheme == ub.Scheme && strings.EqualFold(ua.Host, ub.Host)
}

func (s *service) songkeyClient() (*songkey.Client, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, err := store.Load(s.path)
	if err != nil {
		return nil, err
	}
	if !d.Songkey.Configured() {
		return nil, errors.New("songkey is not set up")
	}
	return songkey.New(d.Songkey.URL, d.Songkey.Token), nil
}

func jobView(j songkey.Job) skJobView {
	var targets []string
	for _, t := range j.Targets {
		targets = append(targets, t.Name)
	}
	return skJobView{ID: j.ID, State: j.State, Title: j.Title, Artist: j.Artist, Reason: j.Reason, NextTry: j.NextTry, Target: strings.Join(targets, ", ")}
}

// missed says which targets of a filed song could not take it, or "".
func missed(j songkey.Job) string {
	var out []string
	for _, t := range j.Targets {
		if t.State == songkey.TargetFailed {
			out = append(out, strings.TrimSuffix("not added to "+t.Name+": "+t.Reason, ": "))
		}
	}
	return strings.Join(out, "; ")
}

// SongkeyPlaylists lists the playlists a link can also be filed into. The list
// comes from songkey, not Navidrome: only it knows which ones it can edit.
func (s *service) SongkeyPlaylists() skPlaylists {
	out := skPlaylists{Items: []songkey.TargetPlaylist{}}
	c, err := s.songkeyClient()
	if err != nil {
		out.Error = err.Error()
		return out
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	items, err := c.Playlists(ctx)
	var e *songkey.Error
	switch {
	case errors.As(err, &e) && e.Status == http.StatusNotFound:
		// a songkey that does not have this yet
	case err != nil:
		out.Error = err.Error()
	default:
		out.Items = append(out.Items, items...)
	}
	return out
}

// SongkeyAdd sends a link to songkey. A song it starts working on is followed
// (see SongkeyJobs). "already have it" is an answer, not an error. target is a
// playlist from SongkeyPlaylists the songs go to as well, or empty.
func (s *service) SongkeyAdd(link, target string) skAddResult {
	link = strings.TrimSpace(link)
	if link == "" {
		return skAddResult{Error: "paste a YouTube link first"}
	}
	c, err := s.songkeyClient()
	if err != nil {
		return skAddResult{Error: err.Error()}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	r, err := c.Add(ctx, link, target)
	if err != nil {
		return skAddResult{Error: err.Error()}
	}
	out := skAddResult{Result: r.Result, Message: r.Message}
	if t := r.Target; t != nil {
		switch t.State {
		case songkey.TargetAdded:
			out.Message += "\nAdded to " + t.Name
			if err := s.refreshSongkeyPlaylists(ctx, c, *t); err == nil {
				out.Refreshed = true
			}
		case songkey.TargetThere:
			out.Message += "\nAlready in " + t.Name
		case songkey.TargetFailed:
			out.Message += "\n" + missed(songkey.Job{Targets: []songkey.Target{*t}})
		}
	}
	if r.Job != nil {
		v := jobView(*r.Job)
		out.Job = &v
		s.skJobsMu.Lock()
		jobs := s.loadSkJobs()
		known := false
		for i := range jobs {
			if jobs[i].ID == v.ID {
				jobs[i], known = v, true
			}
		}
		if !known {
			jobs = append(jobs, v)
		}
		s.saveSkJobs(jobs)
		s.skJobsMu.Unlock()
	}
	return out
}

// SongkeyJobs asks songkey about every followed job still in progress. A job
// that reached the playlist leaves the list (it is reported once in Filed) and
// the library playlist is re-read so the song shows up at once. Failed and
// duplicate jobs stay, with their reason, until dismissed. A playlist is
// replaced by its songs as soon as songkey has read it.
func (s *service) SongkeyJobs() skJobsResult {
	s.skJobsMu.Lock()
	defer s.skJobsMu.Unlock()
	jobs := s.loadSkJobs()
	out := skJobsResult{Jobs: []skJobView{}, Filed: []string{}}
	pending := false
	for _, j := range jobs {
		pending = pending || !(songkey.Job{State: j.State}).Terminal()
	}
	if !pending {
		out.Jobs = append(out.Jobs, jobs...)
		return out
	}
	c, err := s.songkeyClient()
	if err != nil {
		out.Jobs, out.Error = append(out.Jobs, jobs...), err.Error()
		return out
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var changed []songkey.Target // playlists that took a song
	// filed reports a song that reached the library. It leaves the list,
	// unless a playlist it was also meant for did not take it.
	filed := func(song songkey.Job) {
		out.Filed = append(out.Filed, displayName(song))
		changed = append(changed, song.Targets...)
		if why := missed(song); why != "" {
			v := jobView(song)
			v.Reason = why
			out.Jobs = append(out.Jobs, v)
		}
	}
	// owned handles a song that was in the library all along. Only its targets
	// matter: once they have it there is nothing left to tell.
	owned := func(song songkey.Job) {
		changed = append(changed, song.Targets...)
		if why := missed(song); why != "" {
			v := jobView(song)
			v.Reason = why
			out.Jobs = append(out.Jobs, v)
		}
	}
	followed := map[string]bool{}
	for _, j := range jobs {
		followed[j.ID] = true
	}
	ask := skAsker(ctx, c)
	for _, j := range jobs {
		if (songkey.Job{State: j.State}).Terminal() {
			out.Jobs = append(out.Jobs, j)
			continue
		}
		fresh, err := ask(j)
		switch {
		case songkey.IsCode(err, "job_not_found"):
			j.State, j.Reason = songkey.StateFailed, "songkey no longer knows this job"
		case err != nil:
			out.Error = err.Error() // keep it as it was, try again on the next call
		case fresh.State == songkey.StateFiled:
			filed(fresh)
			continue
		case fresh.State == songkey.StateDuplicate && len(fresh.Targets) > 0:
			owned(fresh)
			continue
		case fresh.State == songkey.StateExpanded:
			anyNew := false
			for _, song := range fresh.Songs {
				if song.State == songkey.StateDuplicate { // skipped: already in the library
					if !followed[song.ID] {
						followed[song.ID] = true
						owned(song)
					}
					continue
				}
				anyNew = true
				if followed[song.ID] {
					continue
				}
				followed[song.ID] = true
				if song.State == songkey.StateFiled {
					filed(song)
					continue
				}
				v := jobView(song)
				if v.State == songkey.StateRetrying {
					v.NextTry = "" // the list does not carry the real time, see skAsker
					if s, err := c.Job(ctx, v.ID); err == nil {
						v.NextTry = s.NextTry
					}
				}
				v.Batch = j.ID
				out.Jobs = append(out.Jobs, v)
			}
			if anyNew {
				continue
			}
			j = jobView(fresh) // nothing to follow: its reason says why
		default:
			batch := j.Batch
			j = jobView(fresh)
			j.Batch = batch
		}
		out.Jobs = append(out.Jobs, j)
	}
	s.saveSkJobs(out.Jobs)
	if len(out.Filed) > 0 || anyAdded(changed) {
		if err := s.refreshSongkeyPlaylists(ctx, c, changed...); err != nil && out.Error == "" {
			out.Error = "added, but the playlist could not be refreshed: " + err.Error()
		} else if err == nil {
			out.Refreshed = true
		}
	}
	return out
}

type skDownloads struct {
	Active []skJobView `json:"active"` // everything in progress, whoever asked for it
	Failed []skJobView `json:"failed"` // failed in the last day and not in the library
	Recent []skJobView `json:"recent"` // finished in the last day
	// CanClear: this songkey can empty MeTube's list.
	CanClear bool   `json:"canClear"`
	Error    string `json:"error"`
}

func jobViews(jobs []songkey.Job) []skJobView {
	out := make([]skJobView, len(jobs))
	for i, j := range jobs {
		out[i] = jobView(j)
	}
	return out
}

const recentFor = 24 * time.Hour

// recentJobs keeps what ended in the last day: songkey remembers its failures
// forever and its 20 latest finished ones, which can go back weeks.
func recentJobs(jobs []songkey.Job, now time.Time) []songkey.Job {
	var out []songkey.Job
	for _, j := range jobs {
		if at, err := time.Parse(time.RFC3339, j.Updated); err == nil && now.Sub(at) <= recentFor {
			out = append(out, j)
		}
	}
	return out
}

// missing drops the failed jobs whose song is in the library: songkey keeps
// listing a song that arrived by another link, as it only compares video ids.
func (s *service) missing(failed []songkey.Job) ([]songkey.Job, error) {
	lib, err := s.loadLib()
	if err != nil || lib == nil {
		return failed, err
	}
	lacks := lib.Lacks()
	var out []songkey.Job
	for _, j := range failed {
		if lacks(j.Title, j.Artist) {
			out = append(out, j)
		}
	}
	return out, nil
}

// SongkeyDownloads tells what songkey is doing, including what was sent from
// the phone or started in MeTube.
func (s *service) SongkeyDownloads() skDownloads {
	c, err := s.songkeyClient()
	if err != nil {
		return skDownloads{Error: err.Error()}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	st, err := c.Status(ctx)
	if err != nil {
		return skDownloads{Error: err.Error()}
	}
	shown := func(jobs []songkey.Job) []songkey.Job { return s.notCleared(recentJobs(jobs, time.Now())) }
	out := skDownloads{Active: jobViews(st.Active), Recent: jobViews(shown(st.Recent)), CanClear: st.Has(songkey.FeatureMeTubeClear)}
	failed, err := c.Failed(ctx)
	if err != nil {
		out.Error = err.Error()
	}
	failed = shown(failed)
	if rest, err := s.missing(failed); err == nil { // without a library copy, show them all
		failed = rest
	}
	out.Failed = jobViews(failed)
	return out
}

type skClearResult struct {
	Cleared int    `json:"cleared"`
	Kept    int    `json:"kept"` // still needed by a song on its way
	Error   string `json:"error"`
}

// SongkeyClear hides these songs from the downloads for good and empties the
// same part of MeTube's list: what is finished, failed or all. songkey does the
// latter, as it knows the entries it still needs.
func (s *service) SongkeyClear(what string, ids []string) skClearResult {
	s.hideJobs(ids)
	c, err := s.songkeyClient()
	if err != nil {
		return skClearResult{Error: err.Error()}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	r, err := c.ClearMeTube(ctx, what)
	var e *songkey.Error
	if len(ids) > 0 && errors.As(err, &e) && e.Status == http.StatusNotFound {
		return skClearResult{} // a songkey that cannot: hiding them was all there was to do
	}
	if err != nil {
		return skClearResult{Error: err.Error()}
	}
	return skClearResult{Cleared: r.Cleared, Kept: r.Kept}
}

// The cleared jobs live in a small file, id -> when. They are forgotten once
// recentJobs leaves them out by itself.
func (s *service) clearedPath() string { return filepath.Join(s.libDir, "songkey-cleared.json") }

// Caller holds skJobsMu.
func (s *service) loadCleared() map[string]time.Time {
	m := map[string]time.Time{}
	if raw, err := os.ReadFile(s.clearedPath()); err == nil {
		_ = json.Unmarshal(raw, &m) // a corrupt file just means nothing was cleared
	}
	if m == nil {
		m = map[string]time.Time{}
	}
	return m
}

func (s *service) notCleared(jobs []songkey.Job) []songkey.Job {
	s.skJobsMu.Lock()
	cleared := s.loadCleared()
	s.skJobsMu.Unlock()
	var out []songkey.Job
	for _, j := range jobs {
		if _, hidden := cleared[j.ID]; !hidden {
			out = append(out, j)
		}
	}
	return out
}

func (s *service) hideJobs(ids []string) {
	if len(ids) == 0 {
		return
	}
	s.skJobsMu.Lock()
	defer s.skJobsMu.Unlock()
	cleared, now := s.loadCleared(), time.Now()
	for id, at := range cleared {
		if now.Sub(at) > 2*recentFor {
			delete(cleared, id)
		}
	}
	for _, id := range ids {
		cleared[id] = now
	}
	raw, _ := json.Marshal(cleared)
	_ = os.MkdirAll(s.libDir, 0o700)
	tmp := s.clearedPath() + ".tmp"
	if os.WriteFile(tmp, raw, 0o600) == nil {
		_ = os.Rename(tmp, s.clearedPath())
	}
	var rest []skJobView
	for _, j := range s.loadSkJobs() {
		if _, hidden := cleared[j.ID]; !hidden {
			rest = append(rest, j)
		}
	}
	s.saveSkJobs(rest)
}

// SongkeyRetry asks songkey to try these jobs again and follows the new ones in
// place of the old. They go one by one: songkey's "retry everything" includes
// failed songs that reached the library some other way (see missing), and
// downloads most of them again without checking.
func (s *service) SongkeyRetry(ids []string) skJobsResult {
	s.skJobsMu.Lock()
	defer s.skJobsMu.Unlock()
	jobs := s.loadSkJobs()
	out := skJobsResult{Jobs: append([]skJobView{}, jobs...), Filed: []string{}}
	c, err := s.songkeyClient()
	if err != nil {
		out.Error = err.Error()
		return out
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	var started []songkey.Job
	gone := map[string]bool{} // rows the new jobs replace
	failed := 0
	for _, id := range ids {
		if id == "" { // would mean everything
			continue
		}
		js, err := c.Retry(ctx, id)
		if err != nil {
			failed++
			out.Error = err.Error()
			continue
		}
		gone[id] = true
		for _, j := range js {
			gone[j.ID] = true
			started = append(started, j)
		}
	}
	if failed > 0 && len(ids) > 1 {
		out.Error = fmt.Sprintf("%d of %d could not be retried: %s", failed, len(ids), out.Error)
	}
	out.Jobs = out.Jobs[:0]
	for _, j := range jobs {
		if !gone[j.ID] {
			out.Jobs = append(out.Jobs, j)
		}
	}
	for _, j := range started {
		v := jobView(j)
		v.Batch = j.Batch
		out.Jobs = append(out.Jobs, v)
	}
	s.saveSkJobs(out.Jobs)
	return out
}

// skAsker returns a function that gets the current state of a followed job.
// The songs of one playlist are answered by a single request: songkey runs on
// weak hardware and a playlist can hold hundreds of songs.
func skAsker(ctx context.Context, c *songkey.Client) func(skJobView) (songkey.Job, error) {
	type reply struct {
		songs map[string]songkey.Job
		err   error
	}
	batches := map[string]reply{}
	return func(j skJobView) (songkey.Job, error) {
		if j.Batch == "" {
			return c.Job(ctx, j.ID)
		}
		b, asked := batches[j.Batch]
		if !asked {
			p, err := c.Job(ctx, j.Batch)
			b = reply{songs: map[string]songkey.Job{}, err: err}
			for _, song := range p.Songs {
				b.songs[song.ID] = song
			}
			batches[j.Batch] = b
		}
		if b.err != nil && !songkey.IsCode(b.err, "job_not_found") {
			return songkey.Job{}, b.err
		}
		song, ok := b.songs[j.ID]
		if !ok {
			return c.Job(ctx, j.ID)
		}
		if song.State == songkey.StateRetrying {
			// The list does not carry the real time; only the song itself does.
			if at, err := time.Parse(time.RFC3339, j.NextTry); err != nil || !at.After(time.Now()) {
				return c.Job(ctx, j.ID)
			}
			song.NextTry = j.NextTry
		}
		return song, nil
	}
}

// SongkeyDismiss stops showing a job. One still in progress goes on in songkey.
func (s *service) SongkeyDismiss(id string) skJobsResult {
	s.skJobsMu.Lock()
	defer s.skJobsMu.Unlock()
	out := skJobsResult{Jobs: []skJobView{}, Filed: []string{}}
	for _, j := range s.loadSkJobs() {
		if j.ID != id {
			out.Jobs = append(out.Jobs, j)
		}
	}
	s.saveSkJobs(out.Jobs)
	return out
}

func displayName(j songkey.Job) string {
	if j.Artist == "" {
		return j.Title
	}
	return j.Artist + " - " + j.Title
}

func anyAdded(targets []songkey.Target) bool {
	for _, t := range targets {
		if t.State == songkey.TargetAdded {
			return true
		}
	}
	return false
}

// refreshSongkeyPlaylists re-reads songkey's library playlist, and the targets
// that took a song, into the local copy. Without a local copy there is nothing
// to refresh.
func (s *service) refreshSongkeyPlaylists(ctx context.Context, c *songkey.Client, targets ...songkey.Target) error {
	st, err := c.Status(ctx)
	if err != nil {
		return err
	}
	if st.Playlist.ID == "" {
		return errors.New("songkey did not name its playlist")
	}
	lib, err := s.loadLib()
	if err != nil || lib == nil {
		return err
	}
	s.mu.Lock()
	sv, err := s.activeServer()
	s.mu.Unlock()
	if err != nil {
		return err
	}
	// The server is asked without holding syncMu (lists and search keep
	// working); RefreshPlaylist never changes lib, it builds a new copy.
	nav := subsonic.New(sv.URL, sv.User, sv.Password)
	n, err := lib.RefreshPlaylist(ctx, nav, st.Playlist.ID, st.Playlist.Name)
	if err != nil {
		return err
	}
	done := map[string]bool{st.Playlist.ID: true}
	for _, t := range targets {
		if t.State != songkey.TargetAdded || done[t.ID] {
			continue
		}
		done[t.ID] = true
		// songkey may use another Navidrome user, whose playlists this one
		// cannot read: the library is up to date all the same.
		if more, err := n.RefreshPlaylist(ctx, nav, t.ID, t.Name); err == nil {
			n = more
		}
	}
	s.syncMu.Lock()
	defer s.syncMu.Unlock()
	if s.lib != lib || s.libServer != sv.ID { // a sync or a server switch happened meanwhile: theirs wins
		return nil
	}
	if err := n.Save(s.libPath(sv.ID)); err != nil {
		return err
	}
	s.lib = n
	return nil
}

// The followed jobs live in a small file, so they survive the window closing.
// Caller holds skJobsMu.
func (s *service) skJobsPath() string { return filepath.Join(s.libDir, "songkey-jobs.json") }

func (s *service) loadSkJobs() []skJobView {
	var jobs []skJobView
	if raw, err := os.ReadFile(s.skJobsPath()); err == nil {
		_ = json.Unmarshal(raw, &jobs) // a corrupt file just means nothing is followed
	}
	return jobs
}

func (s *service) saveSkJobs(jobs []skJobView) {
	if len(jobs) == 0 {
		_ = os.Remove(s.skJobsPath())
		return
	}
	raw, _ := json.Marshal(jobs)
	_ = os.MkdirAll(s.libDir, 0o700)
	tmp := s.skJobsPath() + ".tmp"
	if os.WriteFile(tmp, raw, 0o600) == nil {
		_ = os.Rename(tmp, s.skJobsPath())
	}
}
