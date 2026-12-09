# =====================================================================
#  PONTE: volume do Windows -> Voicemeeter
#
#  O deej (canal "master") muda o volume da saida padrao do Windows,
#  que aqui e o "Voicemeeter Input". O Voicemeeter ignora esse volume,
#  entao esta ponte copia o volume (e o mudo) para o fader do Voicemeeter.
#  Bonus: as teclas de volume do teclado tambem passam a funcionar.
#
#  Rodar:  powershell -ExecutionPolicy Bypass -File ponte_voicemeeter.ps1
# =====================================================================

# Banana: Strip[0..2] = entradas fisicas, Strip[3] = "Voicemeeter Input", Strip[4] = AUX
$ALVO = 'Strip[3]'
$DLL  = 'C:\Program Files (x86)\VB\Voicemeeter\VoicemeeterRemote64.dll'

Add-Type -TypeDefinition @"
using System;
using System.Runtime.InteropServices;

[ComImport, Guid("5CDF2C82-841E-4546-9722-0CF74078229A"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
public interface IAudioEndpointVolume {
  int RegisterControlChangeNotify(IntPtr p); int UnregisterControlChangeNotify(IntPtr p);
  int GetChannelCount(out uint c);
  int SetMasterVolumeLevel(float l, ref Guid g); int SetMasterVolumeLevelScalar(float l, ref Guid g);
  int GetMasterVolumeLevel(out float l); int GetMasterVolumeLevelScalar(out float l);
  int SetChannelVolumeLevel(uint n, float l, ref Guid g); int SetChannelVolumeLevelScalar(uint n, float l, ref Guid g);
  int GetChannelVolumeLevel(uint n, out float l); int GetChannelVolumeLevelScalar(uint n, out float l);
  int SetMute(bool m, ref Guid g); int GetMute(out bool m);
}
[ComImport, Guid("D666063F-1587-4E43-81F1-B948E807363F"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
public interface IMMDevice {
  int Activate(ref Guid id, int ctx, IntPtr p, [MarshalAs(UnmanagedType.IUnknown)] out object o);
}
[ComImport, Guid("A95664D2-9614-4F35-A746-DE8DB63617E6"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
public interface IMMDeviceEnumerator {
  int EnumAudioEndpoints(int f, int m, out IntPtr c);
  int GetDefaultAudioEndpoint(int flow, int role, out IMMDevice d);
}
[ComImport, Guid("BCDE0395-E52F-467C-8E3D-C4579291692E")] public class MMDeviceEnumerator {}

public static class Ponte {
  [DllImport(@"$DLL", CharSet = CharSet.Ansi)] public static extern int VBVMR_Login();
  [DllImport(@"$DLL", CharSet = CharSet.Ansi)] public static extern int VBVMR_Logout();
  [DllImport(@"$DLL", CharSet = CharSet.Ansi)] public static extern int VBVMR_SetParameterFloat(string nome, float valor);

  // Le volume (0..1) e mudo da saida padrao do Windows. Pega de novo a cada vez
  // porque a saida padrao pode mudar (o log do deej mostrou isso acontecendo).
  public static float Ler(out bool mudo) {
    var en = (IMMDeviceEnumerator)new MMDeviceEnumerator();
    IMMDevice dev; en.GetDefaultAudioEndpoint(0, 1, out dev);
    Guid iid = typeof(IAudioEndpointVolume).GUID; object o;
    dev.Activate(ref iid, 23, IntPtr.Zero, out o);
    var vol = (IAudioEndpointVolume)o;
    float s; vol.GetMasterVolumeLevelScalar(out s); vol.GetMute(out mudo);
    Marshal.ReleaseComObject(vol); Marshal.ReleaseComObject(dev); Marshal.ReleaseComObject(en);
    return s;
  }
}
"@

# 0..1 -> dB do fader em degraus iguais: 0% = -60 dB (fundo), 100% = +12 dB (o maximo do fader).
# Acima de 0 dB pode estourar; foi pedido assim para ter volume extra.
# (a conta "de ouvido", 20*log10, dava pulos enormes perto do fundo: -23, -30, -60)
function Converter-ParaDb([float]$s) { -60 + 72 * $s }

# Auto-checagem da conversao
if ((Converter-ParaDb 1) -ne 12 -or (Converter-ParaDb 0) -ne -60 -or [math]::Round((Converter-ParaDb 0.5), 1) -ne -24) { throw 'conversao de dB errada' }

# No boot a ponte abre antes do Voicemeeter: se conectar cedo demais, fica surda. Espera ele abrir.
# Se mesmo assim a conexao sair ruim (ou o Voicemeeter for fechado e aberto de novo), o laco abaixo reconecta.
while (-not (Get-Process voicemeeterpro, voicemeeter, voicemeeter8, voicemeeter8x64 -ErrorAction SilentlyContinue)) { Start-Sleep 2 }
Start-Sleep 5

$r = [Ponte]::VBVMR_Login()
if ($r -lt 0) { throw "Nao consegui falar com o Voicemeeter (VBVMR_Login = $r)" }
Write-Host "Ponte ligada: volume do Windows -> $ALVO.Gain  (Ctrl+C para sair)"

$ultimo = $null
$falhas = 0
try {
  while ($true) {
    try {
      $mudo = $false
      $s = [Ponte]::Ler([ref]$mudo)
      $estado = "$([math]::Round($s, 3))|$mudo"
      if ($estado -ne $ultimo) {
        $db = Converter-ParaDb $s
        $ok = [Ponte]::VBVMR_SetParameterFloat("$ALVO.Gain", $db)
        [void][Ponte]::VBVMR_SetParameterFloat("$ALVO.Mute", [float][int]$mudo)
        Write-Host ("{0:N0}% -> {1:N1} dB{2}" -f ($s * 100), $db, $(if ($mudo) { ' (mudo)' } else { '' }))
        # so marca como enviado se o Voicemeeter aceitou (ao ligar o PC ele pode abrir depois da ponte)
        if ($ok -eq 0) { $ultimo = $estado; $falhas = 0 }
        else {
          # 5 falhas seguidas = conexao ruim (2026-12-09: ficou assim das 13:24 as 15:57): conecta de novo
          $falhas++
          if ($falhas -ge 5) {
            [void][Ponte]::VBVMR_Logout(); Start-Sleep 2
            Write-Host "Reconectando no Voicemeeter (VBVMR_Login = $([Ponte]::VBVMR_Login()))"
            $falhas = 0
          }
          Start-Sleep -Milliseconds 1000
        }
      }
    } catch { Start-Sleep -Milliseconds 500 }   # saida padrao trocando: tenta de novo
    Start-Sleep -Milliseconds 50
  }
} finally { [void][Ponte]::VBVMR_Logout() }
