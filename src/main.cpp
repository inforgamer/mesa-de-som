// =====================================================================
//  MESA DE SOM CASEIRA v3 - Arduino Uno + deej
//
//  1 encoder (rodinha de mouse) + 4 botoes de canal + display de 2 digitos
//
//  APERTA um botao ... escolhe o canal (o display mostra o nome por 1 s)
//  SEGURA o botao .... muta / desmuta aquele canal (display mostra "--")
//  GIRA .............. muda o volume do canal escolhido (display mostra 00..99)
//
//  Manda os valores pela USB no formato do deej:  512|512|512|1023
//  (a versao do ESP8266 com 1 botao e LED RGB esta em versoes/)
// =====================================================================
#include <Arduino.h>

// ---------------- AJUSTES ----------------
const long BAUD = 115200;               // igual ao baud_rate do config.yaml
const int  STEPS_PER_DETENT = 2;        // medido: rodinha do mouse da 2 passos por clique
const int  VOLUME_STEP = 41;            // quanto cada clique muda (41 = ~4%)
const bool INVERT_ENCODER = true;       // medido: girar pra direita dava passos negativos
const unsigned long SEND_INTERVAL_MS = 20;     // checa mudancas a cada 20 ms
const unsigned long KEEPALIVE_MS = 20;         // o deej para de ler se a USB fica sem dados: manda sempre (o LED TX pisca, tampe com fita)
const unsigned long DEBOUNCE_MS = 30;
const unsigned long LONG_PRESS_MS = 600;   // tempo segurando pra mutar
const unsigned long LABEL_MS = 1000;       // quanto tempo o nome do canal fica no display

// ---------------- PINOS ----------------
const int ENC_A = 2;     // ponta do encoder (o GND continua na mesma perna de antes)
const int ENC_B = 3;
// segmentos a..g, cada um com resistor de 300 ohm (os 2 digitos usam os mesmos 7 fios)
const int SEG[7] = { 5, 6, 7, 8, 9, 10, 11 };
// perna COMUM (catodo) de cada digito: LOW = digito ligado
const int DIG[2] = { A4, A5 };   // A4 = digito da esquerda, A5 = da direita

// ---------------- CANAIS ----------------
// A ordem aqui = a ordem do slider_mapping no config.yaml
// Letras do display: bit0 = segmento a ... bit6 = segmento g
struct Channel {
  int btn;            // pino do botao (botao -> pino e GND)
  uint8_t label[2];   // nome no display
  int value;          // 0..1023
  bool muted;
};

Channel channels[] = {
  { 12, { 0x7D, 0x79 },  512, false },   // 0 Geral   "GE"  (G com o tracinho do meio, igual a um 6) (o furo 4 do Uno nao fazia contato)
  { A0, { 0x6D, 0x73 },  512, false },   // 1 Spotify "SP"
  { A3, { 0x5E, 0x58 },  512, false },   // 2 Discord "dc"  (o furo A1 do Uno nao fazia contato)
  { A2, { 0x30, 0x54 }, 1023, false },   // 3 Mic     "In"  (comeca no 100%)
};
const int NUM_CHANNELS = sizeof(channels) / sizeof(channels[0]);
int current = 0;

// ---------------- DISPLAY ----------------
const uint8_t DIGITS[10] = { 0x3F, 0x06, 0x5B, 0x4F, 0x66, 0x6D, 0x7D, 0x07, 0x7F, 0x6F };
const uint8_t DASH = 0x40;
uint8_t shown[2] = { 0, 0 };
unsigned long labelUntil = 0;

// 0..1023 -> 0..99 (o display so tem 2 digitos)
int toPercent(int v) { return (long)v * 99 / 1023; }

void updateShown() {
  Channel &c = channels[current];
  if ((long)(labelUntil - millis()) > 0) { shown[0] = c.label[0]; shown[1] = c.label[1]; }
  else if (c.muted)                      { shown[0] = DASH;       shown[1] = DASH; }
  else { int p = toPercent(c.value);       shown[0] = DIGITS[p / 10]; shown[1] = DIGITS[p % 10]; }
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
}

