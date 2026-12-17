package songkey

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fake answers like songkey does, and records what it was sent.
func fake(t *testing.T, h func(w http.ResponseWriter, r *http.Request)) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			io.WriteString(w, `{"error":{"code":"unauthorized","message":"wrong or missing token"}}`)
			return
		}
		if r.URL.Query().Get("token") != "" {
			t.Error("the token must travel in the header, never in the URL")
		}
		h(w, r)
	}))
	t.Cleanup(srv.Close)
	return New(srv.URL+"/", "tok") // a trailing slash in the config must not matter
}

func TestAddQueuedSendsLinkAsJSONRequestAndReturnsTheJob(t *testing.T) {
	c := fake(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/add" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		_ = r.ParseForm()
		if r.PostForm.Get("url") != "https://youtu.be/Cr8K88UcO5s" || r.PostForm.Get("format") != "json" {
			t.Errorf("form = %v", r.PostForm)
		}
		w.WriteHeader(http.StatusAccepted)
		io.WriteString(w, `{"result":"queued","message":"QUEUED\nTití","job":{"id":"3fa91c","state":"received","title":"Tití Me Preguntó","artist":""},"notify":true}`)
	})
	r, err := c.Add(context.Background(), "https://youtu.be/Cr8K88UcO5s", "")
	if err != nil {
		t.Fatal(err)
	}
	if r.Result != ResultQueued || r.Job == nil || r.Job.ID != "3fa91c" || r.Job.State != StateReceived || r.Message != "QUEUED\nTití" {
		t.Fatalf("got %+v", r)
	}
}

func TestAddAlreadyHaveIsAnOutcomeNotAnError(t *testing.T) {
	c := fake(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		io.WriteString(w, `{"result":"already_have","message":"ALREADY HAVE IT","track":{"title":"Tití"}}`)
	})
	r, err := c.Add(context.Background(), "https://youtu.be/x", "")
	if err != nil || r.Result != ResultAlreadyHave || r.Message != "ALREADY HAVE IT" || r.Job != nil {
		t.Fatalf("got %+v %v", r, err)
	}
}

func TestAddPlaylistReceivedCarriesThePlaylist(t *testing.T) {
	c := fake(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		io.WriteString(w, `{"result":"playlist_received","message":"PLAYLIST RECEIVED","playlist":{"id":"PL1","name":"Un Verano"}}`)
	})
	r, err := c.Add(context.Background(), "https://youtube.com/playlist?list=PL1", "")
	if err != nil || r.Result != ResultPlaylistReceived || r.Playlist == nil || r.Playlist.Name != "Un Verano" {
		t.Fatalf("got %+v %v", r, err)
	}
}

func TestErrorsKeepTheirCodeAndMessage(t *testing.T) {
	c := fake(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, `{"error":{"code":"invalid_url","message":"could not read a YouTube video id from that link"}}`)
	})
	_, err := c.Add(context.Background(), "nope", "")
	var e *Error
	if !errors.As(err, &e) || e.Code != "invalid_url" || e.Status != 400 || err.Error() != "could not read a YouTube video id from that link" {
		t.Fatalf("got %#v", err)
	}
}

func TestWrongTokenIsUnauthorized(t *testing.T) {
	c := fake(t, nil)
	c.token = "bad"
	_, err := c.Add(context.Background(), "https://youtu.be/x", "")
	var e *Error
	if !errors.As(err, &e) || e.Code != "unauthorized" {
		t.Fatalf("got %v", err)
	}
}

func TestTooManyAttemptsReportsRetryAfter(t *testing.T) {
	c := fake(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "900")
		w.WriteHeader(http.StatusTooManyRequests)
		io.WriteString(w, `{"error":{"code":"too_many_attempts","message":"too many wrong tokens"}}`)
	})
	_, err := c.Job(context.Background(), "3fa91c")
	var e *Error
	if !errors.As(err, &e) || e.Code != "too_many_attempts" || e.RetryAfter != 900 || !strings.Contains(err.Error(), "15 min") {
		t.Fatalf("got %v", err)
	}
}

func TestNonJSONReplyIsAReadableError(t *testing.T) {
	c := fake(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		io.WriteString(w, "<html>Bad gateway</html>")
	})
	_, err := c.Add(context.Background(), "https://youtu.be/x", "")
	if err == nil || !strings.Contains(err.Error(), "502") {
		t.Fatalf("got %v", err)
	}
}

func TestJobAndStatus(t *testing.T) {
	c := fake(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/status" || r.URL.Query().Get("format") != "json" {
			t.Errorf("got %s", r.URL)
		}
		switch r.URL.Query().Get("job") {
		case "3fa91c":
			io.WriteString(w, `{"job":{"id":"3fa91c","state":"failed","title":"T","reason":"MeTube said no"}}`)
		case "":
			io.WriteString(w, `{"playlist":{"id":"pl-9","name":"DETODO"},"indexed":3,"active":[],"recent":[]}`)
		default:
			w.WriteHeader(http.StatusNotFound)
			io.WriteString(w, `{"error":{"code":"job_not_found","message":"no job with that id"}}`)
		}
	})
	j, err := c.Job(context.Background(), "3fa91c")
	if err != nil || j.State != StateFailed || j.Reason != "MeTube said no" || !j.Terminal() {
		t.Fatalf("job: %+v %v", j, err)
	}
	st, err := c.Status(context.Background())
	if err != nil || st.Playlist.ID != "pl-9" || st.Playlist.Name != "DETODO" {
		t.Fatalf("status: %+v %v", st, err)
	}
	_, err = c.Job(context.Background(), "zzz")
	if !IsCode(err, "job_not_found") {
		t.Fatalf("missing job: %v", err)
	}
}

