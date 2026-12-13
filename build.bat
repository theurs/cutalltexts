@echo off
echo Building catall Go utility...
go build -o catall.exe
if %ERRORLEVEL% EQU 0 (
    echo Build successful! Executable created: catall.exe
) else (
    echo Build failed!
    pause
    exit /b 1)
pause