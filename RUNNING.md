# Menjalankan Mini Notes beserta SQLite

Versi ini menyambungkan frontend dan GET/POST ke SQLite. Tidak perlu menjalankan server database terpisah: proses Go membuka file database dan menyiapkan tabel secara otomatis.

## 1. Persiapan pertama

Ekstrak paket ke folder baru, atau gabungkan source ke proyek lama setelah membuat cadangan. Jangan menimpa file database milikmu. Arsip tidak menyertakan file DB, sehingga tidak mengganti catatan lama.

Gunakan Go 1.27 atau lebih baru, kemudian dari root proyek:

```bash
go version
go mod tidy
```

`go mod tidy` memerlukan internet pada penggunaan pertama, mengunduh driver, dan membuat `go.sum`. Tidak perlu `go mod init` karena modul sudah tersedia. Jika muncul `no such host` untuk proxy.golang.org, perbaiki akses DNS/internet lalu ulangi. Jangan menghapus validasi checksum modul sebagai jalan pintas.

## 2. Jalankan aplikasi penuh

Hentikan preview lama dengan Ctrl+C jika sedang memakai port 8080.

```bash
go run ./cmd/web
```

Buka **http://127.0.0.1:8080** pada laptop yang menjalankan server. Jalankan perintah dari root proyek agar template, static files, dan path DB ditemukan.

Program otomatis membuka/membuat `data/mini-notes.db`, menyiapkan tabel `notes`, dan melayani halaman. `go run ./cmd/dbinit` tidak diperlukan sebelum perintah ini. DB awal kosong; tidak ada catatan contoh yang disisipkan.

## 3. Konfigurasi

| Variabel | Default | Fungsi |
| --- | --- | --- |
| `DB_PATH` | `./data/mini-notes.db` | Lokasi file SQLite |
| `HTTP_ADDR` | `127.0.0.1:8080` | Alamat dan port aplikasi |

Contoh Linux/macOS, port berbeda:

```bash
HTTP_ADDR=127.0.0.1:8081 DB_PATH=./data/dev.db go run ./cmd/web
```

Contoh PowerShell:

```powershell
$env:HTTP_ADDR = "127.0.0.1:8081"
$env:DB_PATH = "./data/dev.db"
go run ./cmd/web
```

`.env.example` hanya dokumentasi variabel. Go tidak membacanya otomatis; gunakan environment terminal atau konfigurasi service/Compose pada tahap deployment.

## 4. Buktikan data tersimpan

1. Buka halaman dan posting satu catatan dengan nama dummy.
2. Cari sebagian isi catatan pada kolom pencarian.
3. Hentikan aplikasi dengan Ctrl+C.
4. Jalankan lagi `go run ./cmd/web` dari root proyek yang sama.
5. Buka halaman: catatan tetap ada karena dimuat dari SQLite.

Gunakan `DB_PATH` yang sama pada kedua percobaan. Path relatif bergantung pada working directory. Jika pindah folder terminal, kamu bisa tanpa sengaja membuka database baru.

Data waktu disimpan UTC dan ditampilkan WIB. Pencarian adalah substring literal pada isi catatan, tidak membedakan huruf besar/kecil ASCII. SQLite lower() bawaan belum menyediakan case folding seluruh Unicode. Feed menampilkan maksimal 20 catatan terbaru; data lainnya tetap berada dalam DB.

## 5. Preview dibanding aplikasi penuh

| Perintah | Penyimpanan | Tujuan |
| --- | --- | --- |
| `go run ./cmd/preview` | Memori; hilang saat berhenti | Melihat desain dengan data contoh |
| `go run ./cmd/dbinit` | Membuat/memeriksa DB, lalu keluar | Diagnosis database saja |
| `go run ./cmd/web` | SQLite persisten | Aplikasi penuh GET/POST |

## 6. Pemeriksaan

```bash
go test ./...
```

Tes database mencakup persistensi saat dibuka ulang dan pencarian berparameter. Tes handler memakai repository tiruan untuk memeriksa form, escaping, batas Unicode, error penyimpanan, dan proteksi lintas origin.

Pada lingkungan penyusunan, tes handler dan preview dapat dijalankan. Tes integrasi SQLite dan binary penuh belum bisa diverifikasi karena unduhan driver terhalang DNS proxy.golang.org. Jalankan seluruh tes pada laptop dengan akses internet sebelum demo.

## 7. Saat dipindah ke VM

Tahap ini baru aplikasi dan SQLite, belum memasang Nginx, HTTPS, atau WAF. HTTP lokal dipakai untuk memastikan aplikasi berfungsi dahulu.

Jika gateway berada pada VM berbeda, aplikasi perlu mendengarkan pada IP jaringan lab backend atau `0.0.0.0:8080`. Batasi port itu agar hanya gateway dapat mengaksesnya. Jangan membuka database sebagai layanan jaringan atau menyajikan folder `data/` melalui HTTP.

Contoh di shell Ubuntu VM, setelah aturan jaringan lab disiapkan:

```bash
HTTP_ADDR=0.0.0.0:8080 go run ./cmd/web
```

Saat lewat proxy, pertahankan header Host asli pada Nginx. Jika meneruskan Origin, nilainya harus konsisten dengan Host publik agar proteksi lintas origin tidak menolak POST sah. Periksa penerusan Host daripada menonaktifkan proteksinya.

Untuk pemakaian lab jangka panjang, build binary dan jalankan melalui service/container pada tahap deployment. Jangan mengandalkan terminal `go run` sebagai proses permanen. Backup DB setelah menghentikan aplikasi atau gunakan fasilitas backup SQLite yang konsisten.
