# Mantem o deej_mesa ligado: se ele fechar com erro (vigia de travamento, crash, Windows fechou), liga de novo.
# Fechado pelo menu Quit da bandeja (codigo 0), para.
Set-Location $PSScriptRoot
while (Test-Path .\deej_mesa.exe) {
  $p = Start-Process .\deej_mesa.exe -PassThru -Wait
  if ($p.ExitCode -eq 0) { break }
  Start-Sleep 3
}
