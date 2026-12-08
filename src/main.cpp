// =====================================================================
//  MESA DE SOM CASEIRA v5 - Arduino Uno + deej_mesa
//
//  1 encoder (rodinha de mouse) + 4 botoes num pino so (escada de resistores no A0)
//  + display de 2 digitos + tela LCD do MP3 de carro (CD75823B)
//
//  APERTA Geral/Spotify/Discord ... escolhe o canal
//  SEGURA o botao .... muta / desmuta aquele canal
//  GIRA .............. muda o volume do canal escolhido
//  2 TOQUES no canal . volume vai pra 100%; 2 toques de novo: volta pro valor de antes
//  GIRA RAPIDO ....... pula 3x mais
//  SEGURA RELOGIO .... modo de troca de saida: cada toque no relogio gira A1+A2 -> A1 -> A2
//                      no Voicemeeter (a tela mostra qual); sai segurando 3 s ou 5 s sem mexer
//  PLAY .............. 1 toque = play/pause, 2 toques = musica anterior, segurar = proxima (desligado: PLAY_ENABLED)
//
//  Display de 7 segmentos: so a hora: HH, depois MM, depois apaga.
//  Tela LCD: mexeu, mostra canal e volume (ex: "SPOT  45") por 3 s; depois a musica correndo.
//            Digito pequeno = numero do canal. MONO = mudo, LOUD = 80%+ (so junto com o volume).
//            A barra em arco e so do microfone: mexe com a voz e o equalizador acende.
//  Luz da tela: transistor no pino 12, mais fraca a noite (22h..7h).
//
//  Manda os valores pela USB:  512|512|512        (lidos pelo deej_mesa)
//  Recebe do PC:               T:ARTISTA - MUSICA  (vazio = nada tocando)
//                              H:HHMM              (hora, a cada 1 s)
//                              M:n                 (microfone, 0..13, a cada 100 ms falando)
//                              O:NOME              (saida de som que ficou ligada)
//  Manda pro PC:               K:PLAY / K:NEXT / K:PREV  (o deej_mesa aperta a tecla de midia)
//                              K:OUT? / K:OUT      (qual saida esta ligada / passa pra proxima)
//  Painel do MP3 (KEY1 no A2): M1..M3 canais, M4 anterior, M5 play/pause, M6 proxima,
//                      TUP/TDN volume, BAND troca de saida, AMS muta o canal
//  (a versao do ESP8266 com 1 botao e LED RGB esta em versoes/)
// =====================================================================
#include <Arduino.h>
#include <EEPROM.h>

// ---------------- AJUSTES ----------------
const long BAUD = 115200;               // igual ao baud_rate do config.yaml
const int  STEPS_PER_DETENT = 2;        // medido: rodinha do mouse da 2 passos por clique
const int  VOLUME_STEP = 41;            // quanto cada clique muda (41 = ~4%)
const bool INVERT_ENCODER = true;       // medido: girar pra direita dava passos negativos
const unsigned long SEND_INTERVAL_MS = 20;     // checa mudancas a cada 20 ms
const unsigned long KEEPALIVE_MS = 20;         // o deej para de ler se a USB fica sem dados: manda sempre (o LED TX pisca, tampe com fita)
const unsigned long DEBOUNCE_MS = 50;      // 30 deixava um toque com mau contato virar "2 toques" (100%)
const unsigned long LONG_PRESS_MS = 600;   // tempo segurando pra mutar
const unsigned long CLOCK_STEP_MS = 1500;  // relogio: HH por 1,5 s, MM por 1,5 s, apagado 0,4 s
const unsigned long CLOCK_GAP_MS = 400;
const unsigned long DOUBLE_TAP_MS = 350;   // play: segundo toque dentro disso = musica anterior
const bool PLAY_ENABLED = false;          // botao play (5o degrau da escada) desligado: nao tem botao montado
const unsigned long LCD_CHANNEL_MS = 3000; // mexeu: a tela LCD mostra o canal por 3 s, depois volta pra musica
const unsigned long SCROLL_MS = 400;       // velocidade do texto correndo
const unsigned long ACCEL_MS = 60;         // cliques mais juntos que isso = girando rapido: pula 3x
const int  ACCEL_FACTOR = 3;
const int  LOUD_PERCENT = 80;              // icone LOUD acende a partir daqui
const unsigned long MIC_TIMEOUT_MS = 500;  // sem "M:" do PC por isso: o mic esta calado
const unsigned long OUT_EXIT_HOLD_MS = 3000; // modo de troca de saida: segurar o relogio 3 s sai
const unsigned long OUT_IDLE_MS = 5000;      // ... ou 5 s sem mexer
const unsigned long MIC_DECAY_MS = 80;     // a barra do mic desce 1 pedaco a cada 80 ms
const int  BACKLIGHT_DAY = 7, BACKLIGHT_NIGHT = 2;   // brilho da luz da tela, 0..7
const int  NIGHT_FROM_H = 22, NIGHT_TO_H = 7;        // noite: das 22h as 7h

