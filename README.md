# Mesa de Som caseira

Um mixer de volume físico para o Windows. Tem um botão giratório e quatro botões (três de canal e um de relógio/navegador), e controla o volume de cada programa em separado. Foi feito com peças de sucata e custou zero.

- **Botão giratório:** o encoder da rodinha de um mouse.
- **Placa:** um Arduino Uno (RoboCore BlackBoard).
- **Telas:** dois dígitos de 7 segmentos (hora) e a tela LCD de um MP3 de carro velho (canal, volume, música e um VU do som).
- **Inspiração:** as mesas de som da Fifine e o SmartKnob, com visual cyberpunk.

## O que faz

| Botão | Canal | Na tela | Controla |
|---|---|---|---|
| Geral | Geral | `GERAL` | fader do Voicemeeter (Strip 3), até +12 dB |
| Relógio | canal Navegador (Opera, Chrome, Edge, Firefox, Brave) | — | segurar: menu de configurações |
| Spotify | Spotify | `SPOT` | volume do `spotify.exe` |
| Discord | Discord | `DISC` | volume do `discord.exe` |

O firmware também tem um botão de play (1 toque = play/pause, 2 = anterior, segurar = próxima), desligado em `PLAY_ENABLED` porque não está montado.

- **Escolher canal:** aperte o botão. O dígito pequeno da tela mostra o número do canal (1, 2, 3).
- **Volume:** gire o encoder. Girando rápido, cada clique pula 3 vezes mais.
- **Mutar:** segure o botão do canal por 600 ms. Girar desmuta.
- **100%:** 2 toques rápidos no canal levam o volume a 100%; mais 2 toques voltam ao valor de antes.
- **Tela LCD:** quando você mexe, mostra o canal e o volume (`SPOT  45`) por 3 s, com o ícone `MONO` (mudo) ou `LOUD` (80% ou mais). Depois volta para a música do Spotify correndo.
- **Barra em arco:** um VU do som que está tocando no PC, com o ícone do equalizador.
- **Display de 7 segmentos:** só a hora. Primeiro a hora, depois os minutos, depois apaga um instante.
- **Configurações:** Segure o relógio para abrir o menu: `SAIDA` (saída do Voicemeeter), `DIA` e `NOITE` (brilho da luz da tela, 0 a 7), `DE` e `ATE` (horas da noite). Girar escolhe o item; um toque no relógio entra no item (o texto pisca) e girar muda o valor; outro toque volta. Segure de novo, toque num canal ou fique 10 s parado para fechar e salvar. Em `SAIDA`, cada clique do botão giratório passa para a próxima saída: `A1 E A2` → `SAIDA A1` → `SAIDA A2`.
- **Luz da tela:** mais fraca da 1h às 7h, se houver um transistor no pino 12 (ainda não montado).
- A mesa liga sozinha com o Windows.

## Como funciona

```
encoder + botões -> Arduino Uno --USB "v0|v1|v2" "K:..."--> deej_mesa -> volume de cada programa no Windows
   tela LCD <--USB "T:MUSICA" "H:HHMM" "M:n" "O:SAIDA"---/          |-> ponte_voicemeeter.ps1 -> Voicemeeter (Geral)
                                                                     \-> Voicemeeter (saídas A1/A2)
```