func TestTerminalStates(t *testing.T) {
	for st, want := range map[string]bool{StateReceived: false, StateQueued: false, StateDownloaded: false, "retrying": false, StateFiled: true, StateFailed: true, StateDuplicate: true, "expanded": true} {
		if (Job{State: st}).Terminal() != want {
			t.Errorf("%s: want terminal=%v", st, want)
		}
	}
}

// People paste the address they use on the phone, which ends in /add.
func TestBaseURLDropsTheEndpoint(t *testing.T) {
	for in, want := range map[string]string{
		"http://sk.example":                        "http://sk.example",
		" https://sk.example/ ":                    "https://sk.example",
		"http://sk.example/add":                    "http://sk.example",
		"http://sk.example/add/":                   "http://sk.example",
		"http://sk.example:8090/add?url=x&token=y": "http://sk.example:8090",
		"http://sk.example/status":                 "http://sk.example",
		"http://sk.example/music/add":              "http://sk.example/music",
		"http://sk.example/madd":                   "http://sk.example/madd",
		"":                                         "",
	} {
		if got := BaseURL(in); got != want {
			t.Errorf("BaseURL(%q) = %q, want %q", in, got, want)
		}
	}
	// Settings saved before this rule existed must work too.
	if c := New("http://sk.example/add", "t"); c.base != "http://sk.example" {
		t.Errorf("New kept %q", c.base)
	}
}

func TestJobOfAPlaylistCarriesItsSongs(t *testing.T) {
	c := fake(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"job":{"id":"p1","state":"expanded","title":"Album","songs":[{"id":"a","state":"retrying","title":"A","next_try":"2026-12-16T22:40:15Z"}]}}`)
	})
	j, err := c.Job(context.Background(), "p1")
	if err != nil || len(j.Songs) != 1 || j.Songs[0].NextTry != "2026-12-16T22:40:15Z" {
		t.Fatalf("got %+v %v", j, err)
	}
}

func TestFailedAndRetry(t *testing.T) {
	var asked []string
	c := fake(t, func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		asked = append(asked, r.Method+" "+r.URL.Path+" job="+r.Form.Get("job")+" all="+r.Form.Get("all")+" "+r.Form.Get("format"))
		switch {
		case r.URL.Path == "/failed":
			io.WriteString(w, `{"failed":[{"id":"f1","state":"failed","title":"T","reason":"gone"}]}`)
		case r.Form.Get("job") == "busy":
			w.WriteHeader(http.StatusConflict)
			io.WriteString(w, `{"error":{"code":"not_retryable","message":"only failed jobs can be retried"}}`)
		default:
			w.WriteHeader(http.StatusAccepted)
			io.WriteString(w, `{"retrying":[{"id":"n1","state":"received","title":"T","batch":"p1"}]}`)
		}
	})
	f, err := c.Failed(context.Background())
	if err != nil || len(f) != 1 || f[0].Reason != "gone" {
		t.Fatalf("failed: %+v %v", f, err)
	}
	j, err := c.Retry(context.Background(), "f1")
	if err != nil || len(j) != 1 || j[0].ID != "n1" || j[0].Batch != "p1" {
		t.Fatalf("retry: %+v %v", j, err)
	}
	if _, err = c.Retry(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	if _, err = c.Retry(context.Background(), "busy"); !IsCode(err, "not_retryable") {
		t.Fatalf("got %v", err)
	}
	want := "GET /failed job= all= json|POST /retry job=f1 all= json|POST /retry job= all=1 json|POST /retry job=busy all= json"
	if got := strings.Join(asked, "|"); got != want {
		t.Fatalf("asked %s", got)
	}
}

func TestTargetPlaylists(t *testing.T) {
	c := fake(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/playlists" {
			io.WriteString(w, `{"playlists":[{"id":"gym","name":"Gym","song_count":3,"default":false}]}`)
			return
		}
		_ = r.ParseForm()
		if _, sent := r.PostForm["target"]; sent != (r.PostForm.Get("url") == "with") {
			t.Errorf("target sent=%v for %s", sent, r.PostForm.Get("url"))
		}
		io.WriteString(w, `{"result":"queued","target":{"id":"gym","name":"Gym","state":"pending"}}`)
	})
	p, err := c.Playlists(context.Background())
	if err != nil || len(p) != 1 || p[0].Name != "Gym" || p[0].SongCount != 3 {
		t.Fatalf("got %+v %v", p, err)
	}
	r, err := c.Add(context.Background(), "with", "gym")
	if err != nil || r.Target == nil || r.Target.State != TargetPending {
		t.Fatalf("got %+v %v", r, err)
	}
	if _, err = c.Add(context.Background(), "without", ""); err != nil {
		t.Fatal(err)
	}
}

func TestClearMeTube(t *testing.T) {
	c := fake(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/status" {
			io.WriteString(w, `{"playlist":{"id":"p"},"version":"0.3.0","features":["target","metube_clear"]}`)
			return
		}
		_ = r.ParseForm()
		if r.Method != http.MethodPost || r.URL.Path != "/metube/clear" || r.PostForm.Get("what") != ClearFinished || r.PostForm.Get("format") != "json" {
			t.Errorf("got %s %s %v", r.Method, r.URL.Path, r.PostForm)
		}
		io.WriteString(w, `{"cleared":12,"kept":1}`)
	})
	st, err := c.Status(context.Background())
	if err != nil || !st.Has(FeatureMeTubeClear) || st.Has("other") {
		t.Fatalf("got %+v %v", st, err)
	}
	r, err := c.ClearMeTube(context.Background(), ClearFinished)
	if err != nil || r.Cleared != 12 || r.Kept != 1 {
		t.Fatalf("got %+v %v", r, err)
	}
}
