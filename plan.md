# 📝 Rencana Sistem Ujian Online — TesOnline

> **Bahasa**: Go 1.22+ · **Arsitektur**: Clean Architecture · **Database**: Multi-DB (SQLite / MariaDB / PostgreSQL) via `.env`
> **Realtime**: WebSocket · **Frontend**: REST API + SPA (terpisah)

---

## 1. Gambaran Umum Sistem

TesOnline adalah platform ujian online yang mendukung seluruh siklus ujian: mulai dari manajemen data master (siswa, guru, mapel, kelas, jurusan), pembuatan bank soal, penjadwalan event ujian, hingga pengawasan ujian secara realtime — termasuk deteksi dan pemblokiran ketika siswa keluar dari tab/aplikasi.

```mermaid
flowchart LR
    subgraph Clients
        A["🖥️ Browser Siswa"]
        B["🖥️ Browser Guru/Pengawas"]
        C["🖥️ Browser Admin"]
    end

    subgraph Backend["Go Backend"]
        D["REST API Server"]
        E["WebSocket Hub"]
        F["Auth Middleware"]
        G["Exam Engine"]
        H["Proctoring Engine"]
    end

    subgraph Storage
        I[("DB: SQLite / MariaDB / PostgreSQL")]
        J[("Redis (opsional)")]
        K["File Storage / S3"]
    end

    A -- "HTTPS + WS" --> D
    A -- "WebSocket" --> E
    B -- "HTTPS + WS" --> D
    B -- "WebSocket" --> E
    C -- "HTTPS" --> D
    D --> F --> G
    D --> F --> H
    G --> I
    G --> J
    H --> J
    H --> E
    D --> K
```

---

## 2. Peran Pengguna (Roles)

| Role       | Deskripsi                                                                                        |
|:-----------|:-------------------------------------------------------------------------------------------------|
| **Admin**  | Mengelola semua data master (siswa, guru, mapel, kelas, jurusan), jadwal ujian, dan konfigurasi. |
| **Guru**   | Membuat bank soal, melihat hasil ujian, berperan sebagai pengawas ujian.                        |
| **Siswa**  | Mengerjakan ujian, melihat nilai.                                                                |

---

## 3. Fitur Utama

### 3.1 Manajemen Data Master

#### 3.1.1 Manajemen Siswa
- CRUD data siswa (NIS, nama, kelas, jurusan, foto).
- Import massal siswa dari file CSV/Excel.
- Assign siswa ke kelas dan jurusan.
- Reset password siswa oleh admin.
- Status aktif/non-aktif.

#### 3.1.2 Manajemen Guru
- CRUD data guru (NIP/kode guru, nama, mapel yang diampu, foto).
- Assign guru ke mata pelajaran.
- Role ganda: guru bisa menjadi pengawas ujian.

#### 3.1.3 Manajemen Mata Pelajaran (Mapel)
- CRUD mapel (kode, nama, kelompok mapel).
- Relasi mapel ↔ jurusan (mapel mana diajarkan di jurusan mana).
- Relasi mapel ↔ guru (siapa yang mengajar mapel ini).

#### 3.1.4 Manajemen Kelas
- CRUD kelas (nama kelas, tingkat, kapasitas).
- Assign kelas ke jurusan.
- Assign siswa ke kelas.
- Wali kelas (opsional).

#### 3.1.5 Manajemen Jurusan
- CRUD jurusan (kode, nama, deskripsi).
- Relasi jurusan ↔ kelas.
- Relasi jurusan ↔ mapel.

#### 3.1.6 Manajemen Ruang Ujian
- CRUD ruang ujian (nama, lokasi, kapasitas).
- Status aktif/non-aktif.
- Assign peserta ke ruang saat event ujian dibuat.
- Assign pengawas ke ruang (opsional, sebagai default filter).

---

### 3.2 Bank Soal

- Bank soal dikelola **per mata pelajaran**.
- Tipe soal yang didukung:
  - **Pilihan Ganda** (single answer)
  - **Pilihan Ganda Kompleks** (multiple answer)
  - **Isian Singkat**
  - **Essay** (penilaian manual oleh guru)
  - **Benar/Salah**
- Setiap soal memiliki:
  - Tingkat kesulitan (Mudah, Sedang, Sulit).
  - Tag/kategori materi.
  - Bobot poin.
  - Media lampiran (gambar, audio — opsional).
- Fitur:
  - Import soal dari file (CSV/JSON).
  - Duplikasi soal.
  - Versi soal (riwayat perubahan).
  - Pencarian dan filter soal.
  - **Acak soal & acak opsi jawaban** saat ujian.

```mermaid
erDiagram
    MAPEL ||--o{ BANK_SOAL : "memiliki"
    BANK_SOAL ||--o{ SOAL : "berisi"
    SOAL ||--o{ OPSI_JAWABAN : "memiliki"
    SOAL {
        uuid id PK
        uuid bank_soal_id FK
        string tipe_soal
        text konten
        string tingkat_kesulitan
        int bobot_poin
        string tags
    }
    OPSI_JAWABAN {
        uuid id PK
        uuid soal_id FK
        text konten
        bool is_correct
        int urutan
    }
    BANK_SOAL {
        uuid id PK
        uuid mapel_id FK
        string nama
        string deskripsi
    }
```

---

### 3.3 Manajemen Jadwal & Event Ujian

