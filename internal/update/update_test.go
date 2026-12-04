package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		latest, current string
		want            bool
	}{
		{"v0.7.0", "v0.6.0", true},
		{"v0.6.1", "v0.6.0", true},
		{"v1.0.0", "v0.9.9", true},
		{"v0.10.0", "v0.9.0", true},
		{"v0.6.0", "v0.6.0", false},
		{"v0.5.0", "v0.6.0", false},
		{"v0.7.0", "dev", false},             // dev builds never update
		{"v0.7.0", "v0.6.0-3-gabc123", true}, // a build past a tag is that tag
		{"garbage", "v0.6.0", false},
	} {
		if got := newer(c.latest, c.current); got != c.want {
			t.Errorf("newer(%q, %q) = %v, want %v", c.latest, c.current, got, c.want)
		}
	}
}

// fakeGitHub answers releases/latest with tag and counts the calls.
func fakeGitHub(t *testing.T, tag string) *atomic.Int32 {
	t.Helper()
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("User-Agent") == "" {
			t.Error("GitHub needs a User-Agent")
		}
		w.Write([]byte(`{"tag_name":"` + tag + `","html_url":"https://example.test/` + tag + `"}`))
	}))
	t.Cleanup(srv.Close)
	old := latestURL
	latestURL = srv.URL
	t.Cleanup(func() { latestURL = old })
	return &calls
}

func withVersion(t *testing.T, v string) {
	t.Helper()
	old := Version
	Version = v
	t.Cleanup(func() { Version = old })
}

func TestCheckFindsANewRelease(t *testing.T) {
	withVersion(t, "v0.6.0")
	calls := fakeGitHub(t, "v0.7.0")
	path := filepath.Join(t.TempDir(), "update.json")
	now := time.Date(2026, 12, 3, 20, 0, 0, 0, time.UTC)

	info, err := Check(context.Background(), path, now, false)
	if err != nil {
		t.Fatal(err)
	}
	if !info.Available || info.Latest != "v0.7.0" || info.Current != "v0.6.0" || info.URL != "https://example.test/v0.7.0" {
		t.Fatalf("info = %+v", info)
	}

	// Within a day the answer comes from the file, not from GitHub.
	if info, err = Check(context.Background(), path, now.Add(23*time.Hour), false); err != nil || !info.Available {
		t.Fatalf("cached: %+v, %v", info, err)
	}
	if calls.Load() != 1 {
		t.Fatalf("GitHub was asked %d times within a day", calls.Load())
	}
	// A day later, or when forced, GitHub is asked again.
	Check(context.Background(), path, now.Add(25*time.Hour), false)
	Check(context.Background(), path, now.Add(25*time.Hour), true)
	if calls.Load() != 3 {
		t.Fatalf("GitHub was asked %d times, want 3", calls.Load())
	}
}

func TestLaterHidesThatVersionOnly(t *testing.T) {
	withVersion(t, "v0.6.0")
	fakeGitHub(t, "v0.7.0")
	path := filepath.Join(t.TempDir(), "update.json")
	now := time.Now()

	if _, err := Check(context.Background(), path, now, false); err != nil {
		t.Fatal(err)
	}
	if err := Dismiss(path, "v0.7.0"); err != nil {
		t.Fatal(err)
	}
	info, _ := Check(context.Background(), path, now, false)
	if !info.Available || !info.Dismissed {
		t.Fatalf("after Later: %+v", info)
	}

	fakeGitHub(t, "v0.8.0")
	info, _ = Check(context.Background(), path, now, true)
	if !info.Available || info.Dismissed || info.Latest != "v0.8.0" {
		t.Fatalf("a newer release must show again: %+v", info)
	}
}

func TestCheckUpToDateAndDev(t *testing.T) {
	fakeGitHub(t, "v0.6.0")
	path := filepath.Join(t.TempDir(), "update.json")

	withVersion(t, "v0.6.0")
	if info, err := Check(context.Background(), path, time.Now(), true); err != nil || info.Available {
		t.Fatalf("up to date: %+v, %v", info, err)
	}

	calls := fakeGitHub(t, "v0.7.0")
	withVersion(t, "dev")
	if info, err := Check(context.Background(), path, time.Now(), true); err != nil || info.Available || calls.Load() != 0 {
		t.Fatalf("dev build: %+v, %v, %d calls", info, err, calls.Load())
	}
}

func TestCheckFailureIsReported(t *testing.T) {
	withVersion(t, "v0.6.0")
	old := latestURL
	latestURL = "http://127.0.0.1:1/unreachable"
	t.Cleanup(func() { latestURL = old })
	info, err := Check(context.Background(), filepath.Join(t.TempDir(), "update.json"), time.Now(), true)
	if err == nil || info.Available || info.Current != "v0.6.0" {
		t.Fatalf("unreachable GitHub: %+v, %v", info, err)
	}
}
