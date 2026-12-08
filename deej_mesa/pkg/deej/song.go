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
