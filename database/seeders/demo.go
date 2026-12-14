package seeders

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/support"
)

type demoPost struct {
	Title    string
	Category string
	Tags     []string
	Author   string // "admin", "editor" or "author"
	Featured bool
	Content  string
}

// seedDemo adds two extra accounts and some content, once, so a new install
// has something to look at. It never runs in production.
func seedDemo(ctx context.Context, adminEmail, password string, roles map[string]models.Role) error {
	if exists, err := model.Query[models.Post]().Exists(ctx); err != nil || exists {
		return err
	}

	admin, err := model.Query[models.User]().Where("email", "=", adminEmail).First(ctx)
	if err != nil {
		return err
	}
	editor, err := ensureUser(ctx, "Restianty Wulandari Editor", "editor@example.com", password,
		"Editor yang suka merapikan kalimat panjang.", roles["editor"])
	if err != nil {
		return err
	}
	author, err := ensureUser(ctx, "Gagaltotal666 Penulis", "author@example.com", password,
		"Menulis tentang teknologi dan kebiasaan kecil.", roles["author"])
	if err != nil {
		return err
	}
	writers := map[string]models.User{"admin": admin, "editor": editor, "author": author}

	categories := map[string]models.Category{}
	for _, c := range []struct{ Name, Description string }{
		{"Catatan", "Catatan harian tentang menulis, membaca, dan kebiasaan."},
		{"Desain", "Tipografi, warna, dan detail antarmuka."},
		{"Teknologi", "Kode, alat, dan cara berpikir di baliknya."},
		{"Panduan", "Cara memakai situs ini sebaik-baiknya."},
	} {
		slug, err := support.UniqueSlug(ctx, "categories", c.Name, 0)
		if err != nil {
			return err
		}
		category := models.Category{Name: c.Name, Slug: slug, Description: new(c.Description)}
		if err := model.Create(ctx, &category); err != nil {
			return err
		}
		categories[c.Name] = category
	}

	now := date.Now(ctx)
	for i, p := range demoPosts {
		content := strings.ReplaceAll(p.Content, "~~~", "```")
		slug, err := support.UniqueSlug(ctx, "posts", p.Title, 0)
		if err != nil {
			return err
		}
		published := now.Add(-time.Duration(i*52+6) * time.Hour)
		categoryID := categories[p.Category].ID
		post := models.Post{
			UserID:         writers[p.Author].ID,
			CategoryID:     &categoryID,
			Title:          p.Title,
			Slug:           slug,
			Excerpt:        new(support.Excerpt(content, 200)),
			Content:        content,
			Status:         models.StatusPublished,
			Featured:       p.Featured,
			ReadingMinutes: support.ReadingMinutes(content),
			PublishedAt:    &published,
		}
		if err := model.Create(ctx, &post); err != nil {
			return err
		}
		tagIDs, err := actions.ResolveTags(ctx, p.Tags)
		if err != nil {
			return err
		}
		if _, err := model.Sync(ctx, &post, "tags", tagIDs); err != nil {
			return err
		}
	}

	for _, p := range demoPages {
		slug, err := support.UniqueSlug(ctx, "pages", p.Title, 0)
		if err != nil {
			return err
		}
		page := models.Page{
			UserID: admin.ID, Title: p.Title, Slug: slug, Content: p.Content,
			Status: models.StatusPublished,
		}
		if err := model.Create(ctx, &page); err != nil {
			return err
		}
	}

	return nil
}

