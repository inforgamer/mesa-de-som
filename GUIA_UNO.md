# Migração para o Arduino Uno (só o encoder, igual ao ESP)

## Precisa de
- Arduino Uno + cabo USB **A-B** (o "de impressora", veio no kit)
- Encoder (a rodinha do mouse) na protoboard, como está hoje
- 3 jumpers macho-macho

## Ligação
Os jumpers saem das **mesmas pernas** do encoder de hoje. Só muda a ponta que vai na placa:

| Perna do encoder (hoje)    | Tirar do ESP | Ligar no Uno |
|----------------------------|--------------|--------------|
| perna que está no **GND**  | G / GND      | **GND**      |
| perna que está no **D1**   | D1           | **2**        |
| perna que está no **D2**   | D2           | **3**        |

- Não precisa de resistor: o código liga o pull-up interno do Uno.
- O ESP pode ficar na protoboard, mas desconecte o USB dele.

## Gravar
1. Feche o deej (ícone perto do relógio > Quit). Ele ocupa a porta.
2. Ligue o Uno no USB.
3. No VS Code, o projeto já está com o Uno como padrão (`default_envs = uno`).
   Clique na setinha → (Upload) na barra azul de baixo.
4. Deve terminar com `SUCCESS`.

## Ligar no deej
1. Veja a porta do Uno: Gerenciador de Dispositivos > Portas (COM e LPT).
   Aparece como "Arduino Uno (COMx)" ou "USB-SERIAL CH340 (COMx)".
2. No `config.yaml`, troque `com_port: COM7` pela porta do Uno.
3. Abra o atalho "Mesa de Som".

Gire a rodinha: o fader do Voicemeeter Input deve andar igual antes.

## Se der errado
- Volume anda ao contrário: trocar os jumpers do **2** e do **3**.
- Upload falha com `not in sync`: escolher a porta certa ou apertar o botão RESET do Uno logo ao clicar em Upload.
- O Uno reinicia toda vez que o deej abre a porta. É normal: os volumes começam em 50%.

## Voltar para o ESP
Na barra azul do PlatformIO, troque o ambiente para `env:nodemcuv2` e grave.
O mesmo `src/main.cpp` serve para as duas placas.
