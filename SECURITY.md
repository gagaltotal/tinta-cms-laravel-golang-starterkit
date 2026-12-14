# Keamanan

Tidak ada perangkat lunak yang bisa dijamin "tidak bisa diretas". Tinta menutup kelas
kerentanan yang paling umum dan menumpuk beberapa lapis pertahanan, supaya satu celah
kecil tidak langsung menjadi celah besar. Dokumen ini menjelaskan apa yang dilakukan,
bagaimana setiap klaim diperiksa, dan apa yang **tidak** dicakup.

## Yang sudah diterapkan

| Ancaman | Pertahanan di kode |
| --- | --- |
| **SQL injection** | Semua query lewat ORM/query builder berparameter. Tidak ada SQL mentah di kode aplikasi. Parameter `sort` dan `dir` dicocokkan dengan daftar putih kolom (`support.SortFrom`), dan kata kunci pencarian di-escape untuk `LIKE` (`support.EscapeLike`). |
| **XSS** | Isi tulisan disimpan sebagai Markdown dan **tidak pernah diubah menjadi HTML di server**. Browser menggambarnya dengan `react-markdown`, yang tidak memakai `innerHTML` dan membuang HTML mentah. Tautan hanya boleh `http(s)`, `mailto`, atau relatif; gambar hanya `https` atau satu situs. Data halaman dikirim sebagai JSON ber-escape. Tidak ada `dangerouslySetInnerHTML` di seluruh frontend. |
| **CSP** | `Content-Security-Policy` dengan nonce acak per respons, tanpa `unsafe-eval`, `object-src 'none'`, `frame-ancestors 'none'`, `base-uri` dan `form-action` hanya `'self'`. Skrip hanya jalan dari asal sendiri atau dengan nonce. |
| **RCE** | Tidak ada eksekusi perintah, `eval`, template dinamis, atau plugin dari input pengguna. Kode aplikasi tidak memakai `os/exec`, `text/template`, `unsafe`, atau `reflect`. Go dikompilasi, jadi tidak ada interpreter yang bisa dipakai menjalankan teks yang diunggah. |
| **LFI / path traversal** | Tidak ada path berkas yang dibentuk dari input. Nama berkas unggahan dibuat acak oleh framework dan nama asli hanya disimpan sebagai teks tampilan. Penyajian berkas statis hanya dari `public/` dan `storage/app/public`. |
| **Unggahan berbahaya** | Isi berkas diperiksa (magic bytes), bukan hanya nama atau tipe yang diklaim: hanya JPEG, PNG, GIF, WebP, maksimal 5 MB. SVG dan HTML ditolak. Ukuran piksel dibatasi. Berkas disajikan dengan `nosniff`. |
| **CSRF** | Pemeriksaan token dan `Sec-Fetch-Site` oleh framework untuk semua metode yang mengubah data; cookie sesi `SameSite=Lax`. |
| **Pembajakan sesi** | Sesi disimpan di database, terenkripsi, cookie `HttpOnly`, `SameSite=Lax`, `Secure` di HTTPS. ID sesi diputar saat login. Mengganti kata sandi, menonaktifkan akun, atau mereset kata sandi mengeluarkan semua perangkat. Halaman admin dan login `no-store`. |
| **Brute force / credential stuffing** | Login dibatasi 5 percobaan gagal per menit per akun+IP dan 20 per jam per IP. Pesan galat sama untuk email tidak dikenal dan kata sandi salah; waktu pemeriksaan disamakan oleh framework. Rute sensitif punya pembatas sendiri. |
| **Kata sandi lemah** | bcrypt. Minimal 12 karakter dengan huruf besar, kecil, angka, dan simbol. Tautan reset sekali pakai dan tidak membocorkan apakah email terdaftar. |
| **Akses tidak sah** | Setiap rute admin meminta hak akses tertentu di `routes/web.go`, dan setiap objek (tulisan, pengguna) diperiksa lagi di `policies/`. Objek yang tidak boleh dilihat menjawab 404. Mass assignment ditutup: handler menyalin bidang formulir satu per satu. |
| **Eskalasi hak istimewa** | Tidak bisa memberi peran atau hak akses yang tidak dimiliki sendiri. Hanya Super Admin yang mengurus Super Admin. Super Admin terakhir dilindungi. |
| **Header** | `X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff`, `Referrer-Policy`, `Permissions-Policy`, COOP/CORP, HSTS di produksi. |
| **Host header** | Di produksi, framework menolak `Host` yang bukan dari `APP_URL` (400). |
| **DoS ringan** | Batas ukuran badan permintaan (413), batas waktu permintaan, pembatas laju per rute (429). |
| **Jejak** | Log aktivitas: siapa, apa, kapan, dari IP mana. Hanya bisa ditambah dari aplikasi. |

