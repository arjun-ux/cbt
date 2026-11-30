# Script PowerShell untuk Reset & Seed Database CBT (Clear and Clean)
Write-Host "=================================================================" -ForegroundColor Cyan
Write-Host "        CBT DATABASE SEED CLEAR & CLEAN RUNNER                   " -ForegroundColor Cyan
Write-Host "=================================================================" -ForegroundColor Cyan
Write-Host "Membersihkan skema lama dan menginisialisasi ulang database...`n" -ForegroundColor Yellow

$backendDir = Join-Path $PSScriptRoot "backend"
Push-Location $backendDir

try {
    $seedExe = Join-Path $backendDir "seed.exe"
    if (Test-Path $seedExe) {
        & $seedExe --fresh
    } else {
        go run ./cmd/seed/main.go --fresh
    }

    if ($LASTEXITCODE -eq 0) {
        Write-Host "`n[SUKSES] Database CBT berhasil di-reset dan di-seed bersih!" -ForegroundColor Green
    } else {
        Write-Host "`n[GAGAL] Terjadi kesalahan saat proses seed database." -ForegroundColor Red
    }
} finally {
    Pop-Location
}