// ---------------- PINOS ----------------
const int ENC_A = 2;     // ponta do encoder (o GND continua na mesma perna de antes)
const int ENC_B = 3;
// segmentos a..g, cada um com resistor de 300 ohm (os 2 digitos usam os mesmos 7 fios)
const int SEG[7] = { 5, 6, 7, 8, 9, 10, 11 };
// perna COMUM (catodo) de cada digito: LOW = digito ligado
const int DIG[2] = { A4, A5 };   // A4 = digito da esquerda, A5 = da direita
// tela LCD do MP3 (C+5V, INH e LED+ no 5V). Mapa em LCD_MAPA.md
const int LCD_CE = A1, LCD_CLK = 13, LCD_DAT = 4;
// luz de fundo da tela por transistor (base com resistor no pino 12; sem o transistor, nada acontece)
const int BACKLIGHT_PIN = 12;
// Os 5 botoes ficam no A0 por uma escada de resistores (2x300 do 5V ao A0; 4x300 em serie
// a partir do GND, cada botao liga o A0 num ponto). Leitura esperada: 0, 341, 512, 614, 682; solto = 1023.
const int BTN_PIN = A0;
const int BTN_LIMITS[5] = { 170, 426, 563, 648, 850 };   // meio do caminho entre as leituras
enum { BTN_GE, BTN_SP, BTN_DC, BTN_CLOCK, BTN_PLAY, NUM_BUTTONS };
// Funcao de cada degrau da escada (do GND pra cima), na ordem em que os botoes estao na protoboard
const uint8_t BTN_AT[NUM_BUTTONS] = { BTN_DC, BTN_SP, BTN_CLOCK, BTN_GE, BTN_PLAY };

// ---------------- CANAIS ----------------
// A ordem aqui = a ordem do slider_mapping no config.yaml
struct Channel {           // o canal i e o botao i da escada
  const char *name;   // nome na tela LCD (ate 5 letras)
  int value;          // 0..1023
  bool muted;
};

Channel channels[] = {
  { "GERAL", 512, false },   // 0 Geral
  { "SPOT",  512, false },   // 1 Spotify
  { "DISC",  512, false },   // 2 Discord
};
const int NUM_CHANNELS = sizeof(channels) / sizeof(channels[0]);
int current = 0;

// ---------------- DISPLAY ----------------
// bit0 = segmento a ... bit6 = segmento g
const uint8_t DIGITS[10] = { 0x3F, 0x06, 0x5B, 0x4F, 0x66, 0x6D, 0x7D, 0x07, 0x7F, 0x6F };
const uint8_t DASH = 0x40;
uint8_t shown[2] = { 0, 0 };
int clockMin = -1;                 // minutos do dia (0..1439) que o PC mandou; -1 = ainda nao chegou
unsigned long clockAt = 0;         // millis() quando chegou

// 0..1023 -> 0..99 (o display so tem 2 digitos)
int toPercent(int v) { return (long)v * 99 / 1023; }

