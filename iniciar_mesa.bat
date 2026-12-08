@echo off
rem Liga a Mesa de Som: deej_mesa.exe (deej com a musica na tela) + ponte do Voicemeeter (sem abrir duas vezes)
cd /d "%~dp0"
tasklist | "%SystemRoot%\System32\find.exe" /i "deej_mesa.exe" >nul || start "" deej_mesa.exe
powershell -NoProfile -Command "if (-not (Get-CimInstance Win32_Process -Filter \"Name='powershell.exe'\" | Where-Object { $_.ProcessId -ne $PID -and $_.CommandLine -like '*ponte_voicemeeter*' })) { Start-Process powershell -WindowStyle Hidden -WorkingDirectory '%~dp0' -ArgumentList '-NoProfile -ExecutionPolicy Bypass -File ponte_voicemeeter.ps1' }"
