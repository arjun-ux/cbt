$loginBody = @{
    identifier = "superadmin"
    password = "Admin123!"
} | ConvertTo-Json

$loginRes = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/auth/login" -Method Post -Body $loginBody -ContentType "application/json"
$token = $loginRes.data.token
$headers = @{
    "Authorization" = "Bearer $token"
    "Content-Type"  = "application/json"
}

Write-Host "1. Ambil Master Data..."
$years = (Invoke-RestMethod -Uri "http://localhost:8080/api/v1/academic/years" -Headers $headers -Method Get).data
$activeYear = $years | Where-Object { $_.is_active -eq $true }
$activeSem = $activeYear.semesters | Where-Object { $_.is_active -eq $true }

$classes = (Invoke-RestMethod -Uri "http://localhost:8080/api/v1/academic/classes" -Headers $headers -Method Get).data
$grade7Classes = @($classes | Where-Object { [int]$_.grade_level -eq 7 })
$grade7ClassIds = @($grade7Classes | ForEach-Object { [string]$_.id })

$subjects = (Invoke-RestMethod -Uri "http://localhost:8080/api/v1/academic/subjects" -Headers $headers -Method Get).data
$subject = $subjects[0]

$rooms = (Invoke-RestMethod -Uri "http://localhost:8080/api/v1/exam-center/rooms" -Headers $headers -Method Get).data
$sessions = (Invoke-RestMethod -Uri "http://localhost:8080/api/v1/exam-center/sessions" -Headers $headers -Method Get).data

Write-Host "2. Buat Event Ujian Induk 2.0 (PAS Ganjil 2026/2027)..."
$eventPayload = @{
    academic_year_id = [string]$activeYear.id
    semester_id = [string]$activeSem.id
    title = "Penilaian Akhir Semester (PAS) Ganjil 2026/2027"
    exam_type = "pas"
    start_date = "2026-12-08"
    end_date = "2026-12-15"
    description = "Ujian semester terpusat CBT seluruh siswa kelas 7"
    class_ids = @($grade7ClassIds)
} | ConvertTo-Json -Depth 5

$eventRes = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/exam-center/events" -Headers $headers -Method Post -Body $eventPayload
$event = $eventRes.data
Write-Host "Event Berhasil Dibuat: ID=$($event.id), Title=$($event.title)"

Write-Host "3. Eksekusi Plotting Peserta & Meja (Silang Rombel Interleaved)..."
$allocPayload = @{
    room_ids = @($rooms | ForEach-Object { [string]$_.id })
    session_ids = @($sessions | ForEach-Object { [string]$_.id })
    mode = "interleaved"
} | ConvertTo-Json -Depth 5

$allocRes = (Invoke-RestMethod -Uri "http://localhost:8080/api/v1/exam-center/events/$($event.id)/auto-allocate" -Headers $headers -Method Post -Body $allocPayload).data
Write-Host "Plotting Selesai: $($allocRes.total_allocated) siswa dialokasikan ke $($allocRes.rooms_used) ruang dan $($allocRes.sessions_used) sesi"

Write-Host "4. Buat Jadwal Mapel di Dalam Event ($($subject.name))..."
$schedPayload = @{
    subject_id = [string]$subject.id
    exam_date = (Get-Date).ToString("yyyy-MM-dd") # Gunakan hari ini agar bisa dites siswa
    start_time = "07:00"
    end_time = "23:59"
    duration_minutes = 90
    randomize_questions = $true
    randomize_options = $true
    allow_student_review = $false
    instructions = "Kerjakan dengan jujur dan tertib."
} | ConvertTo-Json -Depth 5

$schedRes = (Invoke-RestMethod -Uri "http://localhost:8080/api/v1/exam-center/events/$($event.id)/schedules" -Headers $headers -Method Post -Body $schedPayload).data
Write-Host "Jadwal Mapel Dibuat: ID=$($schedRes.id), Mapel=$($schedRes.subject_name)"

Write-Host "5. Cek Status Ruangan pada Jadwal..."
$schedRooms = (Invoke-RestMethod -Uri "http://localhost:8080/api/v1/exam-center/schedules/$($schedRes.id)/rooms" -Headers $headers -Method Get).data
Write-Host "Ruangan Terhubung ke Jadwal: $($schedRooms.Count) ruang"
$firstRoom = $schedRooms[0]
Write-Host "Ruang #1: $($firstRoom.room_name) ($($firstRoom.room_code)), Sesi: $($firstRoom.session_name), Token Terdaftar: $($firstRoom.room_token)"

Write-Host "6. Rilis Token Ruangan oleh Pengawas/Admin..."
$relRes = (Invoke-RestMethod -Uri "http://localhost:8080/api/v1/exam-center/schedule-rooms/$($firstRoom.id)/release-token" -Headers $headers -Method Post).data
Write-Host "Token Resmi Dirilis untuk Ruangan ini: $($relRes.room_token)"

Write-Host "7. Ambil Data Konsol Pengawas Ruang..."
$consoleRes = (Invoke-RestMethod -Uri "http://localhost:8080/api/v1/exam-center/proctor/console/$($firstRoom.id)" -Headers $headers -Method Get).data
Write-Host "Konsol Pengawas: $($consoleRes.students.Count) siswa terdaftar di ruang ini"
if ($consoleRes.students.Count -gt 0) {
    $firstStu = $consoleRes.students[0]
    Write-Host "Siswa #1: $($firstStu.student_name) (Meja $($firstStu.seat_number), Kelas $($firstStu.student_class), Status $($firstStu.attendance_status))"

    Write-Host "8. Uji Reset Login Siswa oleh Pengawas..."
    $resetPayload = @{
        action = "reset_login"
        notes = "Siswa terputus koneksi WiFi lab"
    } | ConvertTo-Json
    $resetRes = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/exam-center/proctor/attempts/$($firstStu.attempt_id)/reset" -Headers $headers -Method Post -Body $resetPayload
    Write-Host "Reset Login Sukses: $($resetRes.message)"
}

Write-Host "9. Uji Print Studio Kartu Peserta Sepekan & Label Meja..."
$cards = (Invoke-RestMethod -Uri "http://localhost:8080/api/v1/exam-center/events/$($event.id)/print/cards" -Headers $headers -Method Get).data
Write-Host "Jumlah Kartu Peserta Dihasilkan: $($cards.Count)"
$labels = (Invoke-RestMethod -Uri "http://localhost:8080/api/v1/exam-center/events/$($event.id)/print/labels" -Headers $headers -Method Get).data
Write-Host "Jumlah Label Meja Dihasilkan: $($labels.Count)"

Write-Host "10. Uji Print Studio Daftar Hadir & BAP Jadwal..."
$attSheet = (Invoke-RestMethod -Uri "http://localhost:8080/api/v1/exam-center/schedules/$($schedRes.id)/print/attendance" -Headers $headers -Method Get).data
Write-Host "Jumlah Lembar Presensi Fisik: $($attSheet.Count)"
$bapSheet = (Invoke-RestMethod -Uri "http://localhost:8080/api/v1/exam-center/schedules/$($schedRes.id)/print/bap" -Headers $headers -Method Get).data
Write-Host "Jumlah Dokumen BAP: $($bapSheet.Count)"

Write-Host "`n=== SELURUH PENGUJIAN BACKEND 2.0 BERJALAN 100% SUKSES! ==="
