# Tinta CMS

Starter kit CMS dan blog yang lengkap, aman, dan siap dikembangkan. Dibangun dengan
[Laravel Go](https://github.com/laravel/go) — framework full-stack berbasis Go —
bersama React 19, TypeScript, Inertia, Tailwind CSS v4, dan MySQL/MariaDB.

> **Repositori resmi:**
> <https://github.com/gagaltotal/tinta-cms-laravel-golang-starterkit>

> Laravel Go masih berstatus beta (versi 0.x). Proyek ini memakai `go.laravel.com v0.2.0`.
> Dokumentasi resmi: <https://laravel.com/go/docs>

## Daftar isi

- [Ringkasan](#ringkasan)
- [Fitur](#fitur)
- [Tumpukan teknologi](#tumpukan-teknologi)
- [Prasyarat](#prasyarat)
- [Mulai cepat](#mulai-cepat)
- [Konfigurasi](#konfigurasi)
- [Akun contoh](#akun-contoh)
- [Perintah](#perintah)
- [API publik](#api-publik)
- [Peran dan hak akses](#peran-dan-hak-akses)
- [Model data](#model-data)
- [Struktur proyek](#struktur-proyek)
- [Alur pengembangan](#alur-pengembangan)
- [Pengujian](#pengujian)
- [Produksi](#produksi)
- [Pemecahan masalah](#pemecahan-masalah)
- [Keamanan](#keamanan)
- [Kontribusi](#kontribusi)
- [Lisensi](#lisensi)

## Ringkasan

Tinta CMS adalah titik awal untuk blog, portal berita, atau situs dokumentasi. Bagian
publik menyajikan tulisan dan halaman statis dengan cepat; bagian admin menyediakan
pengelolaan konten, media, pengguna, dan pengaturan. Otorisasi memakai RBAC penuh:
setiap rute menuntut hak akses tertentu, dan setiap objek diperiksa ulang kepemilikannya.

Beberapa prinsip yang dipegang di seluruh kode:

- **Handler ramping dan berorientasi sumber daya.** Satu paket per sumber daya, dengan
  aksi standar `Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, dan `Destroy`.
- **Tidak ada mass assignment.** Handler menyalin bidang formulir satu per satu dari
  data yang sudah divalidasi.
- **Server adalah sumber kebenaran.** Tombol yang disembunyikan hanyalah kosmetik;
  izin selalu diperiksa lagi di server.
- **Tidak ada HTML dari server.** Tulisan disimpan sebagai Markdown dan digambar di
  browser, sehingga jalur XSS lewat konten tertutup.

## Tampilan UI

![Screen Capture](https://raw.githubusercontent.com/gagaltotal/tinta-cms-laravel-golang-starterkit/refs/heads/main/public/images/home.png)

![Screen Capture](https://raw.githubusercontent.com/gagaltotal/tinta-cms-laravel-golang-starterkit/refs/heads/main/public/images/home-blog.png)

![Screen Capture](https://raw.githubusercontent.com/gagaltotal/tinta-cms-laravel-golang-starterkit/refs/heads/main/public/images/login.png)

![Screen Capture](https://raw.githubusercontent.com/gagaltotal/tinta-cms-laravel-golang-starterkit/refs/heads/main/public/images/dashboard.png)

![Screen Capture](https://raw.githubusercontent.com/gagaltotal/tinta-cms-laravel-golang-starterkit/refs/heads/main/public/images/dashboard-profile.png)

![Screen Capture](https://raw.githubusercontent.com/gagaltotal/tinta-cms-laravel-golang-starterkit/refs/heads/main/public/images/dashboard-pengaturan.png)

## Fitur

### Situs publik

- Beranda editorial dengan tulisan pilihan, tulisan terbaru, dan taksonomi.
- Daftar tulisan dengan pencarian, filter kategori dan tag, serta paginasi.
- Halaman baca dengan daftar isi, indikator progres membaca, tulisan terkait, dan kartu
  penulis.
- Halaman statis pada `/p/{slug}`, misalnya `/p/tentang`.
- Umpan RSS (`/feed.xml`), `sitemap.xml`, dan `robots.txt`.
- Tema terang, gelap, atau mengikuti sistem, tanpa kedipan saat halaman dimuat.
- Animasi halus yang menghormati pengaturan sistem "kurangi gerakan".
- Tata letak responsif dari ponsel hingga layar lebar, tanpa gulir horizontal.

### Area pengelola (`/admin`)

- Dasbor berisi statistik, grafik tulisan per bulan, tulisan terakhir, dan aktivitas
  terbaru.
- Tulisan: editor Markdown dengan pratinjau langsung, jadwal terbit, kategori, tag,
  gambar sampul, penanda beranda, dan bidang SEO.
- Kategori dan tag, halaman statis, serta pustaka media dengan unggah seret-dan-lepas
  dan pemilih gambar.
- Pengguna, peran, dan hak akses. Hak akses dapat ditambah dan diubah langsung dari
  antarmuka, tanpa mengubah kode.
- Pengaturan situs (identitas, logo, favicon, jumlah tulisan per halaman, izin
  pendaftaran publik) dan halaman akun saya.
- Log aktivitas sebagai jejak audit.
- Autentikasi: masuk, daftar (dapat dimatikan), lupa kata sandi, dan atur ulang kata
  sandi, semuanya berbahasa Indonesia.

### API publik

- Endpoint JSON baca-saja untuk tulisan yang sudah terbit, di bawah awalan `/api`.
- Endpoint `/up` untuk pemeriksaan kesehatan dari load balancer atau orkestrator.

## Tumpukan teknologi

| Lapisan | Teknologi |
| --- | --- |
| Bahasa backend | Go 1.27+ |
| Framework backend | Laravel Go (`go.laravel.com` v0.2.0) |
| Basis data | MySQL 8.0.19+ atau MariaDB 10.6+ |
| Antarmuka | React 19 + TypeScript 5.9 |
| Perutean sisi klien | Inertia v3 |
| Gaya | Tailwind CSS v4 |
| Build tool | Vite Plus (`vp`) |
| Animasi | Motion |
| Markdown | `react-markdown` + `remark-gfm` |
| Ikon antarmuka | `lucide-react` |

## Prasyarat

| Alat | Versi |
| --- | --- |
| Go | 1.27 atau lebih baru |
| Node.js | 22.18+ (atau 24.11+, atau 26+) |
| MySQL | 8.0.19+ |
| MariaDB | 10.6+ |

Akun basis data yang dipakai aplikasi perlu hak membuat database uji, karena tes fitur
membuat salinan `tinta_test_N` secara otomatis.

## Mulai cepat

```bash
# 1. Buat database dan pengguna. Pola `tinta%` juga mengizinkan database uji (tinta_test_*).
mysql -u root -p <<'SQL'
CREATE DATABASE tinta CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER 'tinta'@'localhost' IDENTIFIED BY 'ganti-dengan-sandi-anda';
GRANT ALL PRIVILEGES ON `tinta%`.* TO 'tinta'@'localhost';
SQL

# 2. Salin konfigurasi, lalu isi DATABASE_URL dan CMS_ADMIN_PASSWORD.
cp .env.example .env

# 3. Pasang dependensi dan buat kunci aplikasi.
npm install
go run . key:generate

# 4. Buat tabel dan isi data awal (peran, hak akses, admin, dan konten contoh).
go run . migrate
go run . db:seed

# 5. Jalankan server Go, antrean, dan Vite sekaligus dengan muat ulang otomatis.
npm run dev
```

Buka <http://localhost:8000>.

`npm run dev` menjalankan tiga proses secara paralel: server Go dengan `air` (server
memuat ulang saat kode berubah), worker antrean, dan Vite untuk aset frontend. Untuk
menjalankan satu proses saja, gunakan `npm run dev:server`, `npm run dev:queue`, atau
`npm run dev:vite`.

## Konfigurasi

Seluruh konfigurasi dibaca dari `.env`. Nilai yang paling sering disesuaikan:

| Variabel | Keterangan |
| --- | --- |
| `APP_NAME` | Nama aplikasi, dipakai di judul dan email. |
| `APP_ENV` | `local` saat mengembangkan, `production` saat menggelar. |
| `APP_KEY` | Dibuat oleh `key:generate`. Jangan bagikan. |
| `APP_DEBUG` | `true` di lokal, **wajib** `false` di produksi. |
| `APP_URL` | Alamat publik. Dipakai untuk memvalidasi header `Host`, tautan atur ulang kata sandi, RSS, dan HSTS. |
| `DATABASE_URL` | Contoh `mysql://tinta:sandi@127.0.0.1:3306/tinta`. Untuk MariaDB pakai skema `mariadb://`. |
| `SESSION_DRIVER` | `database`. Sesi terenkripsi, cookie `HttpOnly` dan `SameSite=Lax`. |
| `SESSION_SECURE_COOKIE` | Setel `true` di produksi yang memakai HTTPS. |
| `CACHE_STORE` | `database`. |
| `QUEUE_CONNECTION` | `sync` untuk pengembangan, `database` di produksi. |
| `MAIL_MAILER` | `log` menulis email ke log; gunakan pengirim sungguhan di produksi. |
| `TRUSTED_PROXIES` | Alamat atau jaringan reverse proxy, dipisah koma. |
| `CMS_ADMIN_EMAIL` | Email Super Admin yang dibuat `db:seed`. |
| `CMS_ADMIN_PASSWORD` | Kata sandi Super Admin. Seeder menolak kata sandi bawaan di produksi. |
| `CMS_SEED_DEMO` | `true` membuat akun dan konten contoh di luar produksi. |
| `CMS_CSP_REPORT_ONLY` | `true` untuk hanya melaporkan pelanggaran CSP selama pengujian. |
| `CMS_CSP_IMG_SOURCES` | Host tambahan yang boleh menyajikan gambar, misalnya CDN. |
| `CMS_HSTS` | Mengaktifkan `Strict-Transport-Security` di produksi. |
| `INERTIA_SSR` | `true` untuk menyajikan halaman melalui SSR. |

Di `.env`, `DATABASE_URL` berbentuk `mysql://pengguna:sandi@127.0.0.1:3306/tinta`. Untuk
**MariaDB** pakai skema `mariadb://...`; skema ini membuat query builder memakai sintaks
yang dipahami MariaDB.

## Akun contoh

| Peran | Email | Kata sandi |
| --- | --- | --- |
| Super Admin | `admin@example.com` | nilai `CMS_ADMIN_PASSWORD` (bawaan `Admin#2026-Tinta`) |
| Editor | `editor@example.com` | sama dengan admin |
| Penulis | `author@example.com` | sama dengan admin |

Akun Editor dan Penulis hanya dibuat di luar produksi dan bila `CMS_SEED_DEMO=true`,
bersama tujuh tulisan dan dua halaman contoh. **Ganti kata sandi bawaan** melalui
**Akun saya** sebelum dipakai bersama orang lain. Di produksi, `db:seed` menolak
berjalan dengan kata sandi bawaan.

Bila akses admin hilang, buat atau pulihkan akun Super Admin dari terminal:

```bash
CMS_NEW_PASSWORD='sandi-baru-yang-kuat-123!' go run . cms:admin --email=anda@contoh.com
```

Perintah ini membuat akun bila belum ada, atau mengatur ulang kata sandi akun yang sudah
ada dan memberinya peran Super Admin.

## Perintah

### Skrip npm

| Perintah | Fungsi |
| --- | --- |
| `npm run dev` | Server Go, antrean, dan Vite sekaligus, dengan muat ulang otomatis |
| `npm run dev:server` | Hanya server Go dengan `air` |
| `npm run dev:queue` | Hanya worker antrean dengan `air` |
| `npm run dev:vite` | Hanya Vite |
| `npm run build` | Build aset produksi ke `public/build` |
| `npm run build:ssr` | Build aset klien dan server untuk SSR |
| `npm run ssr` | Jalankan server SSR |
| `npm run types:check` | Pemeriksaan tipe TypeScript |
| `npm run check` | Format, lint, dan pemeriksaan tipe frontend |
| `npm run check:fix` | Sama seperti `check`, sekaligus memperbaiki yang bisa diperbaiki otomatis |

### Perintah konsol

| Perintah | Fungsi |
| --- | --- |
| `go run . list` | Menampilkan semua perintah konsol |
| `go run . migrate` | Menjalankan migrasi yang belum dijalankan |
| `go run . migrate:fresh` | Mengulang semua migrasi dari nol |
| `go run . db:seed` | Mengisi peran, hak akses, admin, dan konten contoh |
| `go run . key:generate` | Membuat `APP_KEY` |
| `go run . cms:admin` | Membuat atau memulihkan akun Super Admin |
| `go run . route:list` | Menampilkan seluruh rute beserta middleware-nya |
| `go run . queue:work` | Menjalankan worker antrean |
| `go run . serve` | Menjalankan server HTTP |

### Pemeriksaan kualitas

| Perintah | Fungsi |
| --- | --- |
| `go test ./...` | Tes Go: unit dan fitur HTTP |
| `go test ./tests/feature -run Posts` | Menjalankan sebagian tes berdasarkan nama |
| `go vet ./...` | Pemeriksaan statis Go |
| `gofmt -w .` | Memformat kode Go |
| `npm run check` | Format, lint, dan tipe frontend |

## API publik

Endpoint di bawah awalan `/api` bersifat tanpa status dan tidak pernah membaca sesi,
sehingga pemanggil hanya dapat melihat apa yang terlihat oleh pengunjung anonim.

| Metode | Jalur | Keterangan |
| --- | --- | --- |
| `GET` | `/api/version` | Versi API. |
| `GET` | `/api/posts` | Daftar tulisan terbit, terbaru lebih dahulu, dengan metadata halaman. |
| `GET` | `/api/posts/{id}` | Satu tulisan terbit beserta tag dan penulisnya. |

Parameter kueri untuk `GET /api/posts`:

| Parameter | Nilai | Keterangan |
| --- | --- | --- |
| `per_page` | 1 sampai 50, bawaan 10 | Jumlah tulisan per halaman. |
| `q` | maksimal 80 karakter | Pencarian pada judul, ringkasan, dan isi. |
| `category` | maksimal 100 karakter | Slug kategori. |
| `tag` | maksimal 100 karakter | Slug tag. |

Nilai yang kosong atau tidak sah diabaikan dan digantikan nilai bawaan, sehingga
tautan lama tetap menampilkan hasil. Batas laju untuk grup ini adalah 90 permintaan per
menit.

```bash
curl "http://localhost:8000/api/posts?per_page=5&q=markdown"
curl "http://localhost:8000/api/posts?category=tutorial"
```

## Peran dan hak akses

Setiap pengguna memegang satu atau lebih **peran**; setiap peran memegang sekumpulan
**hak akses**. Daftar hak akses didefinisikan di satu tempat, `models/permission.go`,
dan dapat juga dikelola dari antarmuka di `/admin/roles/permissions` oleh Super Admin.

### Peran bawaan

| Peran | Cakupan |
| --- | --- |
| Super Admin | Seluruh akses, termasuk hak akses yang ditambahkan kemudian. Tidak dapat diubah atau dihapus. |
| Administrator | Konten, pengguna, pengaturan, dan log. Tidak dapat mengelola peran atau menyentuh Super Admin. |
| Editor | Mengedit dan menerbitkan semua tulisan, serta mengelola taksonomi, halaman, dan media. |
| Penulis | Menulis, menerbitkan, dan mengedit tulisan sendiri, serta mengunggah media. |
| Anggota | Akun terdaftar tanpa akses ke area admin. |

### Katalog hak akses

| Grup | Nama | Arti |
| --- | --- | --- |
| Umum | `admin.access` | Masuk ke area admin. |
| Tulisan | `posts.view` | Melihat semua tulisan. |
| Tulisan | `posts.create` | Membuat tulisan. |
| Tulisan | `posts.edit` | Mengedit tulisan sendiri. |
| Tulisan | `posts.edit_any` | Mengedit tulisan siapa pun. |
| Tulisan | `posts.delete` | Menghapus tulisan sendiri. |
| Tulisan | `posts.delete_any` | Menghapus tulisan siapa pun. |
| Tulisan | `posts.publish` | Menerbitkan dan menjadwalkan tulisan. |
| Taksonomi | `categories.manage` | Mengelola kategori. |
| Taksonomi | `tags.manage` | Mengelola tag. |
| Halaman | `pages.manage` | Mengelola halaman statis. |
| Media | `media.view` | Melihat pustaka media. |
| Media | `media.upload` | Mengunggah media. |
| Media | `media.delete` | Menghapus media. |
| Pengguna | `users.view` | Melihat pengguna. |
| Pengguna | `users.create` | Menambah pengguna. |
| Pengguna | `users.edit` | Mengedit pengguna. |
| Pengguna | `users.delete` | Menghapus pengguna. |
| Pengguna | `roles.manage` | Mengelola peran dan hak akses. |
| Sistem | `settings.manage` | Mengubah pengaturan situs. |
| Sistem | `activity.view` | Melihat log aktivitas. |

### Aturan yang dijaga server

Tombol yang disembunyikan hanyalah kosmetik. Aturan berikut ditegakkan di server:

- Tidak ada yang dapat memberikan peran atau hak akses yang tidak dimilikinya sendiri,
  sehingga eskalasi hak istimewa tertutup.
- Hanya Super Admin yang dapat mengelola peran Super Admin.
- Akun Super Admin terakhir tidak dapat dinonaktifkan, dihapus, atau dicabut perannya.
- Pengguna tidak dapat menghapus atau menonaktifkan dirinya sendiri dari daftar pengguna.
- Akun yang dinonaktifkan atau yang kata sandinya diganti langsung keluar dari semua
  perangkat.

## Model data

| Tabel | Isi |
| --- | --- |
| `users` | Akun pengguna. |
| `roles`, `permissions`, `role_user`, `permission_role` | RBAC beserta tabel pivotnya. |
| `posts`, `categories`, `tags`, `post_tag` | Konten dan taksonominya. |
| `pages` | Halaman statis. |
| `media` | Berkas yang diunggah. |
| `settings` | Pengaturan situs. |
| `activity_logs` | Jejak audit tindakan admin. |
| `sessions`, `cache`, `cache_locks`, `jobs`, `failed_jobs` | Infrastruktur framework. |

## Struktur proyek

```
bootstrap/app.go         Opsi aplikasi: middleware, driver database, seeder, props bersama
routes/web.go            Rute situs publik, akun, dan area admin beserta hak aksesnya
routes/api.go            Endpoint JSON baca-saja
handlers/                Satu paket per sumber daya (home, blog, adminposts, adminusers, ...)
models/                  Model, katalog hak akses, peran bawaan, pemuat akses
policies/                Aturan "boleh atau tidak" (hak akses dan kepemilikan)
actions/                 Operasi yang dipakai banyak handler (simpan tulisan, unggah media, log)
security/                CSP dengan nonce dan header keamanan lainnya
support/                 Slug unik, ringkasan, pengurutan aman, escape LIKE, pesan validasi
present/                 Bentuk data yang dikirim ke browser (tanpa email, tanpa hash)
services/                Layanan aplikasi yang dirakit sekali dan diambil lewat konteks
database/                Migrasi, seeder, dan factory
resources/js/pages/      Halaman Inertia (React + TypeScript)
resources/js/components/ Komponen UI, editor Markdown, pemilih media
resources/css/           Tailwind CSS dan token desain
tests/                   Tes fitur HTTP dan helper
commands/                Perintah konsol dan tugas terjadwal
.agents/skills/          Panduan kerja per area (backend, database, frontend, pengujian)
```

## Alur pengembangan

### Menambah hak akses baru

1. Tambah konstanta dan barisnya di `PermissionCatalogue` pada `models/permission.go`.
2. Jalankan `go run . db:seed`. Hak akses baru muncul di formulir peran dan otomatis
   dimiliki Super Admin.
3. Lindungi rutenya dengan `policies.Needs(models.PermNamaBaru)` di `routes/web.go`, dan
   sembunyikan tombolnya di antarmuka dengan `useAuth().can('nama.baru')`.

### Menambah sumber daya admin baru

1. Buat paket handler baru di `handlers/` dengan aksi standar `Index`, `Store`, `Edit`,
   `Update`, dan `Destroy`.
2. Daftarkan rutenya di `routes/web.go` di dalam grup yang memuat hak akses yang sesuai.
3. Tambah halaman Inertia-nya di `resources/js/pages/Admin/`, lalu daftarkan tautannya di
   `resources/js/layouts/admin-layout.tsx`.
4. Tambah bentuk data kiriman di `present/` sebelum bidang baru ditampilkan di browser.

Bila sebuah operasi tidak cocok dengan aksi standar, buat sub-sumber daya tersendiri
alih-alih menambah fungsi bervariasi ke sumber daya yang sudah ada.

## Pengujian

```bash
go test ./...        # tes unit dan tes fitur HTTP
npm run check        # format, lint, dan pemeriksaan tipe frontend
go vet ./...         # pemeriksaan statis Go
```

Cakupan tes yang tersedia:

| Berkas | Yang diuji |
| --- | --- |
| `tests/feature/api_test.go` | Endpoint API: paginasi, pencarian, filter, dan bentuk data. |
| `tests/feature/auth_test.go` | Masuk, keluar, pendaftaran, atur ulang kata sandi, dan sesi. |
| `tests/feature/permissions_test.go` | Pengelolaan hak akses, termasuk paginasi daftarnya. |
| `tests/feature/public_test.go` | Beranda, daftar tulisan, halaman statis, RSS, dan sitemap. |
| `tests/feature/rbac_test.go` | Peran, eskalasi hak istimewa, dan perlindungan Super Admin. |
| `tests/feature/security_test.go` | CSP, nonce, header keamanan, dan unggahan berbahaya. |
| `tests/feature/settings_test.go` | Pembacaan dan penyimpanan pengaturan situs. |
| `models/access_test.go`, `policies/policies_test.go`, `support/text_test.go` | Aturan akses, kepemilikan, dan pembantu teks. |

Tes fitur menyalin database `tinta_test_N` dari `DATABASE_URL` di `.env`, jadi pengguna
database perlu hak untuk membuatnya (lihat langkah 1 pada [Mulai cepat](#mulai-cepat)).

## Produksi

```bash
npm ci && npm run build
go build -o app .
./app migrate --force
./app db:seed --force          # sekali saja; butuh CMS_ADMIN_PASSWORD buatan Anda
./app serve --host 0.0.0.0 --port 8000
```

Pada `.env` produksi, perhatikan hal berikut:

- `APP_ENV=production` dan `APP_DEBUG=false`.
- `APP_URL=https://domain-anda.com`. Nilai ini dipakai untuk memvalidasi header `Host`,
  menyusun tautan atur ulang kata sandi, menghasilkan RSS, dan mengaktifkan HSTS.
- `SESSION_SECURE_COOKIE=true` bila TLS diakhiri di reverse proxy (nginx, Caddy, dan
  sejenisnya).
- `TRUSTED_PROXIES=127.0.0.1` diisi alamat atau jaringan reverse proxy Anda. Tanpa ini,
  semua pengunjung tampak berasal dari IP proxy, sehingga batas percobaan masuk per
  alamat dan log audit menjadi tidak akurat.
- `CMS_ADMIN_PASSWORD` yang kuat dan `CMS_SEED_DEMO=false`.
- `MAIL_MAILER` yang benar-benar mengirim email; bawaan `log` hanya menulis ke log.
- `QUEUE_CONNECTION=database` lalu jalankan `./app queue:work` bila ingin email
  dikirim lewat antrean.

Letakkan aplikasi di belakang reverse proxy dengan HTTPS. Panduan lengkap ada pada
bagian [Deployment](https://laravel.com/go/docs/deployment) di dokumentasi Laravel Go.

## Pemecahan masalah

| Gejala | Penyebab dan solusi |
| --- | --- |
| Halaman putih atau peringatan "Vite has no build" | Jalankan `npm run dev` atau `npm run build`. |
| `APP_KEY` kosong | Jalankan `go run . key:generate`. |
| Galat SQL `... AS laravel_upsert` | Anda memakai MariaDB dengan skema `mysql://`. Ganti ke `mariadb://`. |
| "Terlalu banyak percobaan masuk" | Tunggu satu menit, atau kosongkan tabel `cache` bila sedang menguji. |
| Respons 400 saat produksi | Header `Host` tidak cocok dengan `APP_URL`. |
| Email atur ulang tidak terkirim | Di lokal, tautannya tertulis di log server (`MAIL_MAILER=log`). |
| Aset tidak terbarui setelah build | Muat ulang dengan penyimpanan kosong, atau pastikan `public/build` baru saja dibuat. |
| Gulir horizontal muncul di halaman | Tabel yang lebar memang menggulir di dalam wadahnya; laporkan bila terjadi di luar tabel. |

## Keamanan

Ringkasan, rincian tiap pertahanan, batasannya, dan daftar periksa sebelum produksi ada
di **[SECURITY.md](SECURITY.md)**.

Intinya: query berparameter dengan pengurutan dari daftar putih, konten Markdown yang
tidak pernah menjadi HTML di server, CSP dengan nonce per respons, unggahan yang
diperiksa berdasarkan isi berkasnya, sesi terenkripsi, pembatasan percobaan masuk, RBAC
dengan penjagaan eskalasi, dan log audit.

Bila Anda menemukan kerentanan, jangan membuka isu publik. Hubungi pengelola proyek
secara langsung dengan langkah untuk mereproduksinya.

## Kontribusi

1. Buat cabang baru dari `main` untuk setiap perubahan.
2. Jaga perubahan tetap fokus dan ikuti pola yang sudah ada di sekitarnya.
3. Sebelum mengirim perubahan, jalankan `go test ./...`, `go vet ./...`, `gofmt -w .`,
   dan `npm run check`.
4. Tulis pesan commit yang menjelaskan alasan perubahan, bukan hanya apa yang berubah.
5. Sertakan tes untuk perilaku baru atau yang diperbaiki.

Catatan gaya yang dipakai proyek ini: handler ramping dan berorientasi sumber daya,
penyalinan bidang satu per satu dari data tervalidasi, komentar seperlunya untuk hal
yang tidak jelas alasannya, dan seluruh teks yang dilihat pengguna ditulis dalam bahasa
Indonesia.

## Lisensi

Dirilis di bawah [Lisensi MIT](LICENSE.md).

---

Tinta CMS — <https://github.com/gagaltotal/tinta-cms-laravel-golang-starterkit>

Dibuat dan dipelihara oleh [Gagaltotal666](https://github.com/gagaltotal).
