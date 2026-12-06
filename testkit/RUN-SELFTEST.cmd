@echo off
rem AFKed self-test: installs nothing, changes no settings.
rem Writes report.txt, report.json and overlay screenshots to selftest-results next to this file.
cd /d "%~dp0"
echo Running AFKed self-test (about 15 seconds)...
start "" /wait "%~dp0AFKed.exe" --selftest "%~dp0selftest-results"
echo Exit code: %ERRORLEVEL%
echo.
type "%~dp0selftest-results\report.txt"
echo.
echo Results folder: %~dp0selftest-results
start "" explorer "%~dp0selftest-results"
pause