- Admin/guru membuat **event ujian** yang berisi:
  - Nama ujian (mis. "UTS Matematika Kelas XI IPA").
  - Mapel terkait.
  - Bank soal yang digunakan (atau pilih soal manual).
  - Jumlah soal yang ditampilkan (bisa random dari pool).
  - Durasi ujian (dalam menit).
  - Jadwal mulai & selesai (window waktu).
  - Kelas/jurusan peserta.
  - **Ruang ujian** — assign peserta ke ruang.
  - Daftar pengawas (opsional assign ke ruang sebagai default filter).
  - Konfigurasi:
    - Acak urutan soal: Ya/Tidak.
    - Acak opsi jawaban: Ya/Tidak.
    - Tampilkan hasil langsung: Ya/Tidak.
    - Izinkan navigasi soal (maju-mundur): Ya/Tidak.
    - Auto-submit saat waktu habis: Ya.
    - Toleransi tab-switch sebelum blokir (mis. 3x).

```mermaid
flowchart TD
    A["Admin/Guru Buat Event"] --> B["Pilih Mapel & Bank Soal"]
    B --> C["Konfigurasi Ujian"]
    C --> D["Assign Kelas Peserta"]
    D --> E["Assign Pengawas"]
    E --> F["Jadwal Aktif"]
    F --> G{"Waktu Mulai?"}
    G -- "Ya" --> H["Siswa Dapat Akses"]
    G -- "Belum" --> I["Menunggu"]
    H --> J["Ujian Berlangsung"]
    J --> K["Auto Submit / Manual Submit"]
    K --> L["Penilaian Otomatis + Manual Essay"]
```

- Status event ujian: `draft` → `scheduled` → `active` → `completed` → `graded`.

---

### 3.4 Mesin Ujian (Exam Engine)

- Saat siswa memulai ujian:
  1. Sistem mengambil soal dari bank soal, diacak jika dikonfigurasi.
  2. Timer dimulai (countdown di sisi client, validasi di sisi server).
  3. Jawaban disimpan secara **auto-save** (setiap perubahan dikirim ke server).
  4. Siswa bisa navigasi antar soal (jika diizinkan).
  5. Auto-submit saat waktu habis.
- Penilaian:
  - Otomatis untuk PG, PG Kompleks, Isian Singkat, Benar/Salah.
  - Manual oleh guru untuk Essay.
- Hasil ujian:
  - Skor, waktu pengerjaan, detail per soal.
  - Rekap pelanggaran (jumlah tab-switch, waktu pelanggaran).

---

### 3.5 Deteksi & Blokir Tab-Switch

> [!IMPORTANT]
> Ini adalah fitur anti-kecurangan utama. Implementasi di sisi **frontend** (JavaScript `visibilitychange` API + `blur`/`focus` events) yang mengirim event ke backend via **WebSocket**.

**Alur Kerja:**

```mermaid
sequenceDiagram
    participant S as Browser Siswa
    participant WS as WebSocket Hub
    participant BE as Go Backend
    participant DB as Database
    participant P as Dashboard Pengawas

    S->>WS: Connect (token + exam_id)
    WS->>BE: Register session

    Note over S: Siswa mengerjakan ujian...

    S->>S: document.visibilitychange = "hidden"
    S->>WS: {"type":"TAB_LEAVE","timestamp":"..."}
    WS->>BE: Log pelanggaran
    BE->>DB: INSERT violation_log
    BE->>WS: Broadcast ke pengawas
    WS->>P: Notifikasi realtime: "Siswa X keluar tab"

    S->>S: document.visibilitychange = "visible"
    S->>WS: {"type":"TAB_RETURN","timestamp":"..."}
    WS->>BE: Update violation (durasi keluar)
    BE->>DB: UPDATE violation_log

    alt Jumlah pelanggaran >= batas toleransi
        BE->>WS: {"type":"EXAM_BLOCKED","reason":"..."}
        WS->>S: Blokir ujian — layar terkunci
        WS->>P: Notifikasi: "Siswa X DIBLOKIR"
    end
```

**Detail Implementasi:**

| Komponen         | Detail                                                                                                     |
|:-----------------|:-----------------------------------------------------------------------------------------------------------|
| **Frontend**     | Listen `visibilitychange`, `blur`, `focus`, `beforeunload`. Kirim event via WebSocket.                     |
| **Backend**      | Menerima event, catat di `violation_logs`. Hitung akumulasi. Jika ≥ batas → kirim perintah blokir.         |
| **Blokir**       | Frontend menampilkan overlay fullscreen yang tidak bisa ditutup. Ujian ter-submit otomatis jika diblokir.   |
| **Pembukaan**    | Pengawas bisa **membuka blokir** (unlock) dari dashboard pengawas jika ada alasan valid.                   |
| **Logging**      | Semua event dicatat: timestamp keluar, timestamp kembali, durasi, total pelanggaran.                        |

---

### 3.6 Fitur Kepengawasan (Proctoring Dashboard)

Guru yang berperan sebagai **pengawas** dapat membuka dashboard pengawasan realtime. Pengawas **melihat semua siswa** dalam event ujian tersebut, lalu **memfilter berdasarkan ruang** untuk fokus ke ruang yang sedang diawasi.

> [!IMPORTANT]
> Pengawas tidak dibatasi hanya melihat satu ruang. Mereka dapat melihat semua peserta, kemudian memilih filter ruang untuk menyesuaikan tampilan sesuai ruang yang sedang mereka awasi secara fisik.

**Alur Kerja Pengawas:**

