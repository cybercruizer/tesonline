# TesOnline

Aplikasi ujian online dengan backend Go/Fiber dan frontend React/Vite. Backend menyediakan REST API, autentikasi JWT, penyimpanan SQLite/MySQL/MariaDB/PostgreSQL, serta WebSocket untuk pengerjaan ujian dan proctoring.

## Persyaratan

- Go **1.27.4** atau versi yang mendukung directive `go 1.27.4` pada `go.mod`.
- Node.js 18+ dan npm untuk menjalankan frontend (disarankan Node.js 20+).
- SQLite untuk mulai mencoba aplikasi tanpa server database tambahan. MySQL/MariaDB dan PostgreSQL juga didukung.

Periksa versi runtime:

```bash
go version
node --version
npm --version
```

## Instalasi lokal

### 1. Siapkan konfigurasi backend

Salin template environment:

```bash
cp .env.example .env
```

Untuk penggunaan lokal dengan SQLite, nilai default template sudah cukup. Sebelum menjalankan di lingkungan bersama atau production, ganti `JWT_SECRET` dengan nilai acak yang panjang dan jangan commit file `.env`.

### 2. Jalankan backend

Dari direktori root repository:

```bash
go mod download
go run ./cmd/server
```

Saat server mulai, aplikasi akan membuat atau memperbarui tabel database (GORM AutoMigrate) dan menjalankan seeder akun admin. Dengan konfigurasi default, database SQLite disimpan di `tesonline.db` pada root repository dan API berjalan di `http://localhost:8080`.

Periksa server:

```bash
curl http://localhost:8080/health
```

Untuk menjalankan migrasi dan seeder saja, tanpa menyalakan HTTP server:

```bash
go run ./cmd/server --migrate
```

> Perintah `--migrate` juga menjalankan seeder admin karena seeding merupakan bagian dari proses migrasi aplikasi.

### 3. Jalankan frontend

Buka terminal kedua:

```bash
cd web
npm ci
cp .env.example .env
npm run dev
```

Buka URL yang ditampilkan Vite, biasanya `http://localhost:5173`. Frontend secara default menggunakan API `http://localhost:8080/api/v1`; ubah `VITE_API_URL` di `web/.env` bila backend berjalan di alamat lain.

Untuk memeriksa build production frontend:

```bash
cd web
npm run build
```

## Database

SQLite adalah pilihan termudah untuk development dan tidak memerlukan instalasi server database:

```dotenv
DB_DRIVER=sqlite
DB_NAME=tesonline.db
```

Untuk MySQL atau MariaDB, siapkan database dan kredensial terlebih dahulu, lalu isi konfigurasi di `.env`:

```dotenv
DB_DRIVER=mariadb
DB_HOST=localhost
DB_PORT=3306
DB_USER=tesonline
DB_PASS=ganti-dengan-password-database
DB_NAME=tesonline
```

Gunakan `DB_DRIVER=mysql` jika ingin memakai driver MySQL. Atur `DB_PORT=3306` secara eksplisit; nilai default konfigurasi adalah `5432` untuk PostgreSQL.

Untuk PostgreSQL:

```dotenv
DB_DRIVER=postgres
DB_HOST=localhost
DB_PORT=5432
DB_USER=tesonline
DB_PASS=ganti-dengan-password-database
DB_NAME=tesonline
DB_SSL_MODE=disable
```

Setelah mengubah konfigurasi database, jalankan backend seperti biasa atau jalankan `go run ./cmd/server --migrate` untuk migrasi saja.

## Seeder dan data awal

Pada startup pertama, aplikasi otomatis:

1. Membuat/memperbarui tabel database menggunakan GORM AutoMigrate.
2. Membuat satu akun admin **hanya jika database belum memiliki akun dengan role admin**.

Kredensial login awal:

| Username | Password |
|---|---|
| `admin` | `admin123` |

Ganti password bawaan setelah login pertama melalui endpoint admin `PUT /api/v1/users/:id` (cari ID admin dari `GET /api/v1/users/`). Seeder tidak mengubah password admin yang sudah ada. Saat ini aplikasi **belum** otomatis mengisi data jurusan, kelas, guru, siswa, mata pelajaran, ruang ujian, bank soal, atau soal.

### Menyiapkan data dasar

