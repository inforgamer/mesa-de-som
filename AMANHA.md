# Lista de pendências

## Para a próxima (parou em 2026-12-08, de noite)
1. **Windows Defender mata o deej_mesa.exe** (`Trojan:Win32/Bearfoos.A!ml`, falso positivo): de novo em 2026-12-09 15:51, e provavelmente foi isso que o fechou "sozinho" em 2026-12-08 21:50. Pôr a pasta `F:\MesaDeSom` nas exclusões do Defender (Segurança do Windows -> Proteção contra vírus e ameaças -> Exclusões).
2. **Luz da tela (A1015):** com a base no GND acende, então o transistor e a ligação estão bons. Com a base no pino 12 não acendeu.
   - Gravar o teste `pisca12` (scratchpad), que pisca o pino 12 a cada 1 s. **Depois, gravar a mesa de volta**, porque o teste não manda volume.
   - Pisca: o problema é o firmware (`refreshDisplay`, pino 12 em LOW = aceso).
   - Não pisca: o fio não está no pino 12 de verdade (é o furo ao lado do 13).
3. **Auditoria, item 1:** 2 toques no Geral levam a +12 dB de uma vez. Tirar os 2 toques do canal Geral.
4. **Auditoria, item 2:** a primeira leitura do Voicemeeter depois de conectar vem 0; esperar ~200 ms depois do login.
5. **Auditoria, item 3:** `vmFloat` não confere se a leitura deu certo (Voicemeeter fechado mostra saída inventada).
6. **Auditoria, item 4:** `lcdSend` com `shiftOut` leva ~2 ms; trocar por escrita direta nas portas.
7. **Auditoria, item 5:** `LCD_MAPA.md` ainda diz CE -> A5 (é A1).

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