```mermaid
flowchart TD
    A["Guru Login sebagai Pengawas"] --> B["Buka Dashboard Proctoring"]
    B --> C["Melihat SEMUA Peserta Event Ujian"]
    C --> D["Pilih Filter Ruang"]
    D --> E["Tampilan Fokus ke Ruang yang Dipilih"]
    E --> F{"Ganti Ruang?"}
    F -- "Ya" --> D
    F -- "Tidak" --> G["Monitor Realtime"]
    G --> H["Lihat Status Siswa"]
    G --> I["Lihat Pelanggaran Tab-Switch"]
    G --> J["Blokir / Buka Blokir Siswa"]
    G --> K["Perpanjang Waktu / Force Submit"]
```

**Fitur Dashboard Pengawas:**

1. **Daftar Peserta Ujian Realtime — Semua Ruang**
   - Default: tampilkan **semua peserta** dari semua ruang.
   - **Filter dropdown ruang**: pengawas memilih ruang untuk mempersempit tampilan.
   - Nama siswa, kelas, **ruang ujian**, status (mengerjakan / selesai / belum mulai / diblokir).
   - Indikator online/offline (heartbeat via WebSocket).
   - Progress: soal ke-N dari total M.
   - Pencarian cepat berdasarkan nama/NIS.

2. **Monitor Pelanggaran Tab-Switch**
   - Daftar siswa yang terdeteksi keluar tab (filterable per ruang).
   - Detail per siswa: jumlah pelanggaran, durasi keluar, timestamp.
   - **Notifikasi popup realtime** saat ada pelanggaran baru.
   - Highlight/badge merah untuk siswa yang mendekati batas toleransi.
   - **Alert suara** opsional untuk pelanggaran baru.

3. **Kontrol Pengawas**
   - **Blokir manual**: Pengawas bisa memblokir siswa tertentu.
   - **Buka blokir**: Pengawas bisa membuka blokir siswa yang terkunci.
   - **Perpanjang waktu**: Tambah durasi untuk siswa tertentu, per ruang, atau seluruh event.
   - **Akhiri ujian**: Paksa submit per siswa, per ruang, atau seluruh event.

4. **Ringkasan Per Ruang & Keseluruhan**
   - Tab ringkasan: **Semua Ruang** | **Ruang 1** | **Ruang 2** | ...
   - Per tab: total peserta, sudah mulai, sedang mengerjakan, selesai, diblokir.
   - Total pelanggaran per ruang.
   - Grafik waktu rata-rata pengerjaan.

```mermaid
flowchart LR
    subgraph Dashboard_Pengawas["Dashboard Pengawas"]
        A["📋 Semua Peserta"]
        B["🏠 Filter Ruang"]
        C["🚨 Monitor Pelanggaran"]
        D["🎛️ Kontrol Ujian"]
        E["📊 Ringkasan Per Ruang"]
    end

    subgraph Realtime["WebSocket Hub"]
        F["Event: siswa online"]
        G["Event: tab violation"]
        H["Event: jawaban tersimpan"]
        I["Event: ujian selesai"]
    end

    F --> A
    G --> C
    H --> A
    I --> A
    I --> E
    B -- "filter client-side" --> A
    B -- "filter client-side" --> C
    D -- "blokir/buka blokir" --> Realtime
```

---

## 4. Arsitektur Teknis

### 4.1 Tech Stack

| Layer           | Teknologi                                                   |
|:----------------|:------------------------------------------------------------|
| **Bahasa**      | Go 1.22+                                                    |
| **Framework**   | Fiber v2 (HTTP) + gorilla/websocket                         |
| **Database**    | Multi-DB: SQLite 3 · MariaDB 10+ · PostgreSQL 16 (pilih via `.env`) |
| **Cache**       | Redis 7 (opsional — session, rate-limit, realtime state)    |
| **ORM**         | GORM v2 (dialector: sqlite, mysql, postgres)                |
| **Auth**        | JWT (access + refresh token) + RBAC middleware               |
| **Migration**   | GORM AutoMigrate (dev) + golang-migrate (production)        |
| **Logging**     | slog (structured, Go 1.21+)                                 |
| **Config**      | Viper + `.env`                                               |
| **Testing**     | testify + testcontainers-go                                  |
| **Docs API**    | Swagger / OpenAPI 3 via swaggo                               |
| **Container**   | Docker multi-stage build                                     |
| **CI/CD**       | GitHub Actions                                              |

> [!NOTE]
> **Strategi Multi-Database**: GORM v2 mendukung multiple dialector. Aplikasi membaca `DB_DRIVER` dari `.env` dan menginisialisasi koneksi yang sesuai. Semua query menggunakan GORM abstraction layer sehingga kompatibel lintas database. Fitur spesifik database (seperti `UUID` di PostgreSQL) di-handle dengan conditional logic di repository layer.

#### Arsitektur Multi-Database

```go
// internal/config/database.go — pseudo-code
func InitDB(cfg *Config) (*gorm.DB, error) {
    switch cfg.DBDriver {
    case "sqlite":
        return gorm.Open(sqlite.Open(cfg.DBName), &gorm.Config{})
    case "mysql", "mariadb":
        dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True",
            cfg.DBUser, cfg.DBPass, cfg.DBHost, cfg.DBPort, cfg.DBName)
        return gorm.Open(mysql.Open(dsn), &gorm.Config{})
    case "postgres":
        dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
            cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPass, cfg.DBName, cfg.DBSSLMode)
        return gorm.Open(postgres.Open(dsn), &gorm.Config{})
    default:
        return nil, fmt.Errorf("unsupported DB driver: %s", cfg.DBDriver)
    }
}
```

**Kompatibilitas per Driver:**

| Fitur                | SQLite          | MariaDB         | PostgreSQL      |
|:---------------------|:----------------|:----------------|:----------------|
| Primary Key          | TEXT (UUID str) | CHAR(36) UUID   | UUID native     |
| JSON column          | TEXT            | JSON            | JSONB           |
| Full-text search     | FTS5            | FULLTEXT INDEX  | tsvector/GIN    |
| Concurrent writes    | Terbatas (WAL)  | Baik            | Sangat baik     |
| Cocok untuk          | Dev/kecil       | Menengah        | Produksi besar  |

### 4.2 Struktur Proyek (Clean Architecture)

```
tesonline/
├── cmd/
│   └── server/
│       └── main.go                 # Entry point
├── internal/
│   ├── config/                     # Konfigurasi aplikasi
│   │   └── config.go
│   ├── domain/                     # Entity & Interface (domain layer)
│   │   ├── user.go                 # Siswa, Guru, Admin
│   │   ├── mapel.go
│   │   ├── kelas.go
│   │   ├── jurusan.go
│   │   ├── soal.go                 # Soal & BankSoal
│   │   ├── ujian.go                # Event ujian
│   │   ├── jawaban.go              # Jawaban siswa
│   │   ├── violation.go            # Log pelanggaran
│   │   └── proctoring.go           # Kepengawasan
│   ├── repository/                 # Data access layer (GORM — DB-agnostic)
│   │   ├── gorm/
│   │   │   ├── user_repo.go
│   │   │   ├── mapel_repo.go
│   │   │   ├── kelas_repo.go
│   │   │   ├── jurusan_repo.go
│   │   │   ├── soal_repo.go
│   │   │   ├── ujian_repo.go
│   │   │   ├── ruang_repo.go
│   │   │   ├── jawaban_repo.go
│   │   │   └── violation_repo.go
│   │   └── redis/
│   │       ├── session_repo.go     # Fallback ke in-memory jika Redis disabled
│   │       └── exam_state_repo.go
│   ├── usecase/                    # Business logic layer
│   │   ├── auth_usecase.go
│   │   ├── user_usecase.go
│   │   ├── mapel_usecase.go
│   │   ├── kelas_usecase.go
│   │   ├── jurusan_usecase.go
│   │   ├── soal_usecase.go
│   │   ├── ujian_usecase.go
│   │   ├── exam_engine.go          # Logic pengerjaan ujian
│   │   └── proctoring_usecase.go   # Logic kepengawasan
│   ├── delivery/                   # Transport / Handler layer
│   │   ├── http/
│   │   │   ├── router.go
│   │   │   ├── middleware/
│   │   │   │   ├── auth.go
│   │   │   │   ├── rbac.go
│   │   │   │   └── ratelimit.go
│   │   │   └── handler/
│   │   │       ├── auth_handler.go
│   │   │       ├── user_handler.go
│   │   │       ├── mapel_handler.go
│   │   │       ├── kelas_handler.go
│   │   │       ├── jurusan_handler.go
│   │   │       ├── soal_handler.go
│   │   │       ├── ujian_handler.go
│   │   │       └── proctoring_handler.go
│   │   └── websocket/
│   │       ├── hub.go              # WebSocket connection manager
│   │       ├── client.go           # Per-connection handler
│   │       ├── exam_ws.go          # Exam realtime events
│   │       └── proctoring_ws.go    # Proctoring realtime events
│   └── pkg/                        # Shared utilities
│       ├── validator/
│       ├── pagination/
│       ├── response/
│       └── hash/
├── migrations/                     # Database migrations
│   ├── 000001_create_users.up.sql
│   ├── 000001_create_users.down.sql
│   └── ...
├── docs/                           # Swagger generated docs
├── scripts/                        # Helper scripts
├── docker-compose.yml
├── Dockerfile
├── Makefile
├── go.mod
└── go.sum
```

### 4.3 Database Schema (ERD)

