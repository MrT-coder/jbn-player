package tray

import "testing"

func TestNowPlaying(t *testing.T) {
	cases := []struct {
		artist, title string
		paused        bool
		want          string
	}{
		{"Bad Bunny", "Tití Me Preguntó", false, "Bad Bunny - Tití Me Preguntó"},
		{"Tame Impala", "Tame Impala - Nangs (Audio)", false, "Tame Impala - Nangs (Audio)"}, // YouTube titles name the artist
		{"rauw alejandro", "Rauw Alejandro, Arcángel - CAZADORES", false, "Rauw Alejandro, Arcángel - CAZADORES"},
		{"Queen", "Queen of Hearts", false, "Queen - Queen of Hearts"}, // a title that only starts alike
		{"", "Unknown", false, "Unknown"},
		{"Tame Impala", "Nangs", true, "Paused: Tame Impala - Nangs"},
	}
	for _, c := range cases {
		if got := NowPlaying(c.artist, c.title, c.paused); got != c.want {
			t.Errorf("got %q, want %q", got, c.want)
		}
	}
}
