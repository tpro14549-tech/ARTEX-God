@echo off
chcp 65001 >nul 2>&1
setlocal enabledelayedexpansion
cd /d "%~dp0"

set "BIN=artex.exe"
if not exist "%BIN%" (
	echo [artex] executable not found: %BIN% 1>&2
	echo [artex] run "npm run build" first. 1>&2
	exit /b 1
)

if defined ARTEX_PG_DSN goto config_ok
if defined ARTEX_CONFIG goto config_ok
if exist config.json goto config_ok
echo [artex] database config not found (no config.json and ARTEX_PG_DSN is unset). 1>&2
echo   Create one:  copy config.example.json config.json  ^(then edit the database section^) 1>&2
echo   Or set:      set ARTEX_PG_DSN=postgres://user:pass@127.0.0.1:5432/artex?sslmode=disable 1>&2
exit /b 1
:config_ok

set "RESTART_CODE=75"
set "STARTUP_ERROR_CODE=78"
set "MAX_DELAY=60"
set /a delay=1

:loop
"%BIN%" %*
set "code=!ERRORLEVEL!"

if "!code!"=="0" (
	echo [artex] exited normally
	exit /b 0
)

if "!code!"=="%RESTART_CODE%" (
	echo [artex] restart requested ^(applying new version^)...
	set /a delay=1
	goto loop
)

if "!code!"=="%STARTUP_ERROR_CODE%" (
	echo [artex] startup failed ^(database/config/port^). Fix the error above, then run "npm run start" again. 1>&2
	exit /b 1
)

echo [artex] exited unexpectedly ^(code=!code!^), restarting in !delay!s 1>&2
set /a pings=!delay!+1
ping -n !pings! 127.0.0.1 >nul 2>&1
set /a delay=!delay!*2
if !delay! gtr %MAX_DELAY% set /a delay=%MAX_DELAY%
goto loop