```mermaid
erDiagram
    USERS {
        uuid id PK
        string username UK
        string password_hash
        string nama_lengkap
        string role "admin|guru|siswa"
        string foto_url
        bool is_active
        timestamp created_at
        timestamp updated_at
    }

    GURU_PROFILE {
        uuid id PK
        uuid user_id FK
        string nip UK
    }

    SISWA_PROFILE {
        uuid id PK
        uuid user_id FK
        string nis UK
        uuid kelas_id FK
        uuid jurusan_id FK
    }

    JURUSAN {
        uuid id PK
        string kode UK
        string nama
        text deskripsi
    }

    KELAS {
        uuid id PK
        string nama
        int tingkat
        uuid jurusan_id FK
        int kapasitas
    }

    MAPEL {
        uuid id PK
        string kode UK
        string nama
        string kelompok
    }

    MAPEL_JURUSAN {
        uuid mapel_id FK
        uuid jurusan_id FK
    }

    GURU_MAPEL {
        uuid guru_profile_id FK
        uuid mapel_id FK
    }

    BANK_SOAL {
        uuid id PK
        uuid mapel_id FK
        string nama
        text deskripsi
        uuid created_by FK
    }

    SOAL {
        uuid id PK
        uuid bank_soal_id FK
        string tipe "pg|pg_kompleks|isian|essay|benar_salah"
        text konten
        string tingkat_kesulitan "mudah|sedang|sulit"
        int bobot_poin
        string tags
        text media_url
    }

    OPSI_JAWABAN {
        uuid id PK
        uuid soal_id FK
        text konten
        bool is_correct
        int urutan
    }

    EVENT_UJIAN {
        uuid id PK
        string nama
        uuid mapel_id FK
        uuid bank_soal_id FK
        int jumlah_soal
        int durasi_menit
        timestamp jadwal_mulai
        timestamp jadwal_selesai
        bool acak_soal
        bool acak_opsi
        bool tampilkan_hasil
        bool navigasi_soal
        int toleransi_tab_switch
        string status "draft|scheduled|active|completed|graded"
        uuid created_by FK
    }

    RUANG_UJIAN {
        uuid id PK
        string nama "Ruang 1, Lab Komputer A, dll"
        string lokasi
        int kapasitas
        bool is_active
    }

    EVENT_PESERTA {
        uuid id PK
        uuid event_id FK
        uuid siswa_id FK
        uuid ruang_id FK "ruang ujian yang ditempati"
        string status "belum_mulai|mengerjakan|selesai|diblokir"
        timestamp waktu_mulai
        timestamp waktu_selesai
        int skor
        int total_violations
    }

    EVENT_PENGAWAS {
        uuid event_id FK
        uuid guru_id FK
        uuid ruang_id FK "ruang yang diawasi (opsional, untuk default filter)"
    }

    EVENT_KELAS {
        uuid event_id FK
        uuid kelas_id FK
    }

    JAWABAN_SISWA {
        uuid id PK
        uuid event_peserta_id FK
        uuid soal_id FK
        text jawaban
        bool is_correct
        int poin
        timestamp answered_at
    }

    VIOLATION_LOG {
        uuid id PK
        uuid event_peserta_id FK
        string tipe "tab_leave|tab_return|blur|blocked|unblocked"
        timestamp waktu
        int durasi_detik
        text keterangan
    }

    USERS ||--o| GURU_PROFILE : "is guru"
    USERS ||--o| SISWA_PROFILE : "is siswa"
    SISWA_PROFILE }o--|| KELAS : "di kelas"
    SISWA_PROFILE }o--|| JURUSAN : "di jurusan"
    KELAS }o--|| JURUSAN : "milik"
    MAPEL ||--o{ MAPEL_JURUSAN : ""
    JURUSAN ||--o{ MAPEL_JURUSAN : ""
    GURU_PROFILE ||--o{ GURU_MAPEL : ""
    MAPEL ||--o{ GURU_MAPEL : ""
    MAPEL ||--o{ BANK_SOAL : "memiliki"
    BANK_SOAL ||--o{ SOAL : "berisi"
    SOAL ||--o{ OPSI_JAWABAN : "memiliki"
    EVENT_UJIAN }o--|| MAPEL : "untuk"
    EVENT_UJIAN }o--|| BANK_SOAL : "dari"
    EVENT_UJIAN ||--o{ EVENT_PESERTA : "peserta"
    EVENT_UJIAN ||--o{ EVENT_PENGAWAS : "diawasi"
    EVENT_UJIAN ||--o{ EVENT_KELAS : "kelas peserta"
    EVENT_PESERTA }o--|| SISWA_PROFILE : "siswa"
    EVENT_PESERTA }o--o| RUANG_UJIAN : "di ruang"
    EVENT_PESERTA ||--o{ JAWABAN_SISWA : "menjawab"
    EVENT_PESERTA ||--o{ VIOLATION_LOG : "pelanggaran"
    JAWABAN_SISWA }o--|| SOAL : "untuk soal"
    EVENT_PENGAWAS }o--|| GURU_PROFILE : "guru"
    EVENT_PENGAWAS }o--o| RUANG_UJIAN : "mengawasi ruang"
    EVENT_KELAS }o--|| KELAS : "kelas"
```

---

## 5. API Endpoints

### 5.1 Autentikasi

| Method | Endpoint             | Deskripsi              | Role      |
|:-------|:---------------------|:-----------------------|:----------|
| POST   | `/api/v1/auth/login` | Login, dapat JWT token | Semua     |
| POST   | `/api/v1/auth/refresh` | Refresh token        | Semua     |
| POST   | `/api/v1/auth/logout` | Logout, invalidate    | Semua     |

### 5.2 Data Master

| Method | Endpoint                          | Deskripsi                 | Role      |
|:-------|:----------------------------------|:--------------------------|:----------|
| GET    | `/api/v1/siswa`                   | List siswa (paginated)    | Admin     |
| POST   | `/api/v1/siswa`                   | Tambah siswa              | Admin     |
| PUT    | `/api/v1/siswa/:id`               | Update siswa              | Admin     |
| DELETE | `/api/v1/siswa/:id`               | Hapus siswa               | Admin     |
| POST   | `/api/v1/siswa/import`            | Import CSV                | Admin     |
| GET    | `/api/v1/guru`                    | List guru                 | Admin     |
| POST   | `/api/v1/guru`                    | Tambah guru               | Admin     |
| PUT    | `/api/v1/guru/:id`                | Update guru               | Admin     |
| DELETE | `/api/v1/guru/:id`                | Hapus guru                | Admin     |
| GET    | `/api/v1/mapel`                   | List mapel                | Admin,Guru|
| POST   | `/api/v1/mapel`                   | Tambah mapel              | Admin     |
| PUT    | `/api/v1/mapel/:id`               | Update mapel              | Admin     |
| DELETE | `/api/v1/mapel/:id`               | Hapus mapel               | Admin     |
| GET    | `/api/v1/kelas`                   | List kelas                | Admin,Guru|
| POST   | `/api/v1/kelas`                   | Tambah kelas              | Admin     |
| PUT    | `/api/v1/kelas/:id`               | Update kelas              | Admin     |
| DELETE | `/api/v1/kelas/:id`               | Hapus kelas               | Admin     |
| GET    | `/api/v1/jurusan`                 | List jurusan              | Admin,Guru|
| POST   | `/api/v1/jurusan`                 | Tambah jurusan            | Admin     |
| PUT    | `/api/v1/jurusan/:id`             | Update jurusan            | Admin     |
| DELETE | `/api/v1/jurusan/:id`             | Hapus jurusan             | Admin     |
| GET    | `/api/v1/ruang`                   | List ruang ujian          | Admin,Guru|
| POST   | `/api/v1/ruang`                   | Tambah ruang              | Admin     |
| PUT    | `/api/v1/ruang/:id`               | Update ruang              | Admin     |
| DELETE | `/api/v1/ruang/:id`               | Hapus ruang               | Admin     |