int nowMinutes() {   // minutos do dia (0..1439), -1 = o PC ainda nao mandou a hora
  if (clockMin < 0) return -1;
  return (clockMin + (millis() - clockAt) / 60000) % 1440;   // anda sozinho se o PC parar de mandar
}

int backlightLevel() {
  int m = nowMinutes();
  if (m < 0) return BACKLIGHT_DAY;
  int h = m / 60;
  return (h >= NIGHT_FROM_H || h < NIGHT_TO_H) ? BACKLIGHT_NIGHT : BACKLIGHT_DAY;
}

void showNumber(int n) { shown[0] = DIGITS[n / 10]; shown[1] = DIGITS[n % 10]; }

// o display mostra so a hora: HH, depois MM, depois apaga um instante (o volume fica na tela LCD)
void updateShown() {
  int m = nowMinutes();
  if (m < 0) { shown[0] = shown[1] = DASH; return; }
  unsigned long t = millis() % (2 * CLOCK_STEP_MS + CLOCK_GAP_MS);
  if (t < CLOCK_STEP_MS) showNumber(m / 60);
  else if (t < 2 * CLOCK_STEP_MS) showNumber(m % 60);
  else shown[0] = shown[1] = 0;   // apagado: marca o comeco da proxima hora
}

// Acende UM segmento por vez (nos 2 digitos juntos), bem rapido.
// Com 300 ohm cada pino de digito puxa no maximo ~10 mA, dentro do limite do Uno.
int seg = 0;
unsigned long lastSegAt = 0;

void refreshDisplay() {
  if (micros() - lastSegAt < 1000) return;   // 1 segmento por ms = ~140 quadros/s
  lastSegAt = micros();
  digitalWrite(SEG[seg], LOW);
  seg = (seg + 1) % 7;
  for (int d = 0; d < 2; d++) digitalWrite(DIG[d], (shown[d] >> seg) & 1 ? LOW : HIGH);
  digitalWrite(SEG[seg], HIGH);
  // luz da tela: liga em "nivel" de cada 7 passos (PWM feito aqui, o 12 nao tem PWM de hardware)
  digitalWrite(BACKLIGHT_PIN, seg < backlightLevel() ? HIGH : LOW);
}

// ---------------- TELA LCD (CD75823B, protocolo CCB) ----------------
// Caractere n (0..7) comeca no bit D(2 + 15n); dentro dele, na ordem de envio:
// F E K H G1 D A I/L M J G2 (icone) B C (digito pequeno). I e L sao o mesmo segmento.
const uint8_t LCD_ADDR = 0x82;
const int LCD_BYTES = 20;
uint8_t lcdBuf[LCD_BYTES];
unsigned long lcdSentAt = 0;
char song[65] = "";                 // musica mandada pelo PC
unsigned long lcdChannelUntil = 0;  // ate quando a tela mostra o canal em vez da musica
int scrollPos = 0;
unsigned long scrollAt = 0;

enum { A_ = 1 << 0, B_ = 1 << 1, C_ = 1 << 2, D_ = 1 << 3, E_ = 1 << 4, F_ = 1 << 5, G1 = 1 << 6, G2 = 1 << 7,
       H_ = 1 << 8, I_ = 1 << 9, J_ = 1 << 10, K_ = 1 << 11, M_ = 1 << 12 };
const uint16_t LCD_ORDER[14] = { F_, E_, K_, H_, G1, D_, A_, I_, M_, J_, G2, 0, B_, C_ };
// barra de volume: arco menor (D138..D143) e depois o arco maior (D130..D136) = 13 niveis
const uint8_t LCD_BAR[13] = { 138, 139, 140, 141, 142, 143, 130, 131, 132, 133, 134, 135, 136 };
const uint8_t LCD_LOUD = 123, LCD_EQ = 137, LCD_MONO = 156;   // icones (numero D do LCD_MAPA.md)
// digito pequeno: bit D de cada segmento a..g (0 = sem segmento)
const uint8_t SMALL_SEG[7] = { 16, 31, 61, 103, 106, 118, 46 };   // d e f deduzidos pelos grupos 13 e 15
int micLevel = 0;                   // 0..13, mandado pelo PC ("M:n")
unsigned long micAt = 0;
int micShown = 0;                   // o que a barra mostra (desce devagar)
unsigned long micDecayAt = 0;
char outName[9] = "";               // saida de som ligada ("O:NOME")
unsigned long outUntil = 0;
bool outMode = false;               // modo de troca de saida (segurou o relogio)
unsigned long outActionAt = 0;
uint8_t lcdSentBuf[LCD_BYTES];

