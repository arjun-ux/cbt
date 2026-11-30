# Panduan Deploy CBT School Exam Center (SQLite)

Panduan ini untuk deploy **fresh** ke VPS. Kode yang di-deploy adalah commit
`b8351f7` pada branch `feature/cbt-sqlite-overhaul`. `master` masih di baseline
`37c132c` dan repository belum punya remote — disarankan merge/push dulu agar
sumber deploy jelas, namun bukan syarat teknis.

Asumsi awal: VPS belum diketahui sistem/arsitekturnya, jadi langkah 1 wajib
dijalankan dulu.

---

## 1. Cek spesifikasi VPS

Jalankan via SSH:

```bash
uname -m
cat /etc/os-release
df -h /
sudo ss -tulpn | grep -E ':80|:443|:8081'
```

- `x86_64` → `GOARCH=amd64`
- `aarch64` → `GOARCH=arm64`

Pastikan port 8081 **hanya** dipakai backend dan tidak terekspos publik
(cukup lewat nginx). Buka firewall hanya 80/443:

```bash
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp
sudo ufw enable
```

---

## 2. Cross-compile di komputer build (Windows/PowerShell)

`server.exe` yang ada di repository berformat Windows. Karena SQLite memakai
`modernc.org/sqlite` (pure Go), build Linux **tidak butuh gcc**.

Dari folder `backend/`:

```powershell
$env:GOOS = "linux"
$env:GOARCH = "amd64"        # ganti "arm64" bila VPS aarch64
$env:CGO_ENABLED = "0"

go build -o ..\deploy\server .\cmd\server
go build -o ..\deploy\seed   .\cmd\seed

# kembalikan environment lokal
Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
```

Hasil: `deploy/server` dan `deploy/seed` (tanpa ekstensi). Kedua file ini
sengaja tidak di-track git — lihat `.gitignore`.

Build frontend dari folder `frontend/`:

```powershell
& "C:\Program Files\nodejs\npm.cmd" run build
```

Hasil: `frontend/dist/`.

---

## 3. Upload ke VPS

```powershell
scp deploy\server deploy\seed deploy\nginx.conf deploy\cbt.service user@IP_VPS:/tmp/
scp -r frontend\dist user@IP_VPS:/tmp/cbt-dist
scp .env.example user@IP_VPS:/tmp/cbt.env.example
```

Di VPS, susun layout berikut. `WorkingDirectory=/opt/cbt/backend` penting:
server dan seeder mencari `database/` di direktori kerja **atau parent**-nya.

```
/opt/cbt/
├── backend/     <- server, seed, .env
├── database/    <- cbt.db (dibuat seeder)
├── uploads/     <- gambar soal & branding
└── frontend/
    └── dist/    <- hasil vite build
```

```bash
sudo useradd --system --home /opt/cbt --shell /usr/sbin/nologin cbt
sudo mkdir -p /opt/cbt/backend /opt/cbt/database /opt/cbt/uploads /opt/cbt/frontend

sudo mv /tmp/server       /opt/cbt/backend/server
sudo mv /tmp/seed         /opt/cbt/backend/seed
sudo mv /tmp/cbt-dist     /opt/cbt/frontend/dist

sudo chmod +x /opt/cbt/backend/server /opt/cbt/backend/seed
sudo chown -R cbt:cbt /opt/cbt
```

---

## 4. Siapkan `.env` produksi

```bash
sudo cp /tmp/cbt.env.example /opt/cbt/backend/.env
sudo nano /opt/cbt/backend/.env
```

Wajib diubah:

```ini
APP_PORT=8081
APP_SECRET=<hasil: openssl rand -hex 32>
DB_PATH=database/cbt.db
DEFAULT_ADMIN_EMAIL=admin@domain-sekolah.sch.id
DEFAULT_ADMIN_PASSWORD=<password kuat>
```

Boleh dibiarkan (default sudah cocok untuk ujian serentak):

```ini
BCRYPT_COST=10
LOGIN_BCRYPT_CONCURRENCY=4
LOGIN_MAX_PER_IP=30
LOGIN_MAX_PER_USER=5
LOGIN_RATE_WINDOW_SECONDS=60
```

CORS sudah dibatasi lewat `CORS_ALLOWED_ORIGINS`. Karena frontend disajikan
same-origin lewat nginx (dan lewat Vite proxy saat development), **kosongkan**
variabel ini — itu nilai default dan paling aman. Isi hanya bila frontend
di-host di domain lain, misalnya:

```ini
CORS_ALLOWED_ORIGINS=https://cbt.example.sch.id
```

`APP_SECRET` **tidak punya default** — server akan gagal start bila kosong.
Gunakan format `KEY=value` tanpa tanda kutip (dibaca systemd `EnvironmentFile`
dan `godotenv`).

```bash
sudo chown cbt:cbt /opt/cbt/backend/.env
sudo chmod 600 /opt/cbt/backend/.env
```

---

## 5. Seed database dari kosong

Pilihan Anda: **seed fresh**. Data lokal (68 user dan attempt uji Nazwatus)
**tidak ikut** ke VPS. Gambar `uploads/` lokal juga tidak ikut — unggah ulang
lewat menu setelah aplikasi hidup.

```bash
cd /opt/cbt/backend
sudo -u cbt ./seed --fresh
```

Verifikasi:

```bash
ls -lh /opt/cbt/database/cbt.db
sudo -u cbt sqlite3 /opt/cbt/database/cbt.db "SELECT COUNT(*) FROM users;"
```

> `sqlite3` CLI opsional. Seeder mencatat akun superadmin memakai email dan
> password dari `.env` pada langkah 4.