// ---------------- ENCODER ----------------
const int8_t QDEC[16] = { 0, -1, 1, 0,  1, 0, 0, -1,  -1, 0, 0, 1,  0, 1, -1, 0 };
uint8_t lastAB = 0;
int acc = 0;

uint8_t readAB() {
  return (digitalRead(ENC_A) << 1) | digitalRead(ENC_B);
}

void changeVolume(int dir) {
  Channel &c = channels[current];
  c.muted = false;   // girar desmuta
  c.value = constrain(c.value + dir * VOLUME_STEP, 0, 1023);
  labelUntil = 0;    // mostra o volume na hora
}

void updateEncoder() {
  uint8_t ab = readAB();
  if (ab == lastAB) return;
  int d = QDEC[(lastAB << 2) | ab];
  lastAB = ab;
  if (INVERT_ENCODER) d = -d;
  acc += d;
  if (acc >= STEPS_PER_DETENT) {
    acc -= STEPS_PER_DETENT;
    changeVolume(+1);
  } else if (acc <= -STEPS_PER_DETENT) {
    acc += STEPS_PER_DETENT;
    changeVolume(-1);
  }
}

// ---------------- BOTOES ----------------
bool btnStable[NUM_CHANNELS], btnLastRead[NUM_CHANNELS], longFired[NUM_CHANNELS];
unsigned long btnChangedAt[NUM_CHANNELS], btnDownAt[NUM_CHANNELS];

void updateButtons() {
  unsigned long now = millis();
  for (int i = 0; i < NUM_CHANNELS; i++) {
    bool r = digitalRead(channels[i].btn);
    if (r != btnLastRead[i]) { btnLastRead[i] = r; btnChangedAt[i] = now; }
    if (now - btnChangedAt[i] >= DEBOUNCE_MS && r != btnStable[i]) {
      btnStable[i] = r;
      if (btnStable[i] == LOW) {               // apertou: escolhe o canal
        btnDownAt[i] = now;
        longFired[i] = false;
        current = i;
        acc = 0;
        labelUntil = now + LABEL_MS;
      }
    }
    if (btnStable[i] == LOW && !longFired[i] && now - btnDownAt[i] >= LONG_PRESS_MS) {
      longFired[i] = true;                     // segurou = mute
      channels[i].muted = !channels[i].muted;
      labelUntil = 0;
    }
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

// ---------------- PROGRAMA ----------------
unsigned long lastCheck = 0, lastSend = 0;
long lastSum = -1;

void setup() {
  Serial.begin(BAUD);

  pinMode(ENC_A, INPUT_PULLUP);
  pinMode(ENC_B, INPUT_PULLUP);
  for (int s = 0; s < 7; s++) { pinMode(SEG[s], OUTPUT); digitalWrite(SEG[s], LOW); }
  for (int d = 0; d < 2; d++) { pinMode(DIG[d], OUTPUT); digitalWrite(DIG[d], HIGH); }
  for (int i = 0; i < NUM_CHANNELS; i++) {
    pinMode(channels[i].btn, INPUT_PULLUP);
    btnStable[i] = btnLastRead[i] = HIGH;
  }

  lastAB = readAB();
  labelUntil = millis() + LABEL_MS;   // ao ligar mostra "GE"
}

void loop() {
  updateEncoder();
  updateButtons();
  updateShown();
  refreshDisplay();

  if (millis() - lastCheck >= SEND_INTERVAL_MS) {
    lastCheck = millis();
    // "assinatura" dos valores: muda sempre que algum volume ou mudo muda
    long sum = 0;
    for (int i = 0; i < NUM_CHANNELS; i++) sum = sum * 31 + (channels[i].muted ? -1 : channels[i].value);
    if (sum != lastSum || millis() - lastSend >= KEEPALIVE_MS) {
      lastSum = sum;
      lastSend = millis();
      sendValues();
    }
  }
}
