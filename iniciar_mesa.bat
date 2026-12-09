@echo off
rem Liga a Mesa de Som: deej_mesa.exe (deej com a musica na tela, via manter_deej.ps1) + ponte do Voicemeeter (sem abrir duas vezes)
cd /d "%~dp0"
rem deej_mesa pelo manter_deej.ps1 (religa se travar ou cair); nao abre se ja tiver um rodando
tasklist | "%SystemRoot%\System32\find.exe" /i "deej_mesa.exe" >nul || powershell -NoProfile -Command "Start-Process powershell -WindowStyle Hidden -WorkingDirectory '%~dp0' -ArgumentList '-NoProfile -ExecutionPolicy Bypass -File manter_deej.ps1'"
powershell -NoProfile -Command "if (-not (Get-CimInstance Win32_Process -Filter \"Name='powershell.exe'\" | Where-Object { $_.ProcessId -ne $PID -and $_.CommandLine -like '*ponte_voicemeeter*' })) { Start-Process powershell -WindowStyle Hidden -WorkingDirectory '%~dp0' -ArgumentList '-NoProfile -ExecutionPolicy Bypass -File ponte_voicemeeter.ps1' }"
