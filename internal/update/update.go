// Package update tells the window when a newer release is out and installs it
// by running the same installer the README gives (install.sh / install.ps1),
// so updating never needs a terminal. Only the popup process checks, at most
// once a day; the tray process never touches the network for this.
package update

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Version is the release this binary was built from ("v0.7.0"), set by the
// build scripts with -ldflags "-X jbnplayer/internal/update.Version=...".
// A build without it ("dev") never looks for updates.
var Version = "dev"

const (
	repo     = "MrT-coder/jbn-player"
	interval = 24 * time.Hour
)

// latestURL is GitHub's "latest release" endpoint; tests point it elsewhere.
var latestURL = "https://api.github.com/repos/" + repo + "/releases/latest"

// Info is what the window shows.
type Info struct {
	Current   string `json:"current"`
	Latest    string `json:"latest,omitempty"`
	URL       string `json:"url,omitempty"` // the release page
	Available bool   `json:"available"`     // Latest is newer than Current
	Dismissed bool   `json:"dismissed"`     // the user said "Later" to Latest
	// CanInstall: this copy is the one the installer manages, so Install
	// replaces it. Otherwise the window tells how to update by hand.
	CanInstall bool `json:"canInstall"`
}

// state is saved between popups so GitHub is asked at most once a day.
type state struct {
	CheckedAt time.Time `json:"checkedAt"`
	Latest    string    `json:"latest"`
	URL       string    `json:"url"`
	Dismissed string    `json:"dismissed,omitempty"` // the version "Later" was said to
}

// DefaultPath is the state file, next to the log in the user cache folder.
func DefaultPath() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "jbn-player", "update.json"), nil
}

// Check reports whether a newer release exists. GitHub is asked when the last
// answer is older than a day, or when force is set ("Check now"); a failure
// keeps the last known answer and returns the error.
func Check(ctx context.Context, path string, now time.Time, force bool) (Info, error) {
	info := Info{Current: Version, CanInstall: installable()}
	if _, ok := parse(Version); !ok {
		return info, nil // dev build
	}
	st := load(path)
	var err error
	if force || now.Sub(st.CheckedAt) >= interval || now.Before(st.CheckedAt) {
		var tag, url string
		if tag, url, err = fetchLatest(ctx); err == nil {
			st.CheckedAt, st.Latest, st.URL = now, tag, url
			if serr := save(path, st); serr != nil {
				err = serr
			}
		}
	}
	info.Latest, info.URL = st.Latest, st.URL
	info.Available = newer(st.Latest, Version)
	info.Dismissed = info.Available && st.Dismissed == st.Latest
	return info, err
}

// Dismiss hides the notice for version v; a newer release shows it again.
func Dismiss(path, v string) error {
	st := load(path)
	st.Dismissed = v
	return save(path, st)
}

func fetchLatest(ctx context.Context) (tag, url string, err error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latestURL, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("User-Agent", "jbn-player")
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("GitHub answered %s", resp.Status)
	}
	var rel struct {
		Tag string `json:"tag_name"`
		URL string `json:"html_url"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&rel); err != nil {
		return "", "", err
	}
	if _, ok := parse(rel.Tag); !ok {
		return "", "", fmt.Errorf("unexpected release tag %q", rel.Tag)
	}
	return rel.Tag, rel.URL, nil
}

func load(path string) state {
	var st state
	if raw, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(raw, &st) // a corrupt file just means "never checked"
	}
	return st
}

func save(path string, st state) error {
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// parse reads "v1.2.3", ignoring what git describe adds after it
// ("v1.2.3-4-gabc123" is a build past v1.2.3).
func parse(v string) ([3]int, bool) {
	var n [3]int
	v, ok := strings.CutPrefix(v, "v")
	if !ok {
		return n, false
	}
	v, _, _ = strings.Cut(v, "-")
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return n, false
	}
	for i, p := range parts {
		x, err := strconv.Atoi(p)
		if err != nil || x < 0 {
			return n, false
		}
		n[i] = x
	}
	return n, true
}

// newer reports whether latest is a later release than current.
func newer(latest, current string) bool {
	l, ok1 := parse(latest)
	c, ok2 := parse(current)
	if !ok1 || !ok2 {
		return false
	}
	for i := range l {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	return false
}

// ErrManual means this copy was not installed by the installer, so Install
// would put a second copy somewhere else instead of updating this one.
var ErrManual = errors.New("this copy was not installed with the installer: run the install command from the README again")

// Install starts the installer in the background and returns. The installer
// stops jbn-player, replaces it and starts the new version; its output goes
// to update.log next to the state file.
func Install(path string) error {
	if !installable() {
		return ErrManual
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	log, err := os.OpenFile(filepath.Join(filepath.Dir(path), "update.log"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer log.Close() // the child keeps its own handle
	return runInstaller(log)
}

const scriptBase = "https://raw.githubusercontent.com/" + repo + "/main/"