void lcdBit(int d) { if (d > 0) { int b = d - 1; lcdBuf[b / 8] |= 0x80 >> (b % 8); } }

uint16_t glyph(char c) {
  switch (c) {
    case '0': return A_|B_|C_|D_|E_|F_|J_|K_;   case '1': return B_|C_|J_;
    case '2': return A_|B_|G1|G2|E_|D_;         case '3': return A_|B_|C_|D_|G1|G2;
    case '4': return F_|G1|G2|B_|C_;            case '5': return A_|F_|G1|G2|C_|D_;
    case '6': return A_|F_|E_|D_|C_|G1|G2;      case '7': return A_|B_|C_;
    case '8': return A_|B_|C_|D_|E_|F_|G1|G2;   case '9': return A_|B_|C_|D_|F_|G1|G2;
    case 'A': return A_|B_|C_|E_|F_|G1|G2;      case 'B': return A_|B_|C_|D_|G2|I_;
    case 'C': return A_|D_|E_|F_;               case 'D': return A_|B_|C_|D_|I_;
    case 'E': return A_|D_|E_|F_|G1;            case 'F': return A_|E_|F_|G1;
    case 'G': return A_|C_|D_|E_|F_|G2;         case 'H': return B_|C_|E_|F_|G1|G2;
    case 'I': return A_|D_|I_;                  case 'J': return B_|C_|D_|E_;
    case 'K': return E_|F_|G1|J_|M_;            case 'L': return D_|E_|F_;
    case 'M': return B_|C_|E_|F_|H_|J_;         case 'N': return B_|C_|E_|F_|H_|M_;
    case 'O': return A_|B_|C_|D_|E_|F_;         case 'P': return A_|B_|E_|F_|G1|G2;
    case 'Q': return A_|B_|C_|D_|E_|F_|M_;      case 'R': return A_|B_|E_|F_|G1|G2|M_;
    case 'S': return A_|F_|G1|G2|C_|D_;         case 'T': return A_|I_;
    case 'U': return B_|C_|D_|E_|F_;            case 'V': return E_|F_|K_|J_;
    case 'W': return B_|C_|E_|F_|K_|M_;         case 'X': return H_|J_|K_|M_;
    case 'Y': return B_|F_|G1|G2|C_|D_;         case 'Z': return A_|J_|K_|D_;
    case '-': return G1|G2;
    default:  return 0;
  }
}

void lcdSend() {
  // o envio leva ~2 ms: apaga o display de 7 segmentos pra o segmento aceso nao dar um pulso de brilho
  for (int d = 0; d < 2; d++) digitalWrite(DIG[d], HIGH);
  digitalWrite(LCD_CE, LOW);
  shiftOut(LCD_DAT, LCD_CLK, MSBFIRST, LCD_ADDR);
  digitalWrite(LCD_CE, HIGH);
  for (int i = 0; i < LCD_BYTES; i++) shiftOut(LCD_DAT, LCD_CLK, MSBFIRST, lcdBuf[i]);
  digitalWrite(LCD_CE, LOW);
}

