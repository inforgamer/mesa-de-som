# Mesa de Som caseira

Um mixer de volume físico para o Windows. Tem um botão giratório e quatro botões (três de canal e relógio; um quinto, de play, está previsto), e controla o volume de cada programa em separado. Foi feito com peças de sucata e custou zero.

- **Botão giratório:** o encoder da rodinha de um mouse.
- **Placa:** um Arduino Uno (RoboCore BlackBoard).
- **Tela:** dois dígitos de 7 segmentos, que estão sendo trocados pela tela LCD de um MP3 de carro velho.
- **Inspiração:** as mesas de som da Fifine e o SmartKnob, com visual cyberpunk.

## O que faz

| Botão | Canal | Na tela | Controla |
|---|---|---|---|
| 1 | Geral | `GE` | fader do Voicemeeter (Strip 3), até 0 dB |
| 2 | Spotify | `SP` | volume do `spotify.exe` |
| 3 | Discord | `dc` | volume do `discord.exe` |
| 4 | Relógio | — | troca o display entre volume Geral e hora |
| 5 | Play (desligado por enquanto: `PLAY_ENABLED`) | — | 1 toque = play/pause, 2 toques = música anterior, segurar = próxima (tecla de mídia do Windows) |

- Aperte um botão para escolher o canal. A tela LCD mostra o nome e o volume, com uma barra em arco.
- O display de 7 segmentos mostra o volume Geral, de 00 a 99. Com o botão do relógio, mostra a hora: primeiro a hora, depois os minutos, depois apaga um instante.
- Gire o encoder para subir ou descer o volume.
- Segure um botão de canal por 600 ms para mutar o canal.
- A tela LCD mostra o canal e o volume (`SPOT  45`); parada por 3 s, mostra a música do Spotify correndo.
- A mesa liga sozinha com o Windows.

## Como funciona

```
encoder + botões -> Arduino Uno --USB "v0|v1|v2|v3"--> deej_mesa -> volume de cada programa no Windows
                          tela LCD <--USB "T:MUSICA"---/          \-> ponte_voicemeeter.ps1 -> Voicemeeter (Geral)
```

- **Firmware:** o [`src/main.cpp`](src/main.cpp) lê o encoder por tabela de quadratura e os botões com debounce. Acende a tela um segmento por vez, para cada pino puxar pouca corrente. Manda os volumes pela USB a cada 20 ms e recebe o nome da música.
- **[`deej_mesa/`](deej_mesa):** fork do [deej](https://github.com/omriharel/deej) (licença MIT). Mudanças, marcadas com `MESA DE SOM` no código:
  - manda a música do Spotify (título da janela) pela mesma USB: `T:ARTISTA - MUSICA`;
  - porta ocupada ou mesa desligada: avisa uma vez e continua tentando, em vez de fechar;
  - reconecta sozinho se a USB cair.
  - Compilar: `go build -o ../deej_mesa.exe -ldflags "-H=windowsgui -X main.buildType=release" ./pkg/deej/cmd` dentro de `deej_mesa/`. (sem `-s -w`: com eles o Windows Defender apagou o exe como falso positivo)
- **[`config.yaml`](config.yaml):** configuração do deej (canais, porta COM).
- **[`ponte_voicemeeter.ps1`](ponte_voicemeeter.ps1):** o Voicemeeter ignora o volume do Windows. Esta ponte lê o volume geral do Windows e copia para o fader `Strip[3]` pela `VoicemeeterRemote64.dll`. 0% vira -60 dB e 100% vira 0 dB; acima de 0 dB distorcia.
- **[`iniciar_mesa.bat`](iniciar_mesa.bat):** liga o `deej_mesa.exe` e a ponte, sem abrir nenhum dos dois duas vezes. Um atalho na pasta Inicializar roda esse arquivo.

## Hardware

As ligações estão em [GUIA_UNO.md](GUIA_UNO.md) (encoder) e [GUIA_V3.md](GUIA_V3.md) (tela e botões).

| Peça | Pino do Uno |
|---|---|
| Encoder A / B | 2 / 3 (o comum vai no GND; o comum **não** é a perna do meio) |
| Segmentos a..g (300 Ω cada) | 5..11 |
| Comum dos dígitos (esquerdo / direito) | A4 / A5 |
| 4 botões (Discord, Spotify, Relógio, Geral) + Play futuro | todos no A0 por uma escada de resistores: 2×300 Ω do 5V ao A0 (mais a puxada interna); 3×300 Ω em série a partir do GND, cada botão liga o A0 a um ponto. Leituras medidas: Discord 8, Spotify 368, Relógio 516, Geral 615, solto 1023. Qual função fica em cada degrau: `BTN_AT` em `src/main.cpp` |
| Livres | 12, A2, A3 |

## Em andamento: tela LCD do MP3 de carro

Reaproveita a tela do painel frontal de um MP3 de carro. A placa é a RM0833-2 e o chip que controla a tela é o CD75823B, compatível com o LC75823. São 8 caracteres alfanuméricos, um dígito pequeno e vários ícones.

- **Protocolo:** CCB (endereço `0x82` + 20 bytes).
- **Sinais na mesa:** CE -> A1, CLK -> 13, DAT -> 4 (nos testes o CE ficava no A5, que agora volta pro display).
- **Alimentação:** C+5V, INH e LED+ -> 5V.
- **Mapa completo:** [LCD_MAPA.md](LCD_MAPA.md). Cada caractere ocupa 15 bits, começando no bit `2 + 15n`.
- **Testes:** em [`testes_lcd/`](testes_lcd) estão o mapa da tela, por grupos e bit a bit, e um texto com fonte de 14 segmentos.

## Próximos passos

- Trocar entre fone e caixa de som no Voicemeeter.

## Versões anteriores

A pasta [`versoes/`](versoes) guarda cada etapa:
1. Teste do encoder.
2. Versão de botão único no ESP8266.
3. Migração para o Uno.
