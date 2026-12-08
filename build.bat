@echo off
REM Builds ReportTracker.exe and the installer on Windows (needs Go: https://go.dev/dl/)
setlocal
set /p VERSION=<VERSION
set CGO_ENABLED=0
set LD=-H windowsgui -s -w
go build -ldflags "%LD% -X main.Version=%VERSION%" -o ReportTracker.exe . || goto fail
if not exist installer\payload mkdir installer\payload
copy /y ReportTracker.exe installer\payload\ >nul
copy /y logo.svg installer\payload\ >nul
copy /y icon.ico installer\payload\ >nul
go build -ldflags "%LD% -X main.version=%VERSION%" -o ReportTracker-Setup-%VERSION%.exe .\installer || goto fail
echo Built ReportTracker.exe and ReportTracker-Setup-%VERSION%.exe
pause
exit /b 0
:fail
echo Build failed
pause
exit /b 1
