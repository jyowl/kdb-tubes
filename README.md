# Mini Notes — Aplikasi Go dan SQLite

Mini Notes adalah website catatan pendek dengan pencarian GET dan penulisan POST. `cmd/web` menghubungkan frontend ke SQLite persisten. Server `cmd/preview` tetap tersedia untuk desain dengan data sementara. Dockerfile, Nginx, HTTPS, dan WAF belum dikonfigurasi. Baca `RUNNING.md` untuk panduan lengkap dan batas verifikasinya.

## Aplikasi penuh

```bash
go mod tidy
go run ./cmd/web
```

Buka `http://127.0.0.1:8080`. SQLite dan tabel dibuat otomatis. Hentikan preview jika masih memakai port yang sama. Tidak perlu menjalankan `dbinit` terpisah.

## Struktur folder

```text
mini-notes/
├── cmd/
│   └── dbinit/
│       └── main.go            # Perintah membuat/memeriksa database
├── internal/
│   ├── config/
│   │   └── config.go          # Membaca DB_PATH dari environment
│   ├── database/
│   │   ├── sqlite.go          # Koneksi SQLite dan bootstrap skema
│   │   ├── schema.sql         # Tabel dan indeks awal
│   │   └── sqlite_test.go     # Uji persistensi dan batas data
│   ├── notes/                # store.go: query berparameter
│   └── webapp/               # Handler halaman dan form
├── web/
│   ├── templates/            # index.html
│   └── static/
│       ├── css/              # style.css
│       └── js/               # app.js
├── data/                     # mini-notes.db dibuat otomatis di sini
├── .env.example              # Contoh variabel, tidak dimuat otomatis
├── .gitignore
├── go.mod
├── FRONTEND.md               # Preview dan kontrak template
├── RUNNING.md                # Menjalankan aplikasi penuh
└── README.md
```

Folder kosong memiliki `.gitkeep` agar tetap terbawa dalam Git/ZIP. `cmd/web/main.go` menjalankan aplikasi penuh; `cmd/preview/` berisi server desain dan pengujiannya. `go.sum` dihasilkan setelah dependensi berhasil diunduh. Simpan `go.mod` dan `go.sum` dalam repository; jangan memasukkan file DB ke Git.

## Prasyarat

- Go 1.27 atau lebih baru sesuai deklarasi proyek.
- Internet untuk mengunduh dependensi pada pemakaian pertama.
- Driver `modernc.org/sqlite` dipatok pada v1.64.0; driver ini tidak memerlukan CGO.
- SQLite CLI atau DB Browser for SQLite bersifat opsional. Tidak perlu memasang server database terpisah.

## Menjalankan tahap database

Dari terminal, masuk ke folder hasil ekstraksi:

```bash
cd mini-notes
go mod tidy
go run ./cmd/dbinit
```

Tidak perlu menjalankan `go mod init` lagi karena paket sudah memiliki `go.mod`. Instalasi dependensi pertama membuat `go.sum`.

Output berhasil memuat pesan `Database siap: ./data/mini-notes.db; tabel notes tersedia`. Folder dan file database dibuat otomatis. Tidak ada catatan dummy yang ditambahkan.

Periksa pengujian Go setelah dependensi terunduh:

```bash
go test ./...
```

## Konfigurasi DB

| Pengaturan | Nilai | Alasan |
| --- | --- | --- |
| `DB_PATH` | `./data/mini-notes.db` | Default file lokal, relatif terhadap folder terminal saat program dijalankan |
| Koneksi maksimum | 1 | Cukup untuk lab kecil dan menyederhanakan penulisan bersamaan |
| `busy_timeout` | 5000 ms | Memberi waktu menunggu ketika koneksi lain mengunci database |
| `foreign_keys` | Aktif | Menyiapkan pemeriksaan relasi bila tabel dikembangkan |
| Journal | Default SQLite; belum mengaktifkan WAL | Menjaga konfigurasi awal sederhana |
| Waktu `created_at` | UTC, format ISO/RFC3339 dengan milidetik | Memudahkan pencocokan waktu; tampilan WIB dilakukan di aplikasi |

