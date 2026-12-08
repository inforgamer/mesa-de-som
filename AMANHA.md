# Lista de pendências

## Feito
- **Microfone** (2026-12-08): o canal do mic saiu da mesa; o botão dele virou o botão do relógio.
- **Tela do MP3 de carro** (2026-12-08): funcionando. Mostra canal, volume, música do Spotify, ícones e o dígito do canal. Mapa em [LCD_MAPA.md](LCD_MAPA.md).
- **Botões na escada** (2026-12-08): os 4 botões num pino só (A0). Liberou os pinos 12, A2 e A3.
- **v5** (2026-12-08): VU do som na barra, aceleração do encoder, 2 toques = 100%, display só com a hora, troca de saída fone/caixa no Voicemeeter, Geral até +12 dB.
- **Botões do painel do MP3** (2026-12-08): testados e tirados. KEY1 funcionou (leituras 14, 19, 25, 31, 43, 59, 83, 111, 164, 527); KEY2 precisa de resistor de puxada. Era preciso segurar a placa por trás para apertar.

## Ideias
- Transistor no pino 12 para a luz da tela (o firmware já tem).
- Botões do painel de volta, com um suporte que deixe a placa firme e um resistor de 1 kΩ a 4,7 kΩ no KEY2.
- Controle remoto pelo receptor infravermelho do painel (pino REMO).
- Botão de play/pause: o firmware já tem (`PLAY_ENABLED`), falta montar com o resistor que sobrou.
- Soldar a escada de resistores e os fios da tela numa plaquinha, para não depender da protoboard.
