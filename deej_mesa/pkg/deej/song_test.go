package deej

import "testing"

func TestCleanSongText(t *testing.T) {
	cases := map[string]string{
		"Pitty - Máscara (ao vivo)": "PITTY - MASCARA AO VIVO",
		"Joenn - Can't Move On":     "JOENN - CANT MOVE ON",
		"":                          "",
	}
	for in, want := range cases {
		if got := cleanSongText(in); got != want {
			t.Errorf("cleanSongText(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMicBars(t *testing.T) {
	cases := map[float32]int{0: 0, 0.01: 0, 0.25: 7, 1: 13, 2: 13}
	for in, want := range cases {
		if got := micBars(in); got != want {
			t.Errorf("micBars(%v) = %d, want %d", in, got, want)
		}
	}
}
