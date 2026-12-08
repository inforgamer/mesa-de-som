# =====================================================================
#  MESA: substitui o deej
#
#  Le a mesa pela USB ("v0|v1|v2|v3", 0..1023) e aplica:
#    0 = volume geral do Windows (a ponte_voicemeeter.ps1 copia pro Voicemeeter)
#    1 = spotify.exe   2 = discord.exe   3 = microfone padrao
#  E manda pra mesa o nome da musica do Spotify ("T:ARTISTA - MUSICA"), pra tela LCD.
#  Se a USB cair ou a mesa nao estiver ligada, fica tentando de novo sozinho.
#
#  Rodar:  powershell -ExecutionPolicy Bypass -File mesa.ps1
# =====================================================================

$COM   = 'COM6'
$BAUD  = 115200
$APPS  = @{ 1 = 'spotify'; 2 = 'discord' }   # nome do processo, sem .exe

Add-Type -TypeDefinition @"
using System;
using System.Diagnostics;
using System.Runtime.InteropServices;

[ComImport, Guid("5CDF2C82-841E-4546-9722-0CF74078229A"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
public interface IAudioEndpointVolume {
  int RegisterControlChangeNotify(IntPtr p); int UnregisterControlChangeNotify(IntPtr p);
  int GetChannelCount(out uint c);
  int SetMasterVolumeLevel(float l, ref Guid g); int SetMasterVolumeLevelScalar(float l, ref Guid g);
  int GetMasterVolumeLevel(out float l); int GetMasterVolumeLevelScalar(out float l);
}
[ComImport, Guid("D666063F-1587-4E43-81F1-B948E807363F"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
public interface IMMDevice {
  int Activate(ref Guid id, int ctx, IntPtr p, [MarshalAs(UnmanagedType.IUnknown)] out object o);
}
[ComImport, Guid("0BD7A1BE-7A1A-44DB-8397-CC5392387B5E"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
public interface IMMDeviceCollection {
  int GetCount(out uint n); int Item(uint i, out IMMDevice d);
}
[ComImport, Guid("A95664D2-9614-4F35-A746-DE8DB63617E6"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
public interface IMMDeviceEnumerator {
  int EnumAudioEndpoints(int flow, int state, out IMMDeviceCollection c);
  int GetDefaultAudioEndpoint(int flow, int role, out IMMDevice d);
}
[ComImport, Guid("BCDE0395-E52F-467C-8E3D-C4579291692E")] public class MMDeviceEnumerator {}

[ComImport, Guid("77AA99A0-1BD6-484F-8BC7-2C654C9A9B6F"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
public interface IAudioSessionManager2 {
  int GetAudioSessionControl(IntPtr g, int f, out IntPtr c); int GetSimpleAudioVolume(IntPtr g, int f, out IntPtr v);
  int GetSessionEnumerator(out IAudioSessionEnumerator e);
}
[ComImport, Guid("E2F5BB11-0570-40CA-ACDD-3AA01277DEE8"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
public interface IAudioSessionEnumerator {
  int GetCount(out int n); int GetSession(int i, out IAudioSessionControl2 s);
}
[ComImport, Guid("BFB7FF88-7239-4FC9-8FA2-07C950BE9C6D"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
public interface IAudioSessionControl2 {
  int GetState(out int s); int GetDisplayName(out IntPtr n); int SetDisplayName(string n, ref Guid g);
  int GetIconPath(out IntPtr p); int SetIconPath(string p, ref Guid g);
  int GetGroupingParam(out Guid g); int SetGroupingParam(ref Guid g, ref Guid c);
  int RegisterAudioSessionNotification(IntPtr n); int UnregisterAudioSessionNotification(IntPtr n);
  int GetSessionIdentifier(out IntPtr s); int GetSessionInstanceIdentifier(out IntPtr s);
  int GetProcessId(out uint pid);
}
[ComImport, Guid("87CE5498-68D6-44E5-9215-6DA47EF883D8"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
public interface ISimpleAudioVolume {
  int SetMasterVolume(float v, ref Guid g); int GetMasterVolume(out float v);
}

public static class Mesa {
  static Guid nada = Guid.Empty;

  // flow 0 = saida, 1 = entrada (microfone). Pega a padrao de novo a cada vez: ela pode mudar.
  public static void Padrao(int flow, float v) {
    var en = (IMMDeviceEnumerator)new MMDeviceEnumerator();
    IMMDevice dev; en.GetDefaultAudioEndpoint(flow, 1, out dev);
    Guid iid = typeof(IAudioEndpointVolume).GUID; object o;
    dev.Activate(ref iid, 23, IntPtr.Zero, out o);
    ((IAudioEndpointVolume)o).SetMasterVolumeLevelScalar(v, ref nada);
    Marshal.ReleaseComObject(o); Marshal.ReleaseComObject(dev); Marshal.ReleaseComObject(en);
  }

  // Volume de um programa em TODAS as saidas ativas (o Discord pode usar outra saida). Devolve quantas sessoes achou.
  public static int Programa(string nome, float v) {
    int achou = 0;
    var en = (IMMDeviceEnumerator)new MMDeviceEnumerator();
    IMMDeviceCollection col; en.EnumAudioEndpoints(0, 1, out col);
    uint nd; col.GetCount(out nd);
    for (uint d = 0; d < nd; d++) {
      IMMDevice dev; col.Item(d, out dev);
      Guid iid = typeof(IAudioSessionManager2).GUID; object o;
      dev.Activate(ref iid, 23, IntPtr.Zero, out o);
      var mgr = (IAudioSessionManager2)o;
      IAudioSessionEnumerator se; mgr.GetSessionEnumerator(out se);
      int ns; se.GetCount(out ns);
      for (int i = 0; i < ns; i++) {
        IAudioSessionControl2 s; se.GetSession(i, out s);
        uint pid; s.GetProcessId(out pid);
        string p = "";
        try { p = Process.GetProcessById((int)pid).ProcessName; } catch {}
        if (string.Equals(p, nome, StringComparison.OrdinalIgnoreCase)) {
          ((ISimpleAudioVolume)s).SetMasterVolume(v, ref nada);
          achou++;
        }
        Marshal.ReleaseComObject(s);
      }
      Marshal.ReleaseComObject(se); Marshal.ReleaseComObject(mgr); Marshal.ReleaseComObject(dev);
    }
    Marshal.ReleaseComObject(col); Marshal.ReleaseComObject(en);
    return achou;
  }
}
"@

# "Artista - Música Ção" -> "ARTISTA - MUSICA CAO" (a tela so tem A-Z, 0-9 e -)
function Limpar-Texto([string]$t) {
  $t = $t.Normalize([Text.NormalizationForm]::FormD)
  $t = -join ($t.ToCharArray() | Where-Object { [Globalization.CharUnicodeInfo]::GetUnicodeCategory($_) -ne 'NonSpacingMark' })
  $t = $t -replace "['’``]", ''   # Can't -> CANT
  $t = ($t.ToUpper() -replace '[^A-Z0-9 \-]', ' ') -replace '\s+', ' '
  $t.Trim()
}
if ((Limpar-Texto "Pitty - Máscara (ao vivo)") -ne 'PITTY - MASCARA AO VIVO' -or (Limpar-Texto "Can't") -ne 'CANT') { throw 'Limpar-Texto errado' }

# Titulo da janela do Spotify = "Artista - Musica" quando toca; "Spotify ..." quando pausado
function Musica-Atual {
  $j = Get-Process spotify -ErrorAction SilentlyContinue | Where-Object { $_.MainWindowTitle -like '* - *' } | Select-Object -First 1
  if ($j) { Limpar-Texto $j.MainWindowTitle } else { '' }
}

function Aplicar([int]$canal, [float]$v) {
  try {
    switch ($canal) {
      0 { [Mesa]::Padrao(0, $v) }
      3 { [Mesa]::Padrao(1, $v) }
      default { [void][Mesa]::Programa($APPS[$canal], $v) }
    }
  } catch { }   # saida trocando ou programa fechando: aplica de novo na proxima
}

Write-Host "Mesa: lendo $COM (Ctrl+C para sair)"
$porta = $null
$valores = @{}
$musica = $null
$ultimaMusica = [datetime]::MinValue
$ultimoReforco = [datetime]::MinValue

while ($true) {
  try {
    if (-not $porta -or -not $porta.IsOpen) {
      $porta = New-Object System.IO.Ports.SerialPort $COM, $BAUD
      $porta.ReadTimeout = 500
      $porta.NewLine = "`n"
      $porta.Open()
      $musica = $null          # manda a musica de novo pra mesa recem-ligada
      Write-Host "Conectado em $COM"
    }

    $linha = $porta.ReadLine()
    # a mesa manda 50 linhas/s; se o PC ficou pra tras, pula as velhas e usa so a mais nova (senao o volume atrasa)
    while ($porta.BytesToRead -gt 0) { $linha = $porta.ReadLine() }
    $linha = $linha.Trim()
    $partes = $linha -split '\|'
    if ($partes.Count -eq 4) {
      for ($c = 0; $c -lt 4; $c++) {
        $v = [math]::Round([int]$partes[$c] / 1023, 2)
        if ($valores[$c] -ne $v) { $valores[$c] = $v; Aplicar $c $v }
      }
    }

    # programa aberto depois (Spotify/Discord) nasce com o volume dele: reforca a cada 2 s
    if (((Get-Date) - $ultimoReforco).TotalSeconds -ge 2) {
      $ultimoReforco = Get-Date
      foreach ($c in $APPS.Keys) { if ($null -ne $valores[$c]) { Aplicar $c $valores[$c] } }
    }

    if (((Get-Date) - $ultimaMusica).TotalSeconds -ge 1) {
      $ultimaMusica = Get-Date
      $m = Musica-Atual
      if ($m -ne $musica) { $musica = $m; $porta.WriteLine("T:$m"); Write-Host "Musica: $m" }
    }
  } catch {
    if ($_.Exception -is [TimeoutException] -or $_.Exception.InnerException -is [TimeoutException]) { continue }
    # mesa desligada ou USB caiu: fecha e tenta de novo
    Write-Host "Sem conexao: $($_.Exception.Message)"
    if ($porta) { try { $porta.Close() } catch { } }
    $porta = $null
    Start-Sleep 2
  }
}