---

## 6. Pasang service systemd

```bash
sudo cp /tmp/cbt.service /etc/systemd/system/cbt.service
sudo systemctl daemon-reload
sudo systemctl enable --now cbt
sudo systemctl status cbt --no-pager
sudo journalctl -u cbt -n 50 --no-pager
```

Jika `cbt.service` belum tersalin ke VPS, buat langsung:

```bash
sudo tee /etc/systemd/system/cbt.service >/dev/null <<'EOF'
[Unit]
Description=CBT School Exam Center API (Go/SQLite)
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=cbt
Group=cbt
WorkingDirectory=/opt/cbt/backend
EnvironmentFile=/opt/cbt/backend/.env
ExecStart=/opt/cbt/backend/server
Restart=on-failure
RestartSec=3
LimitNOFILE=65536

[Install]
WantedBy=multi-user.target
EOF

sudo systemctl daemon-reload && sudo systemctl enable --now cbt
```

Cek cepat:

```bash
curl -i http://127.0.0.1:8081/health
```

Harus `200` dengan `"status":"UP"`.

---

## 7. Pasang nginx

Template lengkap ada di `deploy/nginx.conf`. Salin isinya ke
`/etc/nginx/sites-available/cbt`, ganti `cbt.example.sch.id` dengan domain Anda.

```bash
sudo cp /tmp/nginx.conf /etc/nginx/sites-available/cbt
sudo ln -s /etc/nginx/sites-available/cbt /etc/nginx/sites-enabled/cbt
sudo nginx -t
sudo systemctl reload nginx
```

Tiga hal yang **jangan diubah** dari template:

1. `location /api/` → `proxy_pass http://127.0.0.1:8081` (tanpa trailing `/`).
2. `proxy_set_header X-Forwarded-For $remote_addr;` — menimpa header klien.
   Ini dipakai rate limiter login; memakai `$proxy_add_x_forwarded_for`
   membuat batas per-IP bisa dipalsukan.
3. `location / { try_files $uri $uri/ /index.html; }` — Vue Router memakai
   `createWebHistory`; tanpa ini refresh halaman akan 404.

`/uploads/` ikut di-proxy ke backend karena backend yang menyajikan berkas
dari `/opt/cbt/uploads`.

---

## 8. Verifikasi setelah hidup

| Cek | Cara | Ekspektasi |
|---|---|---|
| API | `curl -i https://DOMAIN/health` | `200`, `"status":"UP"` |
| SPA | Buka `https://DOMAIN/` lalu refresh di `/admin` | Halaman tetap tampil |
| Login admin | Superadmin dari `.env` | Berhasil, redirect `/admin` |
| Login guru & siswa | Akun hasil import CSV | Berhasil sesuai role |
| Lembar PG | Penilaian → **Lihat PG** pada siswa yang sudah submit | Tabel No / Jawaban / Kunci / Status |
| Rate limit | 5× login salah untuk satu akun, lalu ke-6 | `429` + `Retry-After: 60` |
| Upload gambar | Menu bank soal, unggah satu gambar | File muncul di `/uploads/...` |

Log realtime: `sudo journalctl -u cbt -f`.

---

## 9. Uji beban (disarankan sebelum hari-H)

Dua pengujian ini **tidak menyentuh DB produksi** (test memakai DB temporary),
tetapi butuh toolchain Go + gcc di VPS/CI.

```bash
# butuh gcc: sudo apt install -y build-essential
cd /opt/cbt/backend   # atau di mesin build yang punya source + Go
CGO_ENABLED=1 go test -race ./...
```

Stress submit 300: ubah sementara konstanta di
`backend/internal/repository/finish_exam_test.go`:

```go
const students = 300   // awalnya 100
```

```bash
go test ./internal/repository -run TestFinishStudentExamMassSubmit -v
```

Ekspektasi: 0 `SQLITE_BUSY` / `database is locked`, 300 attempt `submitted`,
jadwal dan event otomatis `completed`. Kembalikan konstanta ke `100`
setelahnya.

---

## 10. Rollback

```bash
sudo systemctl stop cbt
sudo cp /opt/cbt/backend/server /opt/cbt/backend/server.gagal
# salin binary versi sebelumnya ke /opt/cbt/backend/server
sudo chmod +x /opt/cbt/backend/server
sudo systemctl start cbt
curl -i http://127.0.0.1:8081/health
```

Untuk rollback database, **matikan service dulu**, lalu salin berkas
`cbt.db`, `cbt.db-wal`, dan `cbt.db-shm` sebagai satu kesatuan. Jangan menyalin
`cbt.db` saja selagi service berjalan.

---

## 11. Masih perlu beres sebelum produksi penuh

Sudah beres: CORS tidak lagi wildcard (dikontrol `CORS_ALLOWED_ORIGINS`), dan
branch sudah di-push ke GitHub dengan `master` sejajar `feature/cbt-sqlite-overhaul`.

- [ ] Role `academic_admin`/`admin` di beberapa rute belum disamakan dengan
      seeder (`super_admin`, `teacher`, `student`) → risiko 403.
- [ ] Template CSV dan seeder masih memakai password contoh
      (`Siswa2026!`, `Guru2026!`, `Admin123!`).
- [ ] Logout masih stateless (token tetap valid sampai expired).
- [ ] Stress 300 dan `go test -race` belum dijalankan (langkah 9).

Semua item di atas tidak menghalangi deploy fungsional pertama, tetapi
sebaiknya dituntaskan sebelum ujian serentak skala penuh.