// Monta a tela inteira e so manda se mudou (cada envio leva ~2 ms);
// a cada 2 s reenvia mesmo assim, caso a tela tenha piscado por mau contato.
void updateLcd() {
  Channel &c = channels[current];
  char t[9];
  int len = strlen(song);
  if (outMode || (long)(millis() - outUntil) < 0) snprintf(t, sizeof(t), "%-8s", outName);
  else if (len > 0 && (long)(millis() - lcdChannelUntil) >= 0) {
    if (len <= 8) snprintf(t, sizeof(t), "%-8s", song);
    else {                                         // corre: "MUSICA LONGA   MUSICA..."
      if (millis() - scrollAt >= SCROLL_MS) { scrollAt = millis(); scrollPos = (scrollPos + 1) % (len + 3); }
      for (int i = 0; i < 8; i++) { int k = (scrollPos + i) % (len + 3); t[i] = k < len ? song[k] : ' '; }
      t[8] = 0;
    }
  }
  else if (c.muted) snprintf(t, sizeof(t), "%-6s--", c.name);
  else              snprintf(t, sizeof(t), "%-6s%2d", c.name, toPercent(c.value));
  bool showingChannel = (long)(millis() - lcdChannelUntil) < 0 || len == 0;

  memset(lcdBuf, 0, LCD_BYTES);
  for (int n = 0; n < 8; n++) {
    uint16_t g = glyph(t[n]);
    for (int k = 0; k < 14; k++)
      if (g & LCD_ORDER[k]) lcdBit(2 + 15 * n + k);
  }
  // a barra e so do microfone: sobe na hora e desce devagar (senao pisca a cada silaba)
  int target = millis() - micAt < MIC_TIMEOUT_MS ? micLevel : 0;
  if (target >= micShown) micShown = target;
  else if (millis() - micDecayAt >= MIC_DECAY_MS) { micShown--; micDecayAt = millis(); }
  for (int i = 0; i < micShown; i++) lcdBit(LCD_BAR[i]);
  if (micShown > 0) lcdBit(LCD_EQ);
  // MONO e LOUD so enquanto a tela mostra o volume
  if (showingChannel) {
    if (c.muted) lcdBit(LCD_MONO);
    else if (toPercent(c.value) >= LOUD_PERCENT) lcdBit(LCD_LOUD);
  }
  // digito pequeno = numero do canal (1, 2, 3)
  uint8_t d = DIGITS[current + 1];
  for (int i = 0; i < 7; i++) if (d & (1 << i)) lcdBit(SMALL_SEG[i]);

  if (memcmp(lcdBuf, lcdSentBuf, LCD_BYTES) == 0 && millis() - lcdSentAt < 2000) return;
  memcpy(lcdSentBuf, lcdBuf, LCD_BYTES);
  lcdSentAt = millis();
  lcdSend();
}

// ---------------- ENCODER ----------------
// Lido por interrupcao: assim o envio da tela LCD (~2 ms) nao perde cliques.
const int8_t QDEC[16] = { 0, -1, 1, 0,  1, 0, 0, -1,  -1, 0, 0, 1,  0, 1, -1, 0 };
volatile uint8_t lastAB = 0;
volatile int encSteps = 0;
int acc = 0;

uint8_t readAB() {
  return (digitalRead(ENC_A) << 1) | digitalRead(ENC_B);
}

void encoderIsr() {
  uint8_t ab = readAB();
  encSteps += QDEC[(lastAB << 2) | ab];
  lastAB = ab;
}

unsigned long lastDetentAt = 0;

void changeVolume(int dir) {
  Channel &c = channels[current];
  c.muted = false;   // girar desmuta
  int step = millis() - lastDetentAt < ACCEL_MS ? VOLUME_STEP * ACCEL_FACTOR : VOLUME_STEP;
  lastDetentAt = millis();
  c.value = constrain(c.value + dir * step, 0, 1023);
  lcdChannelUntil = millis() + LCD_CHANNEL_MS;
}

void updateEncoder() {
  noInterrupts();
  int d = encSteps;
  encSteps = 0;
  interrupts();
  if (d == 0) return;
  if (INVERT_ENCODER) d = -d;
  acc += d;
  while (acc >= STEPS_PER_DETENT)  { acc -= STEPS_PER_DETENT; changeVolume(+1); }
  while (acc <= -STEPS_PER_DETENT) { acc += STEPS_PER_DETENT; changeVolume(-1); }
}

