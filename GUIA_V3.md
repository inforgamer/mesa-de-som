# Mesa de Som v3: 4 botões + display de 2 dígitos (Arduino Uno)

## Peças
- 2 displays de 7 segmentos, catodo comum (5161AS e 5611AH)
- 7 resistores de **300 Ω** (laranja, preto, marrom, dourado)
- 4 botões táteis
- encoder: continua como está (2, 3 e GND)

## Perninhas do display (igual nos dois)
Olhando de frente, com o pontinho (ponto decimal) embaixo à direita:

```
 em cima:   10   9   8   7   6
             g   f  COM  a   b

 embaixo:    1   2   3   4   5
             e   d  COM  c   ponto (não usa)
```

O 3 e o 8 são a mesma coisa (COM): use qualquer um dos dois.

## Ligações

### Segmentos (os 2 displays juntos)
Ligue a perna **a** do display da esquerda com a perna **a** do display da direita.
Desse ponto sai **um** resistor de 300 Ω para o pino do Uno. Faça o mesmo com todas as letras:

| Segmento | Perna do display | Resistor | Pino do Uno |
|----------|------------------|----------|-------------|
| a        | 7                | 300 Ω    | 5           |
| b        | 6                | 300 Ω    | 6           |
| c        | 4                | 300 Ω    | 7           |
| d        | 2                | 300 Ω    | 8           |
| e        | 1                | 300 Ω    | 9           |
| f        | 9                | 300 Ω    | 10          |
| g        | 10               | 300 Ω    | 11          |

### Comum de cada display (sem resistor)
| Display  | Perna | Pino do Uno |
|----------|-------|-------------|
| esquerda | 3 ou 8 | A4         |
| direita  | 3 ou 8 | A5         |

### Botões (sem resistor)
Cada botão: uma perna no pino, a perna **na diagonal** no GND.
Só precisa dessas 2 pernas: as outras 2 podem ser dobradas ou cortadas.

| Botão | Canal               | Pino do Uno |
|-------|---------------------|-------------|
| GE    | Geral (Voicemeeter) | 12          |
| SP    | Spotify             | A0          |
| dc    | Discord             | A3          |
| In    | Relógio (desde a v4; antes era o Mic) | A2          |

## Como usar
- **Aperta** GE, SP ou dc: escolhe o canal. A tela LCD mostra o nome, o volume e a barra.
- **Gira**: muda o volume do canal escolhido.
- **Segura** o botão (0,6 s): muta ou desmuta aquele canal.
- **Aperta** In: o display alterna entre o volume Geral e a hora (hora, minutos, apagão).

## Se der errado
- Um número aparece "torto": dois fios de segmento estão trocados. Compare com a tabela.
- Um display não acende: confira o fio do COM dele (A4 ou A5).
- Os dois mostram tudo aceso ou nada: o display pode ser de **anodo** comum. Me avise.
- Brilho fraco: é de propósito. O código acende 1 segmento por vez para não passar do limite do Uno com 300 Ω.
