@echo off
setlocal

echo ==========================================
echo      SendMail Build Script
echo ==========================================

echo [1/3] Generating localization catalog...
if exist locales\catalog.go del locales\catalog.go

REM Используем команду update. 
REM Она прочитает locales/ru/messages.gotext.json 
REM и создаст locales/catalog.go
gotext -srclang=en update -out=locales/catalog.go -lang=en,ru ./internal/localizer

REM Исправляем имя пакета в catalog.go
if exist locales\catalog.go (
    powershell -Command "(Get-Content locales\catalog.go) -replace 'package main', 'package locales' | Set-Content locales\catalog.go"
)

echo    [OK] Localization step finished.

echo.
echo [2/3] Building Windows version...
go build -o sendtotelegram.exe .
if %ERRORLEVEL% NEQ 0 (
    echo    [ERROR] Build failed.
    exit /b %ERRORLEVEL%
)
echo    [OK] sendtotelegram.exe created.

echo.
echo [3/3] Building Linux version...
set GOOS=linux
go build -o sendmail .
set GOOS=windows
echo    [OK] sendmail (linux) created.

echo.
echo ==========================================
echo      Build completed successfully!
echo ==========================================