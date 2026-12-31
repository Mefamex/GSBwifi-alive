@echo off
rem Double-click this file. The console window stays open while the program runs.
"%SystemRoot%\System32\chcp.com" 65001 >nul
title GSBWIFI Alive
pushd "%~dp0" || exit /b 1

echo GSBWIFI Alive
echo.

if not exist "%~dp0gsbwifi-alive.exe" (
  echo gsbwifi-alive.exe bulunamadi.
  echo Arsivi eksiksiz cikardiginizdan emin olun: .cmd ve .exe ayni klasorde olmali.
  echo.
  pause
  exit /b 1
)

"%~dp0gsbwifi-alive.exe"
if errorlevel 1 (
  echo.
  echo Bir sorun oldu; yukaridaki mesaji okuyun.
)

echo.
echo Bu pencereyi kapatabilirsiniz.
pause
