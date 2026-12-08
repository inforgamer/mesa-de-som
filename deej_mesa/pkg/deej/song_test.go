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