Login sebagai admin, lalu buka **Data Master** dan tambahkan data sesuai urutan berikut agar referensi yang dibutuhkan sudah tersedia:

1. **Jurusan** — contoh: kode `RPL`, nama `Rekayasa Perangkat Lunak`.
2. **Kelas** — pilih jurusan yang sudah dibuat; contoh `X RPL 1`, tingkat `10`.
3. **Mata pelajaran** — contoh: kode `MTK`, nama `Matematika`.
4. **Ruang ujian** — contoh: nama `Ruang 1`, isi lokasi dan kapasitas sesuai kebutuhan.
5. **Bank soal** — pilih mata pelajaran, lalu beri nama bank, misalnya `Matematika - Bab Aljabar`.
6. **Soal** — pilih bank soal dan tambahkan pertanyaan serta opsi/jawaban yang sesuai.

Akun guru dan siswa tidak dibuat oleh seeder admin. Buat akun melalui API admin `POST /api/v1/users/` dengan role `guru` atau `siswa`, atau gunakan endpoint impor siswa `POST /api/v1/siswa/import` untuk mengimpor daftar siswa. Untuk siswa, siapkan kelas/jurusan terlebih dahulu agar profil dapat dihubungkan ke data tersebut. Endpoint tersebut memerlukan autentikasi dan izin admin.

Setelah data tersedia, admin/guru dapat membuat event ujian, menetapkan kelas, ruang, pengawas, jadwal, dan bank soal. Siswa yang sudah ditugaskan ke event dapat login untuk melihat ujian yang tersedia.

## Konfigurasi environment

Semua variabel berikut dapat diletakkan di `.env` pada root repository atau disediakan sebagai environment variable proses. Nilai default diambil dari `internal/config/config.go`.

| Variabel | Default | Keterangan |
|---|---|---|
| `APP_NAME` | `tesonline` | Nama aplikasi. |
| `APP_PORT` | `8080` | Port HTTP backend. |
| `APP_ENV` | `development` | Environment aplikasi. |
| `DB_DRIVER` | `sqlite` | `sqlite`, `mysql`, `mariadb`, atau `postgres`. |
| `DB_NAME` | `tesonline.db` | Nama database atau path file SQLite. |
| `DB_HOST` | `localhost` | Host MySQL/MariaDB/PostgreSQL. |
| `DB_PORT` | `5432` | Port database. Atur `3306` untuk MySQL/MariaDB. |
| `DB_USER` | `tesonline` | Pengguna database server. |
| `DB_PASS` | `secret` | Password database server. |
| `DB_SSL_MODE` | `disable` | SSL mode untuk PostgreSQL. |
| `JWT_SECRET` | nilai development bawaan | Ganti dengan secret acak yang kuat di luar development. |
| `JWT_ACCESS_TTL` | `15m` | Masa berlaku access token. |
| `JWT_REFRESH_TTL` | `168h` | Masa berlaku refresh token. |
| `UPLOAD_DIR` | `./uploads` | Direktori penyimpanan file upload. |
| `MAX_UPLOAD_SIZE` | `10485760` | Batas ukuran upload dalam byte (10 MiB). |
| `REDIS_HOST` | kosong | Variabel konfigurasi tersedia, tetapi Redis belum digunakan oleh runtime saat ini. |
| `REDIS_PORT` | `6379` | Variabel konfigurasi Redis; belum digunakan oleh runtime. |
| `REDIS_PASS` | kosong | Variabel konfigurasi Redis; belum digunakan oleh runtime. |

> Backend saat ini mengatur CORS agar menerima origin apa pun. Jalankan hanya pada lingkungan yang dipercaya; sebelum production, batasi origin melalui konfigurasi CORS di backend dan gunakan HTTPS.

## Pengujian

Jalankan semua test backend:

```bash
go test ./...
```

Jalankan pemeriksaan static:

```bash
go vet ./...
```

## Struktur direktori

```text
cmd/server/       Entry point backend
internal/config/  Konfigurasi, koneksi database, migrasi, dan seeder admin
internal/domain/  Entitas domain
internal/usecase/ Logika aplikasi
internal/repository/ Repository database
internal/delivery/http/ HTTP API, handler, dan WebSocket
web/              Frontend React, Vite, dan Tailwind CSS
test/             Integration test backend
```