// ---------------- BOTOES ----------------
// Qual botao a escada esta mostrando: -1 = nenhum. So um por vez (o de menor leitura ganha).
int readButton() {
  int v = analogRead(BTN_PIN);
  for (int i = 0; i < NUM_BUTTONS; i++) if (v < BTN_LIMITS[i]) return (BTN_AT[i] == BTN_PLAY && !PLAY_ENABLED) ? -1 : BTN_AT[i];
  return -1;
}

int btnStable = -1, btnLastRead = -1;
unsigned long btnChangedAt = 0, btnDownAt = 0, lastPlayTapAt = 0;
bool longFired = false, playTapPending = false;
bool pressStartedInOutMode = false;

int lastChanTap = -1;
unsigned long lastChanTapAt = 0;
int volumeBeforeMax[NUM_CHANNELS] = { 512, 512, 512 };

void pressed(int b, unsigned long now) {
  if (b <= BTN_DC) {                       // canal: escolhe
    // 2 toques no mesmo canal: vai pra 100%; de novo: volta pro valor de antes
    if (b == lastChanTap && now - lastChanTapAt < DOUBLE_TAP_MS) {
      Channel &c = channels[b];
      c.muted = false;
      if (c.value < 1023) { volumeBeforeMax[b] = c.value; c.value = 1023; }
      else c.value = volumeBeforeMax[b];
      lastChanTap = -1;                    // o terceiro toque comeca de novo
    } else { lastChanTap = b; lastChanTapAt = now; }
    current = b;
    acc = 0;
    lcdChannelUntil = now + LCD_CHANNEL_MS;
  } else if (b == BTN_PLAY) {
    if (playTapPending && now - lastPlayTapAt < DOUBLE_TAP_MS) { playTapPending = false; Serial.println(F("K:PREV")); }
    else { playTapPending = true; lastPlayTapAt = now; }
  }
}

void held(int b, unsigned long now) {
  if (b <= BTN_DC) {                       // segurou canal = mute
    channels[b].muted = !channels[b].muted;
    lcdChannelUntil = now + LCD_CHANNEL_MS;
  } else if (b == BTN_CLOCK && !outMode) { // segurou relogio = entra no modo de troca de saida
    outMode = true;
    outActionAt = now;
    strcpy(outName, "SAIDA");
    Serial.println(F("K:OUT?"));            // o deej_mesa responde qual saida esta ligada
  } else if (b == BTN_PLAY) {              // segurou play = proxima
    playTapPending = false;
    Serial.println(F("K:NEXT"));
  }
}

void updateButtons() {
  unsigned long now = millis();
  int r = readButton();
  if (r != btnLastRead) { btnLastRead = r; btnChangedAt = now; }
  if (now - btnChangedAt >= DEBOUNCE_MS && r != btnStable) {
    // modo de troca: soltou o relogio depois de um toque curto = proxima saida
    if (btnStable == BTN_CLOCK && outMode && pressStartedInOutMode && now - btnDownAt < LONG_PRESS_MS) {
      Serial.println(F("K:OUT"));
      outActionAt = now;
    }
    btnStable = r;
    if (r >= 0) { btnDownAt = now; longFired = false; pressStartedInOutMode = outMode; pressed(r, now); }
  }
  if (btnStable >= 0 && !longFired && now - btnDownAt >= LONG_PRESS_MS) { longFired = true; held(btnStable, now); }
  // sai do modo de troca: segurou o relogio 3 s, ou 5 s sem mexer
  if (outMode && ((btnStable == BTN_CLOCK && pressStartedInOutMode && now - btnDownAt >= OUT_EXIT_HOLD_MS) ||
                  (btnStable != BTN_CLOCK && now - outActionAt >= OUT_IDLE_MS))) {
    outMode = false;
    outUntil = 0;
  }
  // um toque so no play: espera pra ver se vem o segundo
  if (playTapPending && btnStable != BTN_PLAY && now - lastPlayTapAt >= DOUBLE_TAP_MS) {
    playTapPending = false;
    Serial.println(F("K:PLAY"));
  }
}