- **Firmware:** o [`src/main.cpp`](src/main.cpp) lê o encoder por tabela de quadratura e os botões com debounce. Acende a tela um segmento por vez, para cada pino puxar pouca corrente. Manda os volumes pela USB a cada 20 ms e recebe o nome da música, a hora e o nível do som. Monta a tela no máximo a cada 40 ms. Guarda volume e mute na EEPROM, porque o Uno reinicia quando o PC abre a porta.
- **[`deej_mesa/`](deej_mesa):** fork do [deej](https://github.com/omriharel/deej) (licença MIT). Mudanças, marcadas com `MESA DE SOM` no código:
  - manda a música do Spotify (título da janela) pela mesma USB: `T:ARTISTA - MUSICA`;
  - manda a hora a cada segundo: `H:HHMM`;
  - manda o nível do som que está tocando a cada 100 ms: `M:0`..`M:13` (pico da saída padrão);
  - recebe `K:PLAY`, `K:NEXT`, `K:PREV` e aperta a tecla de mídia do Windows;
  - recebe `K:OUT?` / `K:OUT`, lê ou gira as saídas A1/A2 do `Strip[3]` no Voicemeeter e responde `O:SAIDA A1`;
  - porta ocupada ou mesa desligada: avisa uma vez e continua tentando, em vez de fechar;
  - reconecta sozinho se a USB cair.
  - Compilar: `go build -o ../deej_mesa.exe -ldflags "-H=windowsgui -X main.buildType=release" ./pkg/deej/cmd` dentro de `deej_mesa/`. (sem `-s -w`: com eles o Windows Defender apagou o exe como falso positivo)
- **[`config.yaml`](config.yaml):** configuração do deej (canais, porta COM).
- **[`ponte_voicemeeter.ps1`](ponte_voicemeeter.ps1):** o Voicemeeter ignora o volume do Windows. Esta ponte lê o volume geral do Windows e copia para o fader `Strip[3]` pela `VoicemeeterRemote64.dll`. 0% vira -60 dB e 100% vira +12 dB, o máximo do fader. Acima de 0 dB pode estourar.
- **[`iniciar_mesa.bat`](iniciar_mesa.bat):** liga o `deej_mesa.exe` e a ponte, sem abrir nenhum dos dois duas vezes. Um atalho na pasta Inicializar roda esse arquivo.
- **[`manter_deej.ps1`](manter_deej.ps1):** o `iniciar_mesa.bat` liga o `deej_mesa.exe` por este arquivo, que liga de novo se ele fechar com erro. O próprio deej_mesa tem um vigia: se o envio da música e da hora parar por 60 s, ele grava `logs/travou-*.log` (onde cada parte do programa estava) e fecha, para ser religado. Fechar pelo **Quit** da bandeja não religa.
- **Para gravar o firmware:** feche o deej_mesa pelo **Quit** da bandeja. Se só matar o processo, o `manter_deej.ps1` liga de novo em 3 s e ocupa a COM6.

## Hardware

As ligações estão em [GUIA_UNO.md](GUIA_UNO.md) (encoder) e [GUIA_V3.md](GUIA_V3.md) (tela e botões).

| Peça | Pino do Uno |
|---|---|
| Encoder A / B | 2 / 3 (o comum vai no GND; o comum **não** é a perna do meio) |
| Segmentos a..g (300 Ω cada) | 5..11 |
| Comum dos dígitos (esquerdo / direito) | A4 / A5 |
| 4 botões (Discord, Spotify, Relógio, Geral) | todos no A0 por uma escada de resistores: 2×300 Ω do 5V ao A0 (mais a puxada interna); 3×300 Ω em série a partir do GND, cada botão liga o A0 a um ponto. Leituras medidas: Discord 8, Spotify 368, Relógio 516, Geral 615, solto 1023. Qual função fica em cada degrau: `BTN_AT` em `src/main.cpp` |
| Luz da tela (transistor, ainda não montado) | 12 |
| Livres | A2, A3 |

## Tela LCD do MP3 de carro

Reaproveita a tela do painel frontal de um MP3 de carro. A placa é a RM0833-2 e o chip que controla a tela é o CD75823B, compatível com o LC75823. São 8 caracteres alfanuméricos, um dígito pequeno e vários ícones.

- **Protocolo:** CCB (endereço `0x82` + 20 bytes).
- **Sinais na mesa:** CE -> A1, CLK -> 13, DAT -> 4.
- **Alimentação:** C+5V, INH e LED+ -> 5V.
- **Conector do painel:** L_CH, R_CH (P2 da frente), REMO (infravermelho), C+5V, GND, INH, CE, CLK, DAT, LED+, KEY1, KEY2. Os botões do painel são duas escadas de resistores (KEY1 e KEY2). O KEY1 funcionou com a puxada interna; o KEY2 precisa de um resistor de 1 kΩ a 4,7 kΩ. Ficaram de fora porque era preciso segurar a placa por trás para apertar.
- **Mapa completo:** [LCD_MAPA.md](LCD_MAPA.md). Cada caractere ocupa 15 bits, começando no bit `2 + 15n`.
- **Testes:** em [`testes_lcd/`](testes_lcd) estão o mapa da tela, por grupos e bit a bit, e um texto com fonte de 14 segmentos.

## Quando dá problema

| Sintoma | Causa |
|---|---|
| Botões fazendo coisa sozinhos (relógio liga e desliga, canal muta) | fio da puxada do A0 solto: o A0 flutua |
| Display mostra `--` e não sai som | canal mutado; segure o botão do canal ou gire o encoder |
| Tela LCD com coisas aleatórias | CLK (13) e DAT (4) trocados ou com mau contato |
| Tela LCD com animação estranha ou apagando | 5V ou GND da tela solto: ela vive dos fios de sinal |
| Texto da tela travando, display piscando | tela sendo reenviada demais; o firmware monta a tela no máximo a cada 40 ms |
| `deej_mesa.exe` some da pasta | Windows Defender (`Bearfoos.A!ml`, falso positivo); compilar sem `-s -w` ou pôr a pasta nas exclusões |

Para depurar sem multímetro, um teste que mostra a leitura do A0 no display e na tela ajudou mais que tudo.

## Próximos passos

- Transistor no pino 12 para a luz da tela.
- Botões do painel do MP3 (KEY1/KEY2), com um suporte que deixe a placa firme.
- Controle remoto pelo receptor infravermelho do painel (REMO).

## Versões anteriores

A pasta [`versoes/`](versoes) guarda cada etapa:
1. Teste do encoder.
2. Versão de botão único no ESP8266.
3. Migração para o Uno.