## Bagaimana ini diperiksa

Semuanya dijalankan sebelum proyek ini diserahkan:

- **39 tes fitur HTTP dan tes unit Go** (`go test ./...`): RBAC, eskalasi hak istimewa,
  sesi dan penonaktifan, pembatasan login, unggahan berbahaya, CSP dan nonce, payload SQL
  injection pada parameter, XSS pada judul dan isi, Super Admin yang dilindungi.
- **185 pemeriksaan end-to-end** terhadap server nyata dengan MariaDB: seluruh CRUD,
  pencarian, CSRF, rotasi sesi, throttle, reset kata sandi, unggahan, header.
- **Uji di Chromium sungguhan**: payload XSS (`<script>`, `onerror`, `javascript:`,
  `data:`) di judul dan isi tulisan tidak mengeksekusi apa pun dan tidak melanggar CSP;
  mode `npm run dev` (Vite) juga lolos CSP tanpa pelanggaran.
- **14 probe path traversal** (`/.env`, `/%2e%2e/.env`, `/storage/../../.env`, ...): semuanya 404.
- Audit kode: tidak ada SQL mentah, `os/exec`, `innerHTML`, atau `eval`.

## Yang tidak dicakup

Jujur soal batasnya:

- **Tidak ada autentikasi dua faktor.** Sangat disarankan untuk akun admin; belum disediakan.
- **Tidak ada CAPTCHA, WAF, atau pemindai malware** untuk unggahan. Pasang di depan aplikasi bila perlu.
- **Verifikasi email tidak dipakai.** Pendaftaran publik dimatikan secara bawaan.
- **Keamanan server di luar aplikasi**: TLS, firewall, pembaruan OS, hak akses database
  seminimal mungkin, cadangan terenkripsi. Itu tanggung jawab penyebaran Anda.
- **Framework masih beta** (Laravel Go 0.x) dan dependensi bisa punya celah baru. Perbarui
  berkala (`go get -u go.laravel.com && go mod tidy`, `npm audit`) dan baca catatan rilisnya.
- Hasil di atas diuji dengan MariaDB 10.11. Skema yang sama berjalan di MySQL 8 dengan
  skema URL `mysql://`, tetapi jalankan `go test ./...` di lingkungan Anda sendiri.

## Daftar periksa sebelum produksi

- [ ] `APP_ENV=production`, `APP_DEBUG=false`, `APP_URL` berisi alamat `https://` yang benar
- [ ] `CMS_ADMIN_PASSWORD` kuat dan unik, `CMS_SEED_DEMO=false`, kata sandi bawaan diganti
- [ ] HTTPS lewat reverse proxy; `SESSION_SECURE_COOKIE=true`; `TRUSTED_PROXIES` diisi alamat proxy
      (tanpa itu semua pengunjung berbagi satu IP: pembatas login dan log audit tidak akurat)
- [ ] Pengguna database hanya punya hak atas database aplikasi (bukan `root`)
- [ ] `.env` tidak masuk git dan hanya bisa dibaca pemilik proses (`chmod 600`)
- [ ] Cadangan database dan `storage/app/public` berkala, dan sudah diuji dipulihkan
- [ ] Email nyata untuk atur ulang kata sandi (`MAIL_MAILER`)
- [ ] Batasi akses `/admin` di jaringan bila memungkinkan (IP allow-list atau VPN)
- [ ] Jadwalkan `npm audit` dan pembaruan dependensi Go

## Melaporkan kerentanan

Jika Anda menemukan celah, jangan buka isu publik. Hubungi pengelola proyek ini secara
langsung dengan langkah untuk mereproduksinya.
