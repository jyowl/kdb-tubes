# Frontend Mini Notes

Desain mengikuti referensi panel gelap dan kaca, dengan aksen sage. Fitur yang dipertahankan hanya navigasi, pencarian, form catatan, dan feed. Tampilan tidak memakai aset, font, atau library eksternal.

## File yang dipakai

- `web/templates/index.html`: template Go untuk halaman utama, form POST, form GET, feed, notifikasi, dan kondisi kosong.
- `web/static/css/style.css`: tampilan desktop tiga kolom dan layout responsif untuk tablet/ponsel.
- `web/static/js/app.js`: penghitung karakter Unicode dan validasi panjang untuk kenyamanan pengguna. Form tetap mengirim request HTTP ke server.
- `cmd/preview/main.go`: server preview lokal dengan data contoh di memori. Dapat mencari dan memposting; data hilang saat server berhenti.
- `cmd/preview/main_test.go`: pengujian handler preview, pencarian, POST, batas input, escaping, dan aset.

## Jalankan preview

Dari root `mini-notes`:

```bash
go run ./cmd/preview
```

Buka `http://127.0.0.1:8080`. Perintah ini hanya membutuhkan standard library Go dan tidak mengimpor driver SQLite. Bind default hanya loopback untuk preview pada laptop sendiri; ini belum konfigurasi server VM.

Pengujian khusus frontend/preview:

```bash
go test ./cmd/preview
```

`go test ./...` tetap memerlukan unduhan driver SQLite pada tahap database sebelumnya.

## Status fungsi

- GET `/`: tampilkan maksimal 20 catatan.
- GET `/?q=...`: pencarian isi catatan pada server preview, maksimal 100 karakter pencarian.
- POST `/notes`: terima nama dan catatan, validasi, lalu redirect ke beranda.
- Nama maksimal 40 karakter dan catatan maksimal 280 Unicode code point pada backend.
- Semua nama dan isi catatan ditampilkan lewat escaping `html/template`.
- Penulis adalah label tanpa verifikasi identitas karena aplikasi belum memakai akun.

Preview memakai memori, **tidak menyimpan ke SQLite**. Gunakan `go run ./cmd/web` untuk aplikasi yang terhubung ke SQLite. Lihat `RUNNING.md`. Jangan memakai preview sebagai bukti persistensi database.

## Kontrak data template

Handler final perlu mengirim data halaman dengan field:

| Field | Tipe | Isi |
| --- | --- | --- |
| `Notes` | Slice catatan | Daftar terbaru atau hasil pencarian |
| `Query` | string | Kata pencarian |
| `Author`, `Content` | string | Input form yang dipertahankan saat validasi gagal |
| `Message`, `Error` | string | Notifikasi yang ditetapkan server |

Setiap catatan memuat `ID`, `Author`, `Initial`, `Content`, `DateTime` (RFC3339), dan `DisplayTime` (teks waktu untuk tampilan). Tidak perlu mengubah input pengguna menjadi `template.HTML`.

## Preview HTML mandiri

File `Mini_Notes_Preview.html` yang disertakan terpisah adalah pratinjau visual dengan data contoh. Form tidak mengirim atau menyimpan data pada file mandiri. Gunakan server Go di atas untuk mencoba GET/POST.

## Verifikasi

Handler diuji menggunakan `httptest` tanpa port jaringan. Preview browser langsung belum berhasil karena lingkungan penyusunan menolak bind port lokal. Layout responsif disediakan melalui CSS; uji visual di browser laptop sebelum demo.