Mengubah lokasi di Linux/macOS:

```bash
DB_PATH=./data/dev.db go run ./cmd/dbinit
```

Pada PowerShell:

```powershell
$env:DB_PATH = "./data/dev.db"
go run ./cmd/dbinit
```

`.env.example` hanya contoh; menyalinnya menjadi `.env` belum membuat Go otomatis memuatnya. Saat memakai Docker nanti, teruskan `DB_PATH` melalui konfigurasi Compose. Simpan file DB dalam direktori volume persisten pada VM backend yang sama dengan proses aplikasi. Jangan menyajikan folder `data/` sebagai static files.

## Tabel notes

| Kolom | Tipe | Ketentuan |
| --- | --- | --- |
| `id` | INTEGER | Primary key, otomatis diberikan SQLite saat insert tanpa id |
| `author` | TEXT | Wajib, 1–40 karakter, bukan spasi saja |
| `content` | TEXT | Wajib, 1–280 karakter, bukan spasi saja |
| `created_at` | TEXT | Otomatis diisi waktu UTC |

Karakter NUL ditolak. Skema menggunakan tabel STRICT dan indeks `(created_at DESC, id DESC)` untuk daftar terbaru yang urutannya konsisten.

CHECK pada database merupakan perlindungan tambahan. Handler Go berikutnya tetap perlu `strings.TrimSpace`, menolak input kosong, dan menghitung panjang dengan `utf8.RuneCountInString`, bukan `len` yang menghitung byte. Definisi karakter di sini adalah Unicode code point, bukan gabungan emoji/grapheme.

`schema.sql` merupakan bootstrap awal yang boleh dijalankan ulang tanpa menghapus data. `CREATE TABLE IF NOT EXISTS` tidak memperbarui struktur tabel lama; perubahan kolom berikutnya memerlukan migrasi tersendiri.

## Melihat database

Jika SQLite CLI tersedia, jalankan dari root proyek setelah inisialisasi:

```bash
sqlite3 ./data/mini-notes.db
```

Kemudian:

```sql
.schema notes
SELECT id, author, content, created_at
FROM notes
ORDER BY created_at DESC, id DESC
LIMIT 20;
.quit
```

Perintah yang diawali titik adalah perintah SQLite CLI, bukan SQL aplikasi. GUI seperti DB Browser for SQLite juga dapat membuka file yang sama. Hindari perubahan manual ketika aplikasi sedang diuji.

## Pola query untuk tahap berikutnya

Insert dari Go menggunakan parameter:

```go
_, err := db.ExecContext(ctx,
    "INSERT INTO notes (author, content) VALUES (?, ?)",
    author, content,
)
```

Jangan menggabungkan input pengguna ke string SQL. Handler nantinya harus menangani error dan menampilkan teks melalui `html/template` dengan escaping aktif.

## Hasil verifikasi paket ini

Skema diperiksa menggunakan SQLite lokal: bootstrap berulang, batas panjang, karakter Unicode, nilai kosong/NUL, timestamp, indeks, query berparameter, dan persistensi data setelah koneksi dibuka ulang.

Unduhan driver Go gagal pada lingkungan penyusunan karena DNS `proxy.golang.org` tidak tersedia. Karena itu, integrasi driver dan `go test ./...` belum dapat dijalankan di sini. Jalankan `go mod tidy` dan `go test ./...` pada laptop dengan akses internet sebelum demo aplikasi penuh.

Handler web sudah diimplementasikan; tes handler dengan repository tiruan dan tes preview lolos. Tes integrasi SQLite tersedia tetapi belum dapat dijalankan karena kendala unduhan driver tersebut.

Referensi: https://pkg.go.dev/modernc.org/sqlite dan https://www.sqlite.org/pragma.html
