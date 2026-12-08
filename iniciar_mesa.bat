@echo off
rem Liga a Mesa de Som: deej + ponte do Voicemeeter (sem abrir duas vezes)
cd /d "%~dp0"
tasklist | "%SystemRoot%\System32\find.exe" /i "deej.exe" >nul || start "" deej.exe
powershell -NoProfile -Command "if (-not (Get-CimInstance Win32_Process -Filter \"Name='powershell.exe'\" | Where-Object { $_.ProcessId -ne $PID -and $_.CommandLine -like '*ponte_voicemeeter*' })) { Start-Process powershell -WindowStyle Hidden -WorkingDirectory '%~dp0' -ArgumentList '-NoProfile -ExecutionPolicy Bypass -File ponte_voicemeeter.ps1' }"