### 5.3 Bank Soal

| Method | Endpoint                                     | Deskripsi                 | Role       |
|:-------|:---------------------------------------------|:--------------------------|:-----------|
| GET    | `/api/v1/bank-soal`                          | List bank soal            | Admin,Guru |
| POST   | `/api/v1/bank-soal`                          | Buat bank soal            | Guru       |
| GET    | `/api/v1/bank-soal/:id/soal`                 | List soal dalam bank      | Guru       |
| POST   | `/api/v1/bank-soal/:id/soal`                 | Tambah soal               | Guru       |
| PUT    | `/api/v1/bank-soal/:id/soal/:soalId`         | Update soal               | Guru       |
| DELETE | `/api/v1/bank-soal/:id/soal/:soalId`         | Hapus soal                | Guru       |
| POST   | `/api/v1/bank-soal/:id/soal/import`          | Import soal (CSV/JSON)    | Guru       |

### 5.4 Event Ujian

| Method | Endpoint                                      | Deskripsi                 | Role       |
|:-------|:----------------------------------------------|:--------------------------|:-----------|
| GET    | `/api/v1/ujian`                               | List event ujian          | Admin,Guru |
| POST   | `/api/v1/ujian`                               | Buat event ujian          | Admin,Guru |
| GET    | `/api/v1/ujian/:id`                           | Detail event ujian        | Admin,Guru |
| PUT    | `/api/v1/ujian/:id`                           | Update event ujian        | Admin,Guru |
| DELETE | `/api/v1/ujian/:id`                           | Hapus event (draft only)  | Admin      |
| POST   | `/api/v1/ujian/:id/activate`                  | Aktifkan event            | Admin,Guru |
| GET    | `/api/v1/ujian/:id/peserta`                   | List peserta + status     | Guru       |
| GET    | `/api/v1/ujian/:id/hasil`                     | Hasil/rekap ujian         | Guru       |
| POST   | `/api/v1/ujian/:id/peserta/:pid/nilai`         | Nilai jawaban essay (`soal_id`, `poin`) | Guru |

### 5.5 Pengerjaan Ujian (Siswa)

| Method | Endpoint                                      | Deskripsi                       | Role  |
|:-------|:----------------------------------------------|:--------------------------------|:------|
| GET    | `/api/v1/siswa/ujian`                         | List ujian yang tersedia        | Siswa |
| POST   | `/api/v1/siswa/ujian/:id/mulai`               | Mulai ujian, dapat soal         | Siswa |
| POST   | `/api/v1/siswa/ujian/:id/jawab`               | Simpan/update jawaban (auto-save)| Siswa|
| POST   | `/api/v1/siswa/ujian/:id/submit`              | Submit ujian                    | Siswa |
| GET    | `/api/v1/siswa/ujian/:id/hasil`               | Lihat hasil (jika diizinkan)    | Siswa |

### 5.6 Kepengawasan (Proctoring)

> [!NOTE]
> Admin melihat semua ruang, sedangkan guru hanya melihat ruang yang ditugaskan kepadanya. Dashboard dapat difilter dengan `?room_id=xxx`. Operasi massal perpanjangan waktu dan force submit juga menerima `room_id`; tanpa parameter tersebut, operasi berlaku untuk semua ruang yang boleh diakses.

| Method | Endpoint                                                       | Deskripsi                                                   | Role        |
|:-------|:---------------------------------------------------------------|:------------------------------------------------------------|:------------|
| GET    | `/api/v1/ujian/:id/pengawas`                                    | Dashboard peserta dan ringkasan; filter `?room_id=`          | Admin, Guru |
| GET    | `/api/v1/ujian/:id/pengawas/ruang`                              | Daftar ruang dalam event sesuai akses pengguna               | Admin, Guru |
| GET    | `/api/v1/ujian/:id/pengawas/pelanggaran`                        | Log pelanggaran event                                        | Admin, Guru |
| POST   | `/api/v1/ujian/:id/pengawas/peserta/:pid/blokir`                | Blokir peserta                                               | Admin, Guru |
| POST   | `/api/v1/ujian/:id/pengawas/peserta/:pid/buka-blokir`           | Buka blokir peserta                                          | Admin, Guru |
| POST   | `/api/v1/ujian/:id/pengawas/peserta/:pid/perpanjang-waktu`      | Tambah waktu peserta                                         | Admin, Guru |
| POST   | `/api/v1/ujian/:id/pengawas/perpanjang-waktu?room_id=`          | Tambah waktu peserta per ruang atau seluruh ruang yang diakses | Admin, Guru |
| POST   | `/api/v1/ujian/:id/pengawas/peserta/:pid/force-submit`          | Paksa submit peserta                                         | Admin, Guru |
| POST   | `/api/v1/ujian/:id/pengawas/force-submit?room_id=`              | Paksa submit per ruang atau seluruh ruang yang diakses       | Admin, Guru |

### 5.7 WebSocket Endpoints

