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
	cases := map[float32]int{0: 0, 0.01: 0, 0.0625: 7, 0.25: 13, 1: 13}
	for in, want := range cases {
		if got := micBars(in); got != want {
			t.Errorf("micBars(%v) = %d, want %d", in, got, want)
		}
	}
}

func TestNextOutputCycles(t *testing.T) {
	a1, a2 := 1, 1
	want := []string{"SAIDA A1", "SAIDA A2", "A1 E A2"}
	for _, w := range want {
		a1, a2 = nextOutput(a1, a2)
		if got := outputLabel(a1, a2); got != w {
			t.Errorf("got %q, want %q", got, w)
		}
	}
	if a1, a2 = nextOutput(0, 0); a1 != 1 || a2 != 1 {
		t.Errorf("nextOutput(0,0) = %d,%d, want 1,1", a1, a2)
	}
}
