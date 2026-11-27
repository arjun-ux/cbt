@echo off
echo =================================================================
echo        LMS DATABASE SEED CLEAR ^& CLEAN RUNNER
echo =================================================================
echo Membersihkan seluruh data lama dan menginisialisasi ulang...
echo.

cd /d "%~dp0backend"
if exist "seed.exe" (
    seed.exe --fresh
) else (
    go run ./cmd/seed/main.go --fresh
)

if %ERRORLEVEL% EQU 0 (
    echo.
    echo [SUKSES] Database LMS berhasil di-reset dan di-seed bersih!
) else (
    echo.
    echo [ERROR] Terjadi kegagalan saat proses seed database.
)
echo =================================================================
pause