| Endpoint                              | Deskripsi                                                                 |
|:--------------------------------------|:--------------------------------------------------------------------------|
| `ws(s)://host/api/v1/ws/exam/:eventID` | Endpoint bersama siswa dan pengawas; JWT dikirim sebagai query `token` atau Bearer header. |

Siswa mengirim `HEARTBEAT`, `TAB_LEAVE`, `TAB_RETURN`, `BLUR`, dan `FOCUS`. Server membalas `HEARTBEAT_ACK`, `WARNING`, `EXAM_BLOCKED`, atau `EXAM_UNBLOCKED`. Pengawas menerima event `STUDENT_ONLINE`, `STUDENT_OFFLINE`, `VIOLATION_RECORDED`, `PARTICIPANT_BLOCKED`, `PARTICIPANT_UNBLOCKED`, `TIME_EXTENDED`, dan `PARTICIPANTS_SUBMITTED`. Pesan server menggunakan envelope `{"type":"...","data":{...}}`.

---

## 6. Alur WebSocket & Realtime

### 6.1 WebSocket Hub Architecture

```go
// Pseudo-code arsitektur WebSocket Hub
type Hub struct {
    // Map event_id -> map[user_id]*Client
    examRooms    map[uuid.UUID]map[uuid.UUID]*Client
    proctorRooms map[uuid.UUID]map[uuid.UUID]*Client

    register   chan *Client
    unregister chan *Client
    broadcast  chan *Message
}

type Message struct {
    EventID   uuid.UUID
    Type      string    // TAB_LEAVE, TAB_RETURN, EXAM_BLOCKED, STATUS_UPDATE, etc.
    SenderID  uuid.UUID
    Payload   json.RawMessage
    Timestamp time.Time
}
```

### 6.2 Pesan WebSocket

**Dari Siswa → Server:**
```json
{"type": "TAB_LEAVE", "timestamp": "2026-11-27T10:30:00Z"}
{"type": "TAB_RETURN", "timestamp": "2026-11-27T10:30:05Z"}
{"type": "HEARTBEAT"}
{"type": "ANSWER_SAVED", "soal_id": "...", "jawaban": "..."}
```

**Dari Server → Siswa:**
```json
{"type": "EXAM_BLOCKED", "reason": "Melebihi batas toleransi tab-switch"}
{"type": "EXAM_UNBLOCKED"}
{"type": "TIME_EXTENDED", "extra_minutes": 10}
{"type": "FORCE_SUBMIT"}
{"type": "WARNING", "message": "Pelanggaran ke-2 dari 3", "violations_left": 1}
```

**Dari Server → Pengawas:**
```json
{"type": "STUDENT_ONLINE", "siswa_id": "...", "nama": "...", "ruang_id": "...", "ruang_nama": "Ruang 1"}
{"type": "STUDENT_OFFLINE", "siswa_id": "...", "ruang_id": "..."}
{"type": "VIOLATION", "siswa_id": "...", "nama": "...", "ruang_id": "...", "ruang_nama": "Ruang 1", "count": 2, "max": 3}
{"type": "STUDENT_BLOCKED", "siswa_id": "...", "nama": "...", "ruang_id": "..."}
{"type": "STUDENT_SUBMITTED", "siswa_id": "...", "nama": "...", "ruang_id": "..."}
{"type": "ROOM_SUMMARY", "ruang_id": "...", "ruang_nama": "Ruang 1", "total": 30, "active": 25, "done": 3, "blocked": 2}
{"type": "ALL_ROOMS_SUMMARY", "rooms": [{"ruang_id": "...", "nama": "Ruang 1", "total": 30, "active": 25}, ...]}
```

---

## 7. Keamanan

| Aspek                       | Implementasi                                                              |
|:----------------------------|:--------------------------------------------------------------------------|
| **Autentikasi**             | JWT RS256, access token (15 min) + refresh token (7 hari).                |
| **Otorisasi**               | RBAC middleware: Admin, Guru, Siswa. Cek di setiap endpoint.              |
| **Password**                | bcrypt hash, min 8 karakter.                                              |
| **Rate Limiting**           | Redis-based, per IP dan per user.                                         |
| **Input Validation**        | go-playground/validator di semua request body.                            |
| **SQL Injection**           | Parameterized queries via GORM (semua driver: SQLite/MariaDB/PostgreSQL). |
| **CORS**                    | Whitelist domain frontend.                                                |
| **HTTPS**                   | TLS termination di reverse proxy (nginx/caddy).                           |
| **WebSocket Auth**          | Token validasi di handshake awal.                                         |
| **Anti-Cheat Tambahan**     | Fullscreen enforcement, right-click disable, copy-paste disable (frontend). |

---

## 8. Tahapan Pengembangan

### Phase 1 — Fondasi (Minggu 1-2)
- [x] Setup proyek Go, struktur folder, konfigurasi.
- [x] Multi-DB initializer (SQLite / MariaDB / PostgreSQL via `.env`).
- [x] Setup Docker Compose (MariaDB/PostgreSQL + Redis opsional).
- [x] GORM AutoMigrate (semua tabel, semua driver).
- [x] Auth module (login, JWT, refresh, middleware RBAC).
- [x] CRUD Users (Admin, Guru, Siswa).

### Phase 2 — Data Master (Minggu 3-4)
- [x] CRUD Jurusan.
- [x] CRUD Kelas + relasi jurusan.
- [x] CRUD Mapel + relasi jurusan + relasi guru.
- [x] CRUD Ruang Ujian.
- [x] Import siswa dari CSV.
- [x] Unit tests untuk semua repository dan usecase.
- [x] Test multi-DB: jalankan test suite di SQLite, MariaDB, dan PostgreSQL.

