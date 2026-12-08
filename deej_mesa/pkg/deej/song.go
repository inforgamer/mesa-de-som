package deej

// MESA DE SOM: a tela LCD so tem A-Z, 0-9, espaco e "-"

import "strings"

var accentReplacer = strings.NewReplacer(
	"Á", "A", "À", "A", "Â", "A", "Ã", "A", "Ä", "A",
	"É", "E", "È", "E", "Ê", "E", "Ë", "E",
	"Í", "I", "Ì", "I", "Î", "I", "Ï", "I",
	"Ó", "O", "Ò", "O", "Ô", "O", "Õ", "O", "Ö", "O",
	"Ú", "U", "Ù", "U", "Û", "U", "Ü", "U",
	"Ç", "C", "Ñ", "N",
	"'", "", "’", "", "`", "",
)

// "Pitty - Máscara (ao vivo)" -> "PITTY - MASCARA AO VIVO"
func cleanSongText(s string) string {
	s = accentReplacer.Replace(strings.ToUpper(s))
	s = strings.Map(func(r rune) rune {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' {
			return r
		}
		return ' '
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

// meterBars: pico do som (0..1) -> 0..13 pedacos da barra. Musica fica perto do topo,
// entao a escala e reta (raiz quadrada deixava a barra sempre cheia); abaixo de 0,01 e silencio.
func meterBars(peak float32) int {
	if peak < 0.01 {
		return 0
	}
	n := int(float64(peak)*13 + 0.5)
	if n > 13 {
		n = 13
	}
	return n
}

// nextOutput: A1+A2 -> so A1 -> so A2 -> A1+A2 (qualquer outro estado vai pra A1+A2)
func nextOutput(a1, a2 int) (int, int) {
	switch {
	case a1 == 1 && a2 == 1:
		return 1, 0
	case a1 == 1:
		return 0, 1
	default:
		return 1, 1
	}
}

func outputLabel(a1, a2 int) string {
	switch {
	case a1 == 1 && a2 == 1:
		return "A1 E A2"
	case a1 == 1:
		return "SAIDA A1"
	default:
		return "SAIDA A2"
	}
}