// ---------------- BOTOES DO PAINEL DO MP3 ----------------
// KEY1 do conector do painel no A2, com a puxada interna. Leituras medidas (2026-12-08):
// M1 14, M2 19, M3 25, M4 31, M5 43, M6 59, BAND 83, TUP 111, TDN 164, AMS 527; solto 1023.
// (o KEY2 ficou de fora: com a puxada interna as leituras dele pulam e se misturam;
//  precisa de um resistor de 1k..4,7k do 5V ao A3)
const int PANEL_PIN = A2;
enum { P_M1, P_M2, P_M3, P_M4, P_M5, P_M6, P_BAND, P_TUP, P_TDN, P_AMS, NUM_PANEL };
const int PANEL_LIMITS[NUM_PANEL] = { 16, 22, 28, 37, 51, 71, 97, 137, 345, 775 };   // meio do caminho
const unsigned long REPEAT_DELAY_MS = 500, REPEAT_MS = 150;   // TUP/TDN segurado repete

int readPanel() {
  int v = analogRead(PANEL_PIN);
  for (int i = 0; i < NUM_PANEL; i++) if (v < PANEL_LIMITS[i]) return i;
  return -1;
}

int panelStable = -1, panelLastRead = -1;
unsigned long panelChangedAt = 0, panelRepeatAt = 0;

void panelPressed(int k, unsigned long now) {
  switch (k) {
    case P_M1: case P_M2: case P_M3: pressed(BTN_GE + (k - P_M1), now); break;   // escolhe o canal
    case P_M4: Serial.println(F("K:PREV")); break;
    case P_M5: Serial.println(F("K:PLAY")); break;
    case P_M6: Serial.println(F("K:NEXT")); break;
    case P_TUP: changeVolume(+1); break;
    case P_TDN: changeVolume(-1); break;
    case P_BAND:                                   // modo de troca de saida: entra, e cada toque passa pra proxima
      if (outMode) Serial.println(F("K:OUT"));
      else { outMode = true; strcpy(outName, "SAIDA"); Serial.println(F("K:OUT?")); }
      outActionAt = now;
      break;
    case P_AMS:                                    // muta o canal escolhido
      channels[current].muted = !channels[current].muted;
      lcdChannelUntil = now + LCD_CHANNEL_MS;
      break;
  }
}

void updatePanel() {
  unsigned long now = millis();
  int r = readPanel();
  if (r != panelLastRead) { panelLastRead = r; panelChangedAt = now; }
  if (now - panelChangedAt >= DEBOUNCE_MS && r != panelStable) {
    panelStable = r;
    if (r >= 0) { panelRepeatAt = now + REPEAT_DELAY_MS; panelPressed(r, now); }
  }
  if ((panelStable == P_TUP || panelStable == P_TDN) && (long)(now - panelRepeatAt) >= 0) {
    panelRepeatAt += REPEAT_MS;
    panelPressed(panelStable, now);
  }
}

// ---------------- SERIAL (deej) ----------------
void sendValues() {
  for (int i = 0; i < NUM_CHANNELS; i++) {
    if (i > 0) Serial.print('|');
    Serial.print(channels[i].muted ? 0 : channels[i].value);
  }
  Serial.println();
}

// Recebe "T:texto" (musica) e "H:HHMM" (hora) do PC. Linha maior que 64 letras e cortada.
char rx[65];
int rxLen = 0;

void readSerial() {
  while (Serial.available()) {
    char ch = Serial.read();
    if (ch == '\n') {
      rx[rxLen] = 0;
      // o PC reenvia a cada 5 s: so recomeca o texto se a musica mudou (senao nunca passava do artista)
      if (rx[0] == 'T' && rx[1] == ':' && strcmp(song, rx + 2) != 0) { strcpy(song, rx + 2); scrollPos = 0; scrollAt = millis(); }
      if (rx[0] == 'H' && rx[1] == ':' && rxLen == 6) {
        int hh = atoi(rx + 2) / 100, mm = atoi(rx + 2) % 100;
        if (hh < 24 && mm < 60) { clockMin = hh * 60 + mm; clockAt = millis(); }
      }
      if (rx[0] == 'M' && rx[1] == ':') { micLevel = constrain(atoi(rx + 2), 0, 13); micAt = millis(); }
      if (rx[0] == 'O' && rx[1] == ':') { strncpy(outName, rx + 2, 8); outName[8] = 0; outUntil = millis() + LCD_CHANNEL_MS; }
      rxLen = 0;
    } else if (ch != '\r' && rxLen < 64) rx[rxLen++] = ch;
  }
}