var demoPosts = []demoPost{
	{
		Title: "Menulis pelan-pelan di era serba cepat", Category: "Catatan", Author: "admin", Featured: true,
		Tags: []string{"menulis", "kebiasaan"},
		Content: `Ada godaan untuk menulis secepat mungkin: satu draf, satu kali baca ulang, lalu terbit. Tetapi tulisan yang bertahan biasanya lahir dari proses yang lebih lambat.

## Tiga lapis revisi

Saya membagi proses menjadi tiga lapis, dan setiap lapis punya pertanyaan sendiri.

1. **Isi.** Apa satu hal yang ingin pembaca bawa pulang?
2. **Susunan.** Apakah paragraf pertama sudah menjawab alasan orang harus terus membaca?
3. **Kalimat.** Mana kata yang bisa dibuang tanpa mengubah makna?

> Menulis adalah menyunting. Draf pertama hanya bahan mentah.

## Beri jeda

Setelah draf selesai, tinggalkan satu malam. Pagi harinya, kalimat yang tadi terasa cemerlang sering kali terlihat berlebihan.

Beberapa kebiasaan kecil yang membantu:

- Baca keras-keras. Telinga menemukan kalimat yang canggung lebih cepat daripada mata.
- Potong kalimat yang lebih dari dua baris.
- Ganti kata sifat dengan contoh yang konkret.

Menulis pelan tidak berarti terlambat terbit. Artinya, setiap kata sempat dipikirkan.`,
	},
	{
		Title: "Tipografi: fondasi tampilan yang nyaris tak terlihat", Category: "Desain", Author: "editor",
		Tags: []string{"tipografi", "desain"},
		Content: `Pembaca jarang memuji tipografi yang baik. Mereka hanya merasa nyaman, lalu membaca lebih lama. Itulah tanda keberhasilannya.

## Tiga keputusan yang paling berpengaruh

**Ukuran dan jarak baris.** Untuk teks panjang, ukuran 17–20 piksel dengan jarak baris sekitar 1,6 kali terasa lapang di layar.

**Lebar kolom.** Baris yang terlalu panjang membuat mata kehilangan arah. Sekitar 60–75 karakter per baris adalah titik yang aman.

**Kontras.** Hitam murni di atas putih murni sering melelahkan. Warna tinta yang sedikit hangat di atas kertas yang tidak terlalu putih jauh lebih ramah.

| Elemen | Saran |
| --- | --- |
| Judul | Serif dengan karakter, ukuran besar |
| Isi | Serif atau sans yang terbaca baik |
| Kode | Monospace, sedikit lebih kecil |

## Satu aturan sederhana

Pilih paling banyak dua keluarga huruf, lalu bermain dengan ukuran, bobot, dan jarak. Variasi yang terkendali lebih elegan daripada koleksi huruf yang ramai.`,
	},
	{
		Title: "Go untuk web: kenapa ia terasa menyegarkan", Category: "Teknologi", Author: "author",
		Tags: []string{"go", "backend"},
		Content: `Go dikenal sederhana: sedikit kata kunci, alat bawaan yang lengkap, dan satu berkas biner untuk dijalankan. Untuk aplikasi web, kesederhanaan itu terasa nyata.

## Apa yang membuatnya nyaman

- **Satu berkas biner.** Kompilasi, salin ke server, jalankan. Tidak ada tumpukan dependensi yang perlu dipasang ulang.
- **Konkurensi bawaan.** Goroutine membuat pekerjaan paralel terasa wajar.
- **Tipe yang jelas.** Banyak kesalahan tertangkap saat kompilasi, bukan saat pengguna sedang memakai aplikasi.

## Contoh kecil

~~~go
func Show(r *web.Request) *web.Response {
	posts, err := models.LivePosts(r).Latest("published_at").Limit(10).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Blog/Index", inertia.Props{"posts": posts})
}
~~~

Handler di atas dibaca seperti prosa: ambil tulisan, tangani galat, tampilkan halaman. Kerangka kerja yang baik tidak menghalangi kejelasan itu.`,
	},
	{
		Title: "Lima kebiasaan kecil untuk keamanan web", Category: "Teknologi", Author: "admin",
		Tags: []string{"keamanan", "web"},
		Content: `Keamanan web bukan satu fitur yang dipasang di akhir. Ia lahir dari kebiasaan kecil yang diulang pada setiap baris kode.

1. **Jangan percaya input.** Validasi di server, selalu, apa pun yang sudah dicek di browser.
2. **Gunakan query terparameterisasi.** Jangan pernah menyambung teks dari pengguna ke dalam SQL.
3. **Hormati konteks keluaran.** Data yang aman di database belum tentu aman di HTML, atribut, atau URL.
4. **Beri hak akses sesedikit mungkin.** Setiap peran hanya memegang izin yang benar-benar ia butuhkan.
5. **Catat dan pantau.** Log aktivitas membantu menemukan kejanggalan lebih awal.

## Lapisan, bukan satu tembok

Tidak ada sistem yang kebal. Karena itu, pertahanan dibuat berlapis: validasi, otorisasi, header keamanan, pembatasan percobaan masuk, dan pembaruan rutin. Jika satu lapis bocor, lapis lain masih menahan.

> Keamanan adalah proses, bukan produk.

Tinta menerapkan lapisan-lapisan ini sejak awal. Meski begitu, tetap perbarui dependensi dan tinjau pengaturan server Anda secara berkala.`,
	},
	{
		Title: "Mode gelap bukan sekadar membalik warna", Category: "Desain", Author: "editor",
		Tags: []string{"desain", "antarmuka"},
		Content: `Mode gelap yang baik dirancang, bukan dihasilkan dengan membalik semua warna. Beberapa prinsip membuat perbedaannya terasa.

## Hindari hitam pekat

Latar hitam murni memberi kontras yang terlalu keras dan membuat teks terang tampak berpendar. Abu-abu yang sangat gelap dengan sedikit rona hangat jauh lebih nyaman.

## Kurangi saturasi

Warna aksen yang cerah di mode terang terasa menyilaukan di mode gelap. Naikkan kecerahannya sedikit, turunkan saturasinya.

## Bayangan diganti lapisan

Di latar gelap, bayangan hampir tak terlihat. Gunakan perbedaan warna permukaan dan garis tepi tipis untuk menunjukkan kedalaman.

- Permukaan bertingkat: latar, kartu, lalu elemen yang melayang.
- Garis tepi tipis dengan opasitas rendah.
- Teks sekunder tetap perlu kontras yang cukup.

Terakhir, hormati pilihan sistem pengguna, tetapi beri mereka tombol untuk mengubahnya.`,
	},
	{
		Title: "Cara membaca satu bab setiap hari", Category: "Catatan", Author: "author",
		Tags: []string{"membaca", "kebiasaan"},
		Content: `Membaca buku sering kalah oleh layar yang lebih ramai. Kuncinya bukan disiplin besar, melainkan target yang terlalu kecil untuk ditolak: satu bab setiap hari.

## Mengapa bab, bukan halaman

Bab punya awal dan akhir yang jelas. Menyelesaikannya memberi rasa tuntas, dan rasa itu yang membuat kita kembali besok.

## Tiga langkah awal

1. Taruh buku di tempat yang paling sering Anda lihat.
2. Tetapkan waktu yang sama setiap hari, misalnya setelah minum kopi pagi.
3. Catat satu kalimat tentang bab yang baru dibaca.

Dalam setahun, kebiasaan ini berarti puluhan buku. Bukan karena Anda membaca lebih cepat, melainkan karena Anda tidak pernah berhenti.`,
	},
	{
		Title: "Panduan memakai Tinta: dari draf sampai terbit", Category: "Panduan", Author: "admin",
		Tags: []string{"panduan", "tinta"},
		Content: `Selamat datang di Tinta. Tulisan ini contoh sekaligus panduan singkat; Anda boleh mengedit atau menghapusnya kapan saja.

## Menulis tulisan baru

Buka **Tulisan → Tulisan baru** di area admin. Editor memakai Markdown dengan pratinjau langsung. Gunakan tombol di bilah alat atau pintasan keyboard:

- ` + "`Ctrl/⌘ + B`" + ` untuk tebal, ` + "`Ctrl/⌘ + I`" + ` untuk miring
- ` + "`Ctrl/⌘ + K`" + ` untuk menyisipkan tautan

## Status tulisan

Tulisan berstatus **draf** tidak terlihat oleh pengunjung. Pilih **terbit** untuk menayangkannya, atau pilih tanggal di masa depan untuk menjadwalkannya.

## Peran dan hak akses

Setiap akun memegang satu atau lebih peran, dan setiap peran memegang sekumpulan hak akses. Penulis hanya bisa mengelola tulisannya sendiri, sedangkan editor bisa mengelola semuanya. Atur peran di **Pengguna → Peran**.

## Langkah berikutnya

1. Ubah nama dan slogan situs di **Pengaturan**.
2. Unggah gambar sampul di **Media**.
3. Ganti kata sandi bawaan di **Akun saya**.`,
	},
}

