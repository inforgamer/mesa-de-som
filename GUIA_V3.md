# Mesa de Som v3/v4: 4 botões + display de 2 dígitos + tela LCD (Arduino Uno)

## Peças
- 2 displays de 7 segmentos, catodo comum (5161AS e 5611AH)
- 12 resistores de **300 Ω** (laranja, preto, marrom, dourado): 7 para o display e 5 para a escada dos botões
- 4 botões táteis
- tela LCD do MP3 de carro (veja [LCD_MAPA.md](LCD_MAPA.md))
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

### Botões: escada de resistores no A0
Os 4 botões usam um pino só, o **A0**. Cada botão, quando apertado, faz o A0 ler um valor diferente.

```
5V --[P1]--+--[P2]--+------------------------- A0
                    |      |       |       |
                   Disc   Spot   Relog   Geral   (botões)
                    |      |       |       |
GND ----------------+-[E1]-+--[E2]-+--[E3]-+
```

- **Puxada (P1 e P2):** do 5V até a linha do A0. Segura o A0 em 1023 quando nada está apertado.
- **Escada (E1, E2, E3):** em fila a partir do GND. A ponta depois do E3 não liga em mais nada.
- **Linha do A0:** só a ponta do P2, o fio do A0 e uma perna de cada botão. **Nenhuma** perna da escada encosta nela.
- **Botão:** use duas pernas **na diagonal**. Pernas do mesmo lado podem já estar ligadas por dentro.

| Botão | Ponto da escada | Leitura | Display no teste ao vivo |
|-------|-----------------|---------|--------------------------|
| Discord | GND | ~8 | 00 |
| Spotify | entre E1 e E2 | ~368 | 36 |
| Relógio | entre E2 e E3 | ~516 | 51 |
| Geral | depois do E3 | ~615 | 61 |
| nada | — | 1023 | 99 |

Se mudar a ordem dos botões na protoboard, mude `BTN_AT` em `src/main.cpp`.

### Tela LCD
| Tela | Pino do Uno |
|------|-------------|
| CE | A1 |
| CLK (CL) | 13 |
| DAT (DI) | 4 |
| C+5V, INH, LED+ | 5V |
| GND | GND |

## Como usar
- **Aperta** Geral, Spotify ou Discord: escolhe o canal. A tela LCD mostra o nome e o volume por 3 s; o dígito pequeno mostra o número do canal.
- **Gira**: muda o volume do canal escolhido. Girando rápido, pula 3 vezes mais.
- **Segura** o botão do canal (0,6 s): muta ou desmuta. Ícone `MONO` = mudo, `LOUD` = 80% ou mais.
- **2 toques** no canal: volume a 100%; mais 2 toques voltam ao valor de antes.
- **Toque** no Relógio: canal Navegador.
- **Segura** Relógio: Segure o relógio para abrir o menu: `SAIDA` (saída do Voicemeeter), `DIA` e `NOITE` (brilho da luz da tela, 0 a 7), `DE` e `ATE` (horas da noite). Girar escolhe o item; um toque no relógio entra no item (o texto pisca) e girar muda o valor; outro toque volta. Segure de novo, toque num canal ou fique 10 s parado para fechar e salvar.
- **Display de 7 segmentos**: só a hora (hora, minutos, apagão).
- **Barra em arco**: VU do som que está tocando no PC.

### Luz da tela (mais fraca a noite)
O firmware controla a luz da tela pelo **pino 12**: brilho cheio de dia, 2/7 da 1h às 7h.
Usa um transistor **PNP A1015**. Olhando a face reta, pernas para baixo: **E C B** (emissor, coletor, base).

| Perna do A1015 | Vai em |
|---|---|
| E (esquerda) | 5V |
| C (meio) | LED+ da tela (tire o LED+ do 5V) |
| B (direita) | pino 12, com o resistor de 300 Ω no caminho |

## Se der errado
- Um número aparece "torto": dois fios de segmento estão trocados. Compare com a tabela.
- Um display não acende: confira o fio do COM dele (A4 ou A5).
- Os dois mostram tudo aceso ou nada: o display pode ser de **anodo** comum. Me avise.
- Botões fazendo coisa sozinhos: o A0 está solto. Confira a puxada (P1 e P2).
- Um botão não faz nada: a perna dele não está na fileira certa. Use a diagonal.
- Tela com coisas aleatórias: CLK (13) e DAT (4) trocados ou com mau contato.
- Tela com animação estranha ou apagando: 5V ou GND da tela solto.
- Texto da tela travando ou display piscando: a tela estava sendo reenviada demais; o firmware atual monta no máximo a cada 40 ms.
- Brilho fraco: é de propósito. O código acende 1 segmento por vez para não passar do limite do Uno com 300 Ω.