### Phase 3 — Bank Soal (Minggu 5-6)
- [x] CRUD Bank Soal per mapel.
- [x] CRUD Soal (semua tipe) + opsi jawaban.
- [x] Import soal dari CSV/JSON.
- [x] Media upload untuk soal (gambar).
- [x] Pencarian dan filter soal.

### Phase 4 — Event Ujian & Exam Engine (Minggu 7-9)
- [x] CRUD Event Ujian + konfigurasi.
- [x] Assign kelas peserta, ruang ujian, & pengawas.
- [x] Exam Engine: mulai ujian, generate soal acak, timer.
- [x] Auto-save jawaban.
- [x] Submit & penilaian otomatis (PG, PG kompleks, isian, B/S).
- [x] Penilaian manual essay oleh guru.

### Phase 5 — UI & UX Web App (Minggu 10-12)
- [x] Tentukan stack frontend SPA dan siapkan fondasi proyek yang terpisah dari backend.
- [x] Susun design system: warna, tipografi, spacing, komponen, ikon, dan pola interaksi yang konsisten.
- [x] Buat navigasi dan dashboard berbasis role (Admin, Guru, Siswa).
- [x] Bangun halaman autentikasi dan pengelolaan data master (kelas, mapel, ruang, bank soal, dan soal).
- [x] Bangun alur guru/admin untuk membuat event, mengatur jadwal dan konfigurasi, menetapkan kelas/ruang/pengawas, serta melihat peserta dan hasil.
- [x] Bangun antarmuka siswa untuk daftar ujian, pengerjaan soal, timer, indikator autosave, navigasi soal, konfirmasi submit, dan hasil sesuai izin event.
- [x] Terapkan layout responsif untuk desktop, tablet, dan ponsel serta aksesibilitas (keyboard, focus state, label, kontras, dan pesan validasi).
- [x] Integrasikan seluruh halaman dengan REST API; sediakan state loading, kosong, berhasil, dan gagal yang jelas.
- [x] Uji alur admin dan siswa, koneksi WebSocket, serta tampilan responsif pada ukuran layar utama.

### Phase 6 — Realtime & Proctoring (Minggu 13-15)
- [x] WebSocket Hub (koneksi siswa & pengawas).
- [x] Deteksi tab-switch: terima event, log violation.
- [x] Mekanisme blokir otomatis & warning.
- [x] Dashboard pengawas realtime (tampilkan pilihan ruang yang diawasi, baru tampilkan daftar siswanya).
- [x] Blokir/buka blokir manual oleh pengawas.
- [x] Perpanjang waktu & force submit (per siswa / per ruang / all).
- [x] Heartbeat & deteksi siswa offline.
- [x] Ringkasan per ruang & keseluruhan.

### Phase 7 — Polish & Production (Minggu 16-17)
- [ ] Swagger/OpenAPI documentation.
- [ ] Integration tests.
- [ ] Load testing (k6/vegeta) — target: 500 concurrent siswa.
- [ ] Dockerfile multi-stage build.
- [ ] Docker Compose production config.
- [ ] Logging & monitoring setup (slog + Prometheus).
- [ ] Security audit & hardening.
- [ ] Uji regresi end-to-end backend dan frontend sebelum rilis.

---

## 9. Konfigurasi Environment

```yaml
# .env
APP_NAME=tesonline
APP_PORT=8080
APP_ENV=development

# Database Driver: sqlite | mysql | mariadb | postgres
DB_DRIVER=sqlite

# --- SQLite (jika DB_DRIVER=sqlite) ---
DB_NAME=tesonline.db

# --- MariaDB/MySQL (jika DB_DRIVER=mysql atau mariadb) ---
# DB_DRIVER=mariadb
# DB_HOST=localhost
# DB_PORT=3306
# DB_USER=tesonline
# DB_PASS=secret
# DB_NAME=tesonline

# --- PostgreSQL (jika DB_DRIVER=postgres) ---
# DB_DRIVER=postgres
# DB_HOST=localhost
# DB_PORT=5432
# DB_USER=tesonline
# DB_PASS=secret
# DB_NAME=tesonline
# DB_SSL_MODE=disable

# Redis (opsional — kosongkan untuk disable, gunakan in-memory fallback)
REDIS_HOST=
REDIS_PORT=6379
REDIS_PASS=

# JWT
JWT_SECRET=your-secret-key
JWT_ACCESS_TTL=15m
JWT_REFRESH_TTL=168h

# File Upload
UPLOAD_DIR=./uploads
MAX_UPLOAD_SIZE=10485760  # 10MB
```

> [!TIP]
> **Quick Start**: Cukup set `DB_DRIVER=sqlite` dan `DB_NAME=tesonline.db` tanpa Redis untuk development cepat tanpa perlu install database server apapun. Untuk production, gunakan `postgres` atau `mariadb`.

---

## 10. Perintah Development

```makefile
# Makefile
.PHONY: run dev test migrate docker-up docker-down swagger

run:
	go run cmd/server/main.go

dev:
	air

test:
	go test -v -race -cover ./...

# GORM AutoMigrate (semua driver)
migrate:
	go run cmd/server/main.go --migrate

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

swagger:
	swag init -g cmd/server/main.go -o docs
```

---

> [!TIP]
> Untuk mulai implementasi, jalankan sesuai Phase 1 → Phase 7. Setiap phase bisa di-review dan di-test sebelum lanjut. Gunakan `/plan` jika ingin breakdown lebih detail per phase, atau langsung minta saya mulai coding dari Phase 1.