var demoPages = []struct{ Title, Content string }{
	{
		Title: "Tentang",
		Content: `Tinta adalah blog dan sistem manajemen konten yang ringan, dibangun dengan **Laravel Go**, React, TypeScript, dan Tailwind CSS.

Tujuannya sederhana: memberi Anda tempat menulis yang rapi, aman, dan mudah dikembangkan.

## Yang ada di dalamnya

- Beranda dan halaman baca yang bersih
- Area admin dengan peran dan hak akses
- Pustaka media, kategori, tag, dan halaman statis
- Tema terang dan gelap

Ubah halaman ini kapan saja dari area admin.`,
	},
	{
		Title: "Kebijakan privasi",
		Content: `Situs ini menyimpan data seperlunya saja.

## Data yang kami simpan

- Akun: nama, email, dan kata sandi yang sudah di-hash.
- Log aktivitas: tindakan admin beserta alamat IP, untuk keperluan keamanan.
- Cookie sesi: dipakai agar Anda tetap masuk. Cookie ini tidak dipakai untuk pelacakan.

Kami tidak menjual data Anda. Untuk meminta penghapusan akun, hubungi pengelola situs.

*Halaman ini contoh. Sesuaikan dengan kebutuhan dan hukum yang berlaku bagi Anda.*`,
	},
}
