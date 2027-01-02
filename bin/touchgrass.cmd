@echo off
rem Starts touchgrass for an AI tool's plugin, and installs it first when it is missing (Windows).
rem macOS and Linux use the file without an ending. Only the program itself may write to stdout:
rem the AI tool reads it.
setlocal DisableDelayedExpansion
for %%I in ("%~dp0..") do set "root=%%~fI"
if not defined LOCALAPPDATA set "LOCALAPPDATA=%USERPROFILE%\AppData\Local"
set "own=%LOCALAPPDATA%\Programs\touchgrass\touchgrass.exe"
if defined TOUCHGRASS_BIN set "own=%TOUCHGRASS_BIN%\touchgrass.exe"

rem Codex starts this inside the plugin's folder, which is no place to look for the user's data.
if /i "%CD%"=="%root%" cd /d "%USERPROFILE%"

set "exe="
for %%I in (touchgrass.exe) do set "exe=%%~$PATH:I"
if not defined exe set "exe=%own%"
if not exist "%exe%" (
  echo touchgrass is not on this computer yet. Installing it, once. 1>&2
  powershell -NoProfile -ExecutionPolicy Bypass -File "%root%\bin\install-once.ps1" "%exe%" <nul 1>&2
)
if not exist "%exe%" (
  echo touchgrass could not be installed. Steps by hand: https://github.com/Rajarshi44/touchgrass#readme 1>&2
  exit /b 1
)
"%exe%" %*
