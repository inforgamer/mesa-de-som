# Mapa da tela do MP3 (CD75823B / LC75823)

Ligacao: C+5V, INH -> 5V | LED+ -> coletor do PNP A1015 (pino 12, ver GUIA_V3) | GND -> GND | CE -> A1 | CLK -> 13 | DAT -> 4
Protocolo CCB: endereco 0x82, 20 bytes (D1..D156 + 4 bits de controle zerados).
Atencao: se o 5V/GND da placa soltar, a tela vive pelos fios de dados e fica maluca
(brilho caindo, animacao sozinha). Solda do 5V/GND precisa estar firme.

## Grupos de 8 bits (byte N = bits 8N-7..8N), anotado em 2026-12-08

Caractere = alfanumerico de 14 segmentos, numerados da esquerda (1) para a direita (8).
Cada caractere ocupa ~2 bytes; sobra 1 bit de icone ou do digito pequeno por caractere.

| Grupo | Acende |
|---|---|
| 1 | car 1: parte (cima, baixo, esquerda, diagonais esquerdas, meio) |
| 2 | car 1: resto + nota musical, Dig.M (em cima a esquerda) |
| 3 | car 2: igual ao grupo 1 |
| 4 | car 2: resto + car 3: lateral de cima + AF + digito pequeno: lateral direita de cima |
| 5 | car 3: cima, baixo, lateral de baixo, interior (menos diagonal direita de cima e meio reto) |
| 6 | car 3: resto + car 4: os dois da esquerda |
| 7 | car 4: cima, baixo, interior (menos meio direito) |
| 8 | car 4: resto + car 5: esquerda, meio esquerdo + TP + digito pequeno: direita de baixo |
| 9 | car 5: cima, baixo, interior (menos esquerda de baixo) |
| 10 | car 5: os dois da direita + Bluetooth + pasta + car 6: esquerda e interior esquerdo |
| 11 | car 6: cima, baixo, interior (menos esquerda cima/baixo) + ponto depois dele |
| 12 | car 6: os dois da direita + PTY + car 7: lado esquerdo e interior esquerdo |
| 13 | car 7: cima, baixo, resto do meio, direita de cima + digito pequeno: baixo |
| 14 | car 7: ultimo + car 8: esquerda, interior esquerdo, baixo + digito pequeno: esquerda de baixo |
| 15 | car 8: resto + digito pequeno: esquerda de cima |
| 16 | iPod, circulo, LOUD, CLASS, POP, EON, enfeites em volta |
| 17 | ROCK, onda grande (esquerda em cima), barra de volume (direita embaixo) |
| 18 | barra de volume menor, enfeites na lateral direita |
| 19 | Sub.W |
| 20 | resto: MOD, REG, Loc.S, torre, circulo menor, barra de volume |

(O relato falado misturou alguns numeros de grupo entre 2 e 4 e entre 14 e 15;
 o mapa bit a bit vai confirmar.)

## Bit a bit (bits 1..32 testados)

D1 = ST. Caractere n (1..8) comeca no bit D(2 + 15*(n-1)), 15 bits cada, nesta ordem:

| offset | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 | 11 | 12 | 13 | 14 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| segmento | F | E | K | H | G1 | D | A | I+L | M | J | G2 | icone | B | C | digito pequeno |

Segmentos: a cima, b dir cima, c dir baixo, d baixo, e esq baixo, f esq cima, g1/g2 meio,
h/j diagonais de cima (esq/dir), i/l reto do centro (ligados juntos), k/m diagonais de baixo.
Icones vistos: car1 = Dig.M/nota (D13), car2 = AF (D28).
Digito pequeno: D16 = a, D31 = b (os outros seguem nos caracteres seguintes).
Bits D122..D156: icones (grupos 16..20).

Teste de texto (fonte de 14 segmentos): scratchpad lcdtexto/src/main.cpp.

## Icones D122..D156 (testados bit a bit)

| Bit | Acende |
|---|---|
| D122 | EON |
| D123 | LOUD |
| D124..D126 | pontinhos do circulo (animacao) |
| D127 | CLASS |
| D128 | POP |
| D129 | ROCK |
| D130..D135 | arco maior, em ordem |
| D136 | ultimo pedaco do arco maior + 2 arcos de fora |
| D137 | equalizador |
| D138..D143 | arco menor, em ordem |
| D144 | desenho com 4 divisorias |
| D145 | Sub.W |
| D146..D152 | nada |
| D153 | bolinha dentro do circulo |
| D154 | REG |
| D155 | Loc.S + torre |
| D156 | MONO |

Barra de volume da mesa: D138..D143 e depois D130..D136 (13 niveis).