// ---------------- MEMORIA (EEPROM) ----------------
// O Uno reinicia toda vez que o PC abre a porta (boot, USB caindo, reconexao):
// sem isto os volumes voltavam pra 50% a cada vez. Grava 2 s depois da ultima mudanca.
const uint8_t EEPROM_MAGIC = 0xA8;   // troque se mudar o formato abaixo
const unsigned long SAVE_DELAY_MS = 2000;
struct Saved { int value; bool muted; };

void loadVolumes() {
  if (EEPROM.read(0) != EEPROM_MAGIC) return;   // nunca gravou: fica com os valores do codigo
  for (int i = 0; i < NUM_CHANNELS; i++) {
    Saved sv;
    EEPROM.get(1 + i * sizeof(Saved), sv);
    channels[i].value = constrain(sv.value, 0, 1023);
    channels[i].muted = sv.muted;
  }
}

void saveVolumes() {   // EEPROM.put so regrava os bytes que mudaram
  for (int i = 0; i < NUM_CHANNELS; i++) {
    Saved sv = { channels[i].value, channels[i].muted };
    EEPROM.put(1 + i * sizeof(Saved), sv);
  }
  EEPROM.update(0, EEPROM_MAGIC);
}

// ---------------- PROGRAMA ----------------
unsigned long lastCheck = 0, lastSend = 0, changedAt = 0;
long lastSum = -1, savedSum = -1;

void setup() {
  Serial.begin(BAUD);

  pinMode(ENC_A, INPUT_PULLUP);
  pinMode(ENC_B, INPUT_PULLUP);
  for (int s = 0; s < 7; s++) { pinMode(SEG[s], OUTPUT); digitalWrite(SEG[s], LOW); }
  for (int d = 0; d < 2; d++) { pinMode(DIG[d], OUTPUT); digitalWrite(DIG[d], HIGH); }
  pinMode(PANEL_PIN, INPUT_PULLUP);
  pinMode(BTN_PIN, INPUT_PULLUP);  // puxada externa de 600 ohm + interna: fio solto le "nenhum botao", nao lixo

  loadVolumes();

  pinMode(LCD_CE, OUTPUT); pinMode(LCD_CLK, OUTPUT); pinMode(LCD_DAT, OUTPUT);
  digitalWrite(LCD_CE, LOW); digitalWrite(LCD_CLK, LOW);
  pinMode(BACKLIGHT_PIN, OUTPUT);

  lastAB = readAB();
  attachInterrupt(digitalPinToInterrupt(ENC_A), encoderIsr, CHANGE);
  attachInterrupt(digitalPinToInterrupt(ENC_B), encoderIsr, CHANGE);
  lcdChannelUntil = millis() + LCD_CHANNEL_MS;
}

void loop() {
  updateEncoder();
  updateButtons();
  updatePanel();
  readSerial();
  updateShown();
  refreshDisplay();
  updateLcd();

  if (millis() - lastCheck >= SEND_INTERVAL_MS) {
    lastCheck = millis();
    // "assinatura" dos valores: muda sempre que algum volume ou mudo muda
    long sum = 0;
    for (int i = 0; i < NUM_CHANNELS; i++) sum = sum * 31 + (channels[i].muted ? -1 : channels[i].value);
    if (savedSum == -1) savedSum = sum;   // valores recem-lidos da EEPROM: nada pra gravar
    if (sum != lastSum) changedAt = millis();
    if (sum != savedSum && millis() - changedAt >= SAVE_DELAY_MS) { saveVolumes(); savedSum = sum; }
    if (sum != lastSum || millis() - lastSend >= KEEPALIVE_MS) {
      lastSum = sum;
      lastSend = millis();
      sendValues();
    }
  }
}
