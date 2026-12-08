@echo off
rem Liga a Mesa de Som: mesa.ps1 (no lugar do deej) + ponte do Voicemeeter (sem abrir duas vezes)
cd /d "%~dp0"
powershell -NoProfile -Command "if (-not (Get-CimInstance Win32_Process -Filter \"Name='powershell.exe'\" | Where-Object { $_.ProcessId -ne $PID -and $_.CommandLine -like '*-File mesa.ps1*' })) { Start-Process powershell -WindowStyle Hidden -WorkingDirectory '%~dp0' -ArgumentList '-NoProfile -ExecutionPolicy Bypass -File mesa.ps1' }"
powershell -NoProfile -Command "if (-not (Get-CimInstance Win32_Process -Filter \"Name='powershell.exe'\" | Where-Object { $_.ProcessId -ne $PID -and $_.CommandLine -like '*ponte_voicemeeter*' })) { Start-Process powershell -WindowStyle Hidden -WorkingDirectory '%~dp0' -ArgumentList '-NoProfile -ExecutionPolicy Bypass -File ponte_voicemeeter.ps1' }"
