# Modul 01 — Dasar Go

**Estimasi:** 10 jam (1,5 hari)
**Prasyarat:** Modul 00 selesai — `go version` sudah jalan

---

## Sebelum kita mulai

Saya akan menjelaskan ini dari nol. Tidak ada yang saya anggap "kamu pasti sudah tahu".

Tiga hal supaya modul ini berhasil:

**Buka dua jendela.** Materi ini di satu sisi layar, VS Code di sisi lain. Setiap contoh kode, ketik ulang dan jalankan. Jangan copy-paste. Mengetik memaksa otakmu memproses tiap karakter; menyalin memberi ilusi paham.

**Kamu akan sering ditolak compiler.** Itu bukan tanda kamu gagal — itu memang cara kerja Go. Setiap penolakan disertai penjelasan tentang apa yang salah dan di baris berapa. Di akhir modul ini kamu akan mulai membaca pesan-pesan itu dengan santai.

**Pelan itu wajar.** Modul ini butuh satu setengah hari. Bagian yang terasa lambat memang bagian yang perlu waktu.

> **Catatan untuk yang datang dari PHP:** akan ada kotak seperti ini di beberapa tempat, menunjukkan bedanya dengan PHP. Kalau kamu belum belajar PHP, lewati saja kotaknya — materinya tetap utuh tanpa itu.

Setelah modul ini kamu akan bisa: membuat variabel dan tahu tipenya, memakai operator, mengerti kenapa Go menolak menjumlahkan angka bulat dengan angka desimal, dan membaca pesan error compiler.

---

## 1. Apa yang sebenarnya kamu lakukan saat memprogram

Kalau ini bahasa pemrograman pertamamu, satu menit untuk membangun gambaran yang benar.

Komputer tidak pintar. Cepat, ya — tapi tidak bisa menebak maksudmu sama sekali. Kalau kamu bilang "hitung totalnya", komputer tidak tahu total apa, dari mana, dan mau diapakan.

**Memprogram adalah menulis instruksi yang begitu detail sampai tidak ada yang perlu ditebak.**

Bayangkan menuliskan cara membuat kopi untuk orang yang belum pernah melihat kopi seumur hidupnya. Kamu tidak bisa menulis "buatkan kopi". Kamu harus menulis: ambil gelas, masukkan dua sendok bubuk, tuang air panas sampai 80%, aduk sepuluh kali.

Kabar baiknya: karena komputer tidak menebak, ia juga **selalu konsisten**. Kalau kode jalan benar hari ini, besok juga benar. Kalau salah, ada penyebab pastinya yang bisa ditemukan — bukan karena "komputernya lagi aneh".

---

## 2. Sebelum program Go jalan, ia diperiksa dulu

Ini perbedaan Go yang paling terasa dalam keseharianmu, jadi mari kita pastikan gambarannya benar.

Saat kamu mengetik `go run hello.go`, ada dua tahap yang terjadi:

**Tahap 1 — kompilasi.** Go membaca seluruh kodemu, memeriksanya dari awal sampai akhir, dan mengubahnya menjadi bahasa yang dimengerti prosesor. Kalau ada satu saja yang tidak beres, prosesnya berhenti di sini dan **programmu tidak jalan sama sekali**.

**Tahap 2 — eksekusi.** Kalau tahap 1 lolos, barulah program dijalankan.

Konsekuensinya: **error di Go datang dalam dua waktu yang sangat berbeda.**

- *Compile error* — ketahuan sebelum program jalan. Salah ketik nama, salah tipe, variabel menganggur. Ini mayoritas error yang akan kamu temui, dan ini jenis yang baik: ditemukan gratis, sebelum ada kerusakan.
- *Runtime error* — baru muncul saat program berjalan. Misalnya membagi dengan nol, atau mengakses data yang tidak ada.

Kamu akan menghabiskan minggu pertama berkelahi dengan compile error. Itu normal, dan itu memang cara Go bekerja: ia lebih suka merepotkanmu sekarang daripada membiarkan bug lolos ke pengguna.

> **Kalau kamu datang dari PHP:** di PHP, file dibaca dan dijalankan baris demi baris. Kesalahan di baris 50 baru ketahuan setelah baris 1–49 selesai dijalankan — dan mungkin sudah menulis ke database. Di Go, kesalahan di baris 50 membuat baris 1 pun tidak pernah jalan.

---

## 3. Program pertama, dibedah kata per kata

Buat file `latihan/01-halo.go`:

```go
package main

import "fmt"

func main() {
	fmt.Println("Halo, saya sedang belajar Go")
}
```

Jalankan:

```bash
cd "C:\path\ke\belajar-backend\Belajar Go\01-dasar-go\latihan"
```

```bash
go run 01-halo.go
```

```
Halo, saya sedang belajar Go
```

Enam baris, dan setiap bagiannya punya alasan. Mari bedah satu per satu.

### `package main`

Setiap file Go harus menyatakan ia bagian dari **package** apa. Package adalah wadah — sekumpulan file yang bekerja bersama.

Nama `main` itu **khusus**. Ia berarti: *"ini bukan sekadar kumpulan kode, ini program yang bisa dijalankan."*

Coba sendiri: ganti `package main` menjadi `package halo`, lalu jalankan. Go akan menolak dengan pesan kira-kira `go run: cannot run non-main package`.

Kembalikan lagi ke `main`.

### `import "fmt"`

Go datang dengan banyak fungsi bawaan, tapi tidak semuanya tersedia otomatis. Kamu harus **mengambil** yang kamu butuhkan.

`fmt` (dibaca "format", bukan "fem-te") adalah package standar untuk urusan input dan output — mencetak ke layar, membaca ketikan, mengatur format tampilan.

Baris `import "fmt"` berarti: *"saya mau pakai isi package fmt di file ini."*

Coba sendiri: hapus baris import-nya, jalankan. Errornya kira-kira:

```
./01-halo.go:5:2: undefined: fmt
```

*"undefined: fmt"* artinya "saya tidak kenal yang namanya fmt". Masuk akal — kamu belum memperkenalkannya.

### `func main()`

`func` adalah singkatan dari *function* — sepotong kode yang punya nama.

Dan `main` di sini juga **khusus**: Go selalu memulai programmu dari fungsi bernama `main`. Itu pintu masuknya.

Jadi ada dua `main` dengan arti berbeda: `package main` (ini program yang bisa dijalankan) dan `func main()` (mulai dari sini). Keduanya wajib ada.

Coba sendiri: ganti `func main()` menjadi `func mulai()`. Errornya:

```
runtime.main_main·f: function main is undeclared in the main package
```

Go mencari fungsi bernama `main`, tidak menemukannya, dan menyerah.

### `fmt.Println("...")`

`fmt.Println` artinya: *"dari package `fmt`, panggil fungsi `Println`."* Titik itu berarti "milik" atau "di dalam".

`Println` = **print line** — cetak, lalu pindah baris.

**Perhatikan huruf P-nya besar.** Itu bukan gaya penulisan. Di Go, huruf besar di awal nama punya arti teknis — kita bahas di bagian 12. Untuk sekarang cukup ingat: kalau kamu menulis `fmt.println` dengan p kecil, Go tidak akan menemukannya.

### Kurung kurawal dan tab

Kurawal `{ }` menandai awal dan akhir isi fungsi. Semua yang di dalamnya adalah isi `func main`.

Isi kurawal ditulis menjorok ke dalam memakai **tab**. Kamu tidak perlu memikirkan ini — VS Code mengaturnya otomatis saat kamu menyimpan file.

### Yang tidak ada di Go

Dua hal yang mungkin kamu harapkan tapi tidak ada:

**Tidak ada titik koma.** Go menyisipkannya sendiri di belakang layar. Menulisnya tidak salah, tapi tidak lazim — dan `gofmt` akan menghapusnya saat kamu menyimpan.

**Tidak ada tanda pembuka khusus.** File `.go` seluruhnya adalah kode, dari baris pertama sampai terakhir.

> **Kalau kamu datang dari PHP:** tidak ada `<?php`, tidak ada `;` di tiap baris, dan tidak ada `$` di depan variabel.

---

## 4. Mencetak ke layar

`fmt` punya tiga fungsi utama untuk mencetak. Kamu akan memakai ketiganya.

### `Println` — cetak dan pindah baris

```go
package main

import "fmt"

func main() {
	fmt.Println("Satu")
	fmt.Println("Dua")
	fmt.Println("Tiga")
}
```

```
Satu
Dua
Tiga
```

`Println` bisa menerima beberapa nilai sekaligus, dipisah koma. Ia otomatis menyisipkan **spasi** di antaranya:

```go
	nama := "Afird"
	umur := 20

	fmt.Println("Nama:", nama, "Umur:", umur)
```

```
Nama: Afird Umur: 20
```

Perhatikan: kamu tidak menulis spasi di dalam teksnya, tapi spasinya muncul. Itu `Println` yang menambahkannya.

### `Print` — cetak tanpa pindah baris

```go
	fmt.Print("Satu")
	fmt.Print("Dua")
	fmt.Print("Tiga")
```

```
SatuDuaTiga
```

Semuanya menempel karena tidak ada pindah baris. Untuk pindah baris manual, tambahkan `\n`:

```go
	fmt.Print("Satu\n")
	fmt.Print("Dua\n")
```

`\n` terlihat seperti dua karakter, tapi bagi Go ini **satu** karakter khusus yang artinya "pindah ke baris baru".

### `Printf` — cetak dengan format yang kamu atur

Ini yang paling banyak dipakai di kode nyata, dan yang paling perlu penjelasan.

```go
	nama := "Afird"
	umur := 20

	fmt.Printf("Nama saya %s dan umur saya %d tahun\n", nama, umur)
```

```
Nama saya Afird dan umur saya 20 tahun
```

Cara kerjanya: `%s` dan `%d` adalah **tempat kosong**. Nilai-nilai setelah koma akan mengisi tempat kosong itu, **berurutan**.

```
"Nama saya %s dan umur saya %d tahun\n"
           │                │
           └── nama         └── umur
```

Huruf setelah `%` menentukan jenis nilai yang akan mengisinya:

| Kode | Untuk apa | Contoh hasil |
|---|---|---|
| `%s` | teks | `Afird` |
| `%d` | bilangan bulat | `20` |
| `%f` | bilangan desimal | `3.140000` |
| `%.2f` | desimal, dibatasi 2 angka di belakang koma | `3.14` |
| `%t` | benar/salah | `true` |
| `%v` | apa saja, tampilan bawaannya | apa pun |
| `%T` | **tipe** dari nilainya | `string` |
| `%q` | teks lengkap dengan tanda kutip | `"Afird"` |

Dua di antaranya akan sangat sering menolongmu:

**`%v` — "terserah Go, tampilkan saja".** Kalau kamu malas memikirkan kode mana yang tepat, `%v` hampir selalu benar.

**`%T` — "tipe ini apa?"** Ini alat diagnosismu.

```go
	fmt.Printf("%T\n", 42)        // int
	fmt.Printf("%T\n", 3.14)      // float64
	fmt.Printf("%T\n", "halo")    // string
	fmt.Printf("%T\n", true)      // bool
```

> **Ingat baik-baik: `Printf` TIDAK menambahkan baris baru.**
>
> Kalau kamu lupa `\n` di akhir, semua outputmu akan menempel jadi satu baris panjang. Ini akan sering terjadi di hari-hari pertama. Sekarang kamu tahu penyebabnya.

**Coba sendiri:**

```go
	harga := 15750.5

	fmt.Printf("Harga: %f\n", harga)
	fmt.Printf("Harga: %.2f\n", harga)
	fmt.Printf("Harga: %.0f\n", harga)
	fmt.Printf("Tipe : %T\n", harga)
```

Perhatikan bedanya. `%f` menampilkan enam angka di belakang koma secara bawaan — hampir selalu bukan yang kamu mau. Untuk uang, `%.2f` atau `%.0f` yang tepat.

---

## 5. Komentar

Komentar adalah tulisan di dalam kode yang **diabaikan** compiler sepenuhnya. Gunanya untuk manusia — termasuk kamu sendiri tiga bulan lagi, yang sudah lupa kenapa menulis begitu.

```go
package main

import "fmt"

// Ini komentar satu baris

/*
   Ini komentar
   beberapa baris
*/

func main() {
	fmt.Println("Baris ini jalan")
	// fmt.Println("Baris ini tidak jalan")
}
```

Baris terakhir tidak akan tercetak. Ini trik yang berguna: untuk menonaktifkan kode sementara tanpa menghapusnya, beri `//` di depannya. Di VS Code, pintasannya `Ctrl + /`.

**Menulis komentar yang berguna:** jangan mengulang apa yang sudah jelas dari kodenya.

```go
total = total + 1  // tambah 1 ke total        ← tidak berguna
total = total + 1  // hitung juga pemesan tamu ← berguna
```

Kode menjelaskan *apa* yang terjadi. Komentar menjelaskan *kenapa* itu perlu terjadi.

---

## 6. Variabel — memberi nama pada sesuatu

Sejauh ini programmu hanya mencetak teks yang sudah kamu tulis sendiri. Program jadi berguna ketika ia bisa **menyimpan** sesuatu lalu mengolahnya.

### Cara berpikir tentang variabel

Bayangkan kotak yang bisa kamu tempeli label. Kamu tulis "nama" di labelnya, masukkan tulisan "Afird" ke dalamnya. Kapan pun butuh, sebut labelnya.

Di Go ada dua cara membuat kotak itu.

### Cara 1: `var` — lengkap dan eksplisit

```go
package main

import "fmt"

func main() {
	var nama string = "Afird"
	var umur int = 20

	fmt.Println(nama, umur)
}
```

Bacanya dari kiri: `var` (buat variabel) → `nama` (labelnya) → `string` (jenis isinya) → `= "Afird"` (isinya).

Bagian `string` dan `int` itu **tipe data** — janji tentang jenis isi kotak ini. Kita bahas lengkap di bagian 7.

**Go bisa menebak tipenya sendiri**, jadi ini juga boleh:

```go
	var nama = "Afird"
	var umur = 20
```

Go melihat `"Afird"` dan menyimpulkan itu `string`. Melihat `20`, menyimpulkan `int`. Ini bukan Go menjadi longgar — tipenya tetap ditetapkan permanen, hanya saja kamu tidak perlu mengetiknya.

### Cara 2: `:=` — cara singkat

```go
	nama := "Afird"
	umur := 20
```

Tanda `:=` berarti "buat variabel baru dan isi sekaligus". Hasilnya **persis sama** dengan `var nama = "Afird"`.

**Ini bentuk yang paling sering dipakai di kode Go nyata.** Pendek dan jelas.

Tapi ada satu batasan penting:

> **`:=` hanya bisa dipakai di dalam sebuah fungsi.**

Di luar fungsi, kamu wajib memakai `var`:

```go
package main

import "fmt"

var namaAplikasi = "Jasaq"     // di luar fungsi → harus var

func main() {
	versi := "1.0.0"           // di dalam fungsi → boleh :=

	fmt.Println(namaAplikasi, versi)
}
```

Coba pakai `:=` di luar fungsi dan kamu akan dapat error `syntax error: non-declaration statement outside function body`.

### Kapan pakai `var`, kapan `:=`

| Situasi | Pakai |
|---|---|
| Di dalam fungsi, langsung diisi | `:=` |
| Di luar fungsi | `var` |
| Ingin membuat variabel tanpa mengisinya dulu | `var` |
| Ingin tipenya berbeda dari tebakan Go | `var` dengan tipe eksplisit |

Baris terakhir contohnya:

```go
	var harga float64 = 15000    // maksudnya desimal, meski nilainya bulat
	x := 15000                   // ini akan jadi int
```

### `=` bukan "sama dengan"

Satu hal yang sering salah dipahami di awal:

```go
	angka := 5
	angka = angka + 1

	fmt.Println(angka)   // 6
```

Di matematika, `angka = angka + 1` mustahil. Di pemrograman ini normal, dan cara membacanya: *"ambil isi kotak `angka`, tambah 1, masukkan hasilnya kembali ke kotak `angka`."*

Arahnya **dari kanan ke kiri**. Isi kotak berubah dari 5 jadi 6.

Perhatikan juga: baris kedua memakai `=`, bukan `:=`. Karena kotaknya sudah ada — kita mengisi ulang, bukan membuat baru. Kalau kamu memakai `:=` untuk variabel yang sudah ada, Go menolak dengan `no new variables on left side of :=`.

### Zero value — kotak tidak pernah benar-benar kosong

Ini konsep khas Go yang perlu kamu pahami sejak awal.

```go
package main

import "fmt"

func main() {
	var jumlah int
	var harga float64
	var nama string
	var aktif bool

	fmt.Println(jumlah)      // 0
	fmt.Println(harga)       // 0
	fmt.Printf("%q\n", nama) // ""
	fmt.Println(aktif)       // false
}
```

Kamu tidak mengisi apa-apa, tapi kotaknya tidak kosong — Go **otomatis mengisinya** dengan nilai netral sesuai tipenya. Namanya **zero value**.

| Tipe | Zero value |
|---|---|
| `int`, `float64` | `0` |
| `string` | `""` (teks kosong) |
| `bool` | `false` |

**Kenapa ini penting?** Karena artinya di Go **tidak ada variabel yang isinya tidak jelas**. Setiap variabel selalu punya nilai yang bisa diandalkan sejak detik pertama.

Di banyak bahasa lain, memakai variabel yang belum diisi menghasilkan error atau nilai aneh yang sulit dilacak. Di Go, kamu selalu tahu apa yang akan kamu dapat.

Sisi lainnya: kalau programmu menampilkan `0` padahal seharusnya ada angka, kemungkinan besar ada nilai yang lupa kamu isi. Zero value tidak mencegah bug — ia membuat bugnya lebih mudah ditebak.

### Membuat beberapa variabel sekaligus

```go
	nama, umur := "Afird", 20

	var (
		kota     = "Bandung"
		provinsi = "Jawa Barat"
	)

	fmt.Println(nama, umur, kota, provinsi)
```

Bentuk `var ( ... )` berguna untuk mengelompokkan variabel yang berhubungan.

### Aturan penamaan

**Yang wajib:**

- Karakter pertama harus huruf atau `_`, tidak boleh angka
- Tidak boleh ada spasi atau tanda hubung
- **Huruf besar-kecil dibedakan** — `nama` dan `Nama` adalah dua variabel berbeda

Aturan terakhir itu sering menjebak, karena mata kita membaca `hargaBarang` dan `hargabarang` sebagai hal yang sama. Compiler tidak.

**Yang disarankan:** pakai nama yang bermakna, dalam bentuk camelCase.

```go
	// Kurang baik
	a := 50000
	b := 3
	c := a * b

	// Baik
	hargaSatuan := 50000
	jumlahBeli := 3
	totalHarga := hargaSatuan * jumlahBeli
```

Keduanya bekerja identik. Tapi bayangkan membuka file ini bulan depan, dengan 200 baris lain di sekitarnya. Versi pertama jadi teka-teki.

Ini bukan soal kerapian. Sebagian besar waktu programmer dihabiskan **membaca** kode, bukan menulisnya. Dan saat interview, penamaan variabel adalah hal pertama yang dinilai dari kodemu.

### Variabel yang tidak dipakai = program ditolak

Kamu sudah melihat ini di Modul 00, tapi mari kita pastikan alasannya jelas.

```go
func main() {
	nama := "Afird"

	fmt.Println("Halo")
}
```

```
./01-halo.go:6:2: declared and not used: nama
```

Programnya **tidak jalan sama sekali**. Bukan warning — penolakan total.

Kenapa Go seketat ini? Pikirkan kapan situasi ini benar-benar terjadi:

- Kamu salah ketik nama variabel di tempat lain, jadi yang ini menganggur
- Kamu belum selesai menulis kodenya
- Ini sisa kode lama yang harusnya sudah dihapus

Ketiganya bug. Go menghentikanmu sekarang, saat perbaikannya masih sepele.

**Kalau kamu benar-benar perlu mengabaikan sebuah nilai**, ada tanda khusus: garis bawah `_`, namanya *blank identifier*.

```go
	_ = "nilai ini sengaja saya buang"
```

Ini akan berguna nanti saat sebuah fungsi mengembalikan dua nilai dan kamu hanya butuh salah satunya (Modul 02). Untuk sekarang, cukup kenali bentuknya.

---

## 7. Tipe data — kenapa Go peduli jenis isi kotak

Ini bagian yang paling membedakan Go dari bahasa seperti PHP, JavaScript, atau Python. Luangkan waktu di sini.

### Idenya

Saat kamu membuat variabel di Go, kamu tidak hanya menentukan isinya — kamu menentukan **jenis isi yang boleh masuk kotak itu, selamanya**.

```go
	umur := 20      // kotak ini sekarang khusus untuk bilangan bulat
	umur = 25       // boleh
	umur = "dua puluh"  // DITOLAK
```

Error-nya kira-kira:

```
cannot use "dua puluh" (untyped string constant) as int value in assignment
```

Sekali sebuah kotak ditetapkan untuk `int`, ia tidak akan pernah bisa menampung teks. Titik.

**Kenapa dibuat seketat ini?** Karena mayoritas bug di aplikasi nyata lahir dari data yang tipenya tidak sesuai harapan — angka yang ternyata teks, teks yang ternyata kosong. Go memilih menolaknya di tahap kompilasi, sebelum sempat jadi masalah.

> **Kalau kamu datang dari PHP:** di PHP `$umur = 20;` lalu `$umur = "dua puluh";` sah-sah saja. Fleksibel, tapi artinya kamu tidak pernah benar-benar yakin isi sebuah variabel tanpa memeriksanya. Di Go, compiler yang menjamin.

### `string` — teks

```go
	var a string = "Halo"
	var b string = ""      // teks kosong, tetap sebuah string

	fmt.Printf("%q %d\n", a, len(a))   // "Halo" 4
```

`len()` menghitung panjang. Semua teks ditulis di antara **kutip dua**.

**Kutip satu bukan untuk teks di Go.** `'A'` adalah satu karakter (tipe `rune`), bukan string. Ini beda dari banyak bahasa lain, dan sumber kebingungan di awal.

```go
	var huruf rune = 'A'      // satu karakter — kutip SATU
	var kata string = "A"     // teks — kutip DUA
```

### `int` — bilangan bulat

```go
	var a int = 42
	var b int = -17

	fmt.Println(a, b)
```

Go sebenarnya punya banyak jenis bilangan bulat: `int8`, `int16`, `int32`, `int64`, dan versi tanpa negatif (`uint8` dan seterusnya). Bedanya seberapa besar angka yang muat.

**Untuk sekarang, pakai `int` saja.** Itu ukuran bawaan yang cocok untuk hampir semua keperluan. Jenis lain baru relevan saat kamu berurusan dengan hal yang sangat spesifik.

### `float64` — bilangan desimal

```go
	var harga float64 = 15750.5

	fmt.Printf("%.2f\n", harga)   // 15750.50
```

Angka `64` menunjukkan tingkat ketelitiannya. Ada juga `float32`, tapi **pakai `float64`** — itu bawaan Go dan yang dipakai hampir di mana-mana.

Sekarang bagian yang mengejutkan:

```go
	fmt.Println(0.1 + 0.2)              // 0.30000000000000004
	fmt.Println(0.1+0.2 == 0.3)         // false
```

**Ini bukan bug Go.**

Penjelasannya: komputer menyimpan angka dalam basis 2 (hanya 0 dan 1), dan sebagian pecahan tidak bisa dinyatakan persis dalam basis 2.

Kamu sudah kenal masalah ini sebenarnya. Coba tulis 1/3 dalam desimal: 0.3333... tidak pernah selesai. Kamu harus memotongnya, dan hasilnya tidak lagi persis 1/3.

Komputer mengalami hal yang sama dengan 0.1, di basis yang berbeda. Ia menyimpan sesuatu yang *sangat dekat* dengan 0.1 tapi tidak persis. Saat dijumlahkan, selisih kecil itu muncul ke permukaan.

Ini terjadi di **semua** bahasa pemrograman.

> **Konsekuensi praktis: jangan pernah menyimpan uang sebagai `float64`.**
>
> Untuk Rupiah, pakai `int` — rupiah praktis tidak punya pecahan, jadi ini mudah.
>
> Untuk mata uang bersen, simpan dalam satuan sen: `1050` untuk $10.50.
>
> Kenapa serius? Karena selisih 0,00000000000004 per transaksi terdengar tidak berarti — sampai kamu punya sepuluh ribu transaksi dan laporan keuanganmu tidak balance, lalu kamu menghabiskan tiga hari mencari ke mana uangnya pergi.

### `bool` — benar atau salah

```go
	var sudahLogin bool = true
	var sudahBayar bool = false

	fmt.Println(sudahLogin, sudahBayar)   // true false
```

Hanya dua kemungkinan nilai. Kelihatan terlalu sederhana untuk berguna, tapi justru inilah yang membuat program bisa mengambil keputusan — dan itu seluruh isi Modul 02.

**Satu aturan Go yang tegas:** hanya `bool` yang boleh dipakai sebagai kondisi. Angka tidak bisa dianggap benar/salah.

```go
	if 1 {              // DITOLAK: non-boolean condition in if statement
		fmt.Println("halo")
	}
```

Di banyak bahasa lain, `1` dianggap "benar" dan `0` dianggap "salah". Go menolak konsep itu. Kondisi harus benar-benar `bool`, tidak ada tafsir.

### `rune` dan `byte` — untuk nanti

Dua tipe yang akan kamu temui namanya, jadi lebih baik dikenalkan sekarang meski belum dipakai:

- **`byte`** — satu byte data (angka 0–255)
- **`rune`** — satu karakter Unicode, termasuk huruf beraksen dan emoji

Kita bahas lengkap saat mengolah teks. Untuk sekarang cukup tahu keduanya ada.

### Melihat tipe sebuah nilai

```go
	nilai := 42

	fmt.Printf("%v punya tipe %T\n", nilai, nilai)
	// 42 punya tipe int
```

`%T` adalah alat diagnosis utamamu. Setiap kali kode berperilaku aneh dan kamu tidak yakin apa isi sebuah variabel, cetak tipenya.

---

## 8. Go tidak akan mengonversi tipe untuk kamu

Ini bagian yang paling sering membuat pendatang baru frustrasi di hari pertama. Mari kita hadapi langsung.

```go
package main

import "fmt"

func main() {
	var a int = 5
	var b float64 = 2.5

	fmt.Println(a + b)
}
```

Ini **ditolak**:

```
invalid operation: a + b (mismatched types int and float64)
```

Menjumlahkan bilangan bulat dengan bilangan desimal — hal yang paling wajar di dunia — ditolak Go.

Reaksi pertama biasanya "ini berlebihan". Tapi ada alasannya.

Kalau `int` dan `float64` boleh dicampur, Go harus memutuskan hasilnya jadi apa. Kalau jadi `int`, angka di belakang koma hilang diam-diam. Kalau jadi `float64`, kamu diam-diam pindah ke tipe yang punya masalah ketelitian tadi.

Go menolak menebak. Ia memintamu menyatakan maksudmu.

### Konversi eksplisit

```go
	var a int = 5
	var b float64 = 2.5

	fmt.Println(float64(a) + b)      // 7.5
```

`float64(a)` berarti "ambil nilai `a`, perlakukan sebagai `float64`". Bentuknya seperti memanggil fungsi: `tipe(nilai)`.

Bisa juga ke arah sebaliknya:

```go
	var harga float64 = 15750.9

	fmt.Println(int(harga))   // 15750
```

**Perhatikan: `int()` memotong, bukan membulatkan.** 15750.9 menjadi 15750, bukan 15751. Ini penting untuk perhitungan uang — memotong berarti kamu kehilangan rupiah di setiap transaksi.

### Kejutan: pembagian bilangan bulat

Ini jebakan yang pasti menggigitmu suatu saat, jadi lebih baik sekarang:

```go
	a := 7
	b := 2

	fmt.Println(a / b)   // 3
```

**Bukan 3.5.** Karena `a` dan `b` keduanya `int`, Go melakukan pembagian bilangan bulat: hasilnya dipotong, sisanya dibuang.

Untuk mendapat 3.5, salah satunya harus `float64`:

```go
	fmt.Println(float64(a) / float64(b))   // 3.5
```

Kapan ini jadi bug nyata? Saat menghitung rata-rata atau persentase:

```go
	benar := 7
	total := 10

	fmt.Println(benar / total * 100)                        // 0    ← salah!
	fmt.Println(float64(benar) / float64(total) * 100)      // 70   ← benar
```

Baris pertama menghasilkan **0**, bukan 70. Karena `7 / 10` dalam bilangan bulat adalah `0`, lalu `0 * 100` tetap `0`.

Programnya jalan tanpa error. Hasilnya saja yang salah — jenis bug yang paling sulit ditemukan.

### Teks tidak bisa dijumlahkan dengan angka

```go
	umur := 20

	fmt.Println("Umur: " + umur)
	// invalid operation: "Umur: " + umur (mismatched types untyped string and int)
```

Untuk menggabungkannya, ada dua cara:

```go
	fmt.Println("Umur:", umur)              // paling mudah
	fmt.Printf("Umur: %d\n", umur)          // kalau butuh format khusus
```

Ada juga `strconv.Itoa(umur)` untuk benar-benar mengubah angka jadi teks, tapi untuk sekadar mencetak, dua cara di atas lebih tepat.

---

## 9. Konstanta — nilai yang tidak boleh berubah

Kadang kamu punya nilai yang seharusnya tetap selamanya: nama aplikasi, tarif pajak, batas maksimal.

```go
package main

import "fmt"

const NamaApp = "Jasaq"
const TarifPPN = 0.11

func main() {
	fmt.Println(NamaApp, TarifPPN)

	// NamaApp = "lain"   ← ditolak: cannot assign to NamaApp
}
```

Beberapa sekaligus:

```go
const (
	NamaApp   = "Jasaq"
	Versi     = "1.0.0"
	MaxUpload = 5_000_000
)
```

(Garis bawah di angka itu hanya bantuan untuk mata manusia. Go mengabaikannya. `5_000_000` sama dengan `5000000`, tapi jauh lebih mudah dibaca — coba hitung nolnya di versi kedua.)

**Kenapa repot-repot pakai konstanta?** Dua alasan praktis:

1. **Compiler menjagamu.** Kalau ada kode yang tanpa sengaja mengubahnya, programmu tidak akan jalan. Kesalahan tertangkap, bukan menjadi bug misterius.
2. **Satu tempat untuk mengubah.** Kalau tarif PPN naik, kamu mengubah satu baris — bukan mencari 30 tempat yang menulis `0.11` dan berharap tidak ada yang terlewat.

### `iota` — penomoran otomatis

Ada alat bantu khas Go untuk membuat daftar bernomor:

```go
const (
	Minggu = iota   // 0
	Senin           // 1
	Selasa          // 2
	Rabu            // 3
	Kamis           // 4
	Jumat           // 5
	Sabtu           // 6
)
```

`iota` dimulai dari 0 dan bertambah satu setiap baris. Baris-baris setelahnya tidak perlu ditulis ulang — Go melanjutkannya sendiri.

Ini berguna saat kamu punya sekumpulan pilihan tetap: status pesanan, tingkat akses pengguna, hari dalam seminggu. Kamu memberi nama yang terbaca manusia (`Senin`), sementara program menyimpannya sebagai angka.

---

## 10. Operator — mengolah nilai

### Aritmatika

```go
	a := 10
	b := 3

	fmt.Println(a + b)   // 13
	fmt.Println(a - b)   // 7
	fmt.Println(a * b)   // 30
	fmt.Println(a / b)   // 3   ← ingat: pembagian bilangan bulat
	fmt.Println(a % b)   // 1
```

Yang terakhir perlu penjelasan.

**`%` — modulo, alias sisa pembagian.**

`10 % 3` artinya: "kalau 10 dibagi 3, berapa sisanya?" Jawabannya 1, karena 3 masuk tiga kali (9), sisa 1.

Sekilas terasa jarang berguna. Sebenarnya sangat sering. Yang paling umum: **mengecek ganjil atau genap**.

```go
	angka := 7

	fmt.Println(angka%2 == 0)   // false → ganjil
```

Semua bilangan genap habis dibagi 2 (sisa 0). Semua bilangan ganjil menyisakan 1. Ini cara standar mengecek genap, di semua bahasa pemrograman.

Kegunaan lain yang akan kamu temui: memberi warna selang-seling pada baris tabel, mengecek kelipatan, mengambil digit terakhir sebuah angka (`472 % 10` = `2`).

**Catatan:** `%` hanya bekerja pada bilangan bulat. `7.5 % 2` ditolak compiler.

**Go tidak punya operator pangkat.** Tidak ada `**` seperti di bahasa lain. Untuk pangkat, pakai `math.Pow()` dari package `math`.

### Mengisi sambil menghitung

```go
	x := 10

	x += 5    // sama dengan x = x + 5   → 15
	x -= 3    // 12
	x *= 2    // 24
	x /= 4    // 6

	fmt.Println(x)   // 6
```

Untuk teks juga bisa:

```go
	kalimat := "Halo"
	kalimat += " Dunia"

	fmt.Println(kalimat)   // Halo Dunia
```

### Menambah satu

```go
	i := 5

	i++      // i jadi 6
	i--      // i jadi 5

	fmt.Println(i)
```

**Ada dua batasan khas Go yang perlu kamu tahu:**

**Pertama, tidak ada `++i`.** Hanya `i++` yang ada. Di bahasa lain ada dua bentuk dengan perilaku sedikit berbeda; Go menghapus kerumitan itu.

**Kedua, `i++` adalah perintah tersendiri, bukan nilai.** Jadi ini ditolak:

```go
	fmt.Println(i++)     // syntax error
	j := i++             // syntax error
```

Kamu harus menulisnya sebagai baris sendiri:

```go
	i++
	fmt.Println(i)
```

Di bahasa lain, `i++` bisa diselipkan di tengah ekspresi, dan hasilnya sering membingungkan. Go menutup pintu itu.

### Membandingkan

```go
	fmt.Println(5 > 3)     // true
	fmt.Println(5 < 3)     // false
	fmt.Println(5 >= 5)    // true
	fmt.Println(5 == 5)    // true    ← dua sama dengan
	fmt.Println(5 != 3)    // true
```

**Perhatikan `==` (dua) untuk membandingkan, `=` (satu) untuk mengisi.** Ini beda yang penting.

Hasil perbandingan selalu berupa `bool`. Itu yang nanti dipakai untuk mengambil keputusan di Modul 02.

> ### Go hanya punya satu `==`, dan itu kabar baik
>
> Beberapa bahasa punya dua operator perbandingan yang berbeda — satu yang longgar dan satu yang ketat — karena yang longgar diam-diam mengubah tipe sebelum membandingkan. Itu sumber bug dan bahkan celah keamanan yang terkenal.
>
> Di Go masalah itu tidak ada. Membandingkan dua tipe berbeda bukan menghasilkan jawaban aneh — melainkan **ditolak compiler**:
>
> ```go
> var a int = 5
> var b float64 = 5.0
> fmt.Println(a == b)   // invalid operation: mismatched types int and float64
> ```
>
> Kamu tidak perlu menghafal aturan konversi apa pun. Kalau tipenya beda, Go memberitahumu.

### Logika

Sering satu syarat tidak cukup. "Boleh masuk kalau umurnya cukup **dan** punya tiket."

```go
	umur := 20
	punyaTiket := true

	fmt.Println(umur >= 17 && punyaTiket)   // true
	fmt.Println(umur >= 17 || punyaTiket)   // true
	fmt.Println(!punyaTiket)                // false
```

- **`&&` (dan)** — `true` hanya kalau **kedua** syarat terpenuhi
- **`||` (atau)** — `true` kalau **salah satu** terpenuhi
- **`!` (tidak)** — membalik nilainya

Cara `||` bekerja kadang berbeda dari "atau" dalam percakapan. Kalau saya bilang "ambil teh atau kopi", biasanya maksudnya salah satu saja. Di pemrograman, `||` juga `true` kalau kedua-duanya benar.

**Satu perilaku yang perlu kamu tahu:** Go berhenti mengevaluasi begitu jawabannya sudah pasti. Kalau syarat kiri dari `&&` sudah `false`, bagian kanan tidak pernah dijalankan — hasilnya sudah pasti `false`.

Ini bukan detail sepele; nanti kamu akan sengaja memanfaatkannya untuk mencegah error. Kita bahas saat waktunya.

### Go tidak punya ternary

Beberapa bahasa punya `kondisi ? nilaiA : nilaiB` untuk memilih satu dari dua nilai dalam satu baris. **Go sengaja tidak menyediakannya.**

Alasan resminya: bentuk itu mudah disalahgunakan menjadi kode bertumpuk yang tidak terbaca. Di Go, tulis `if` biasa — yang kita bahas lengkap di Modul 02.

---

## 11. Sedikit lebih dalam soal teks

Ada dua hal tentang `string` yang lebih baik kamu tahu sekarang, karena keduanya sering mengejutkan.

### `len()` menghitung byte, bukan huruf

```go
	fmt.Println(len("Halo"))    // 4
	fmt.Println(len("naïve"))   // 6  ← lima huruf, enam byte
```

Kata "naïve" punya lima huruf, tapi `len` bilang 6. Karena huruf `ï` membutuhkan **dua byte** untuk disimpan.

Untuk teks Indonesia dan Inggris biasa, ini jarang jadi masalah — hampir semua hurufnya satu byte. Tapi begitu ada emoji atau huruf beraksen, angkanya melenceng.

Cara menghitung huruf yang sebenarnya melibatkan `rune`, dan kita bahas nanti. Untuk sekarang cukup ingat: **`len` pada teks memberi jumlah byte.**

### Teks tidak bisa diubah sebagian

```go
	nama := "Halo"

	nama[0] = 'h'   // ditolak: cannot assign to nama[0]
```

Di Go, isi sebuah string **tidak bisa diubah** setelah dibuat. Kalau kamu butuh versi yang berbeda, kamu membuat string baru:

```go
	nama := "Halo"
	nama = "halo"     // ini bukan mengubah, ini mengganti isi kotak

	fmt.Println(nama)
```

Membaca satu posisi tetap boleh:

```go
	nama := "Halo"

	fmt.Println(nama[0])            // 72   ← angka, bukan huruf!
	fmt.Printf("%c\n", nama[0])     // H
```

`nama[0]` memberi **byte**, dan byte itu ditampilkan sebagai angka. 72 adalah kode untuk huruf H. Pakai `%c` untuk menampilkannya sebagai karakter.

Ini akan lebih masuk akal setelah kita membahas `rune` dan `byte` lebih lengkap. Untuk sekarang cukup: jangan kaget kalau mengambil satu karakter dari string malah memberi angka.

---

## 12. Huruf besar di awal nama itu punya arti

Ini aturan Go yang tidak ada di kebanyakan bahasa lain, dan kamu sudah memakainya sejak program pertama.

```go
	fmt.Println("halo")
	     ↑
	     huruf P besar
```

**Di Go, huruf pertama sebuah nama menentukan siapa yang boleh memakainya:**

- **Huruf besar** (`Println`, `NamaApp`) → bisa dipakai dari luar package. Istilahnya *exported*.
- **Huruf kecil** (`nama`, `hitungTotal`) → hanya bisa dipakai di dalam package itu sendiri.

Analoginya seperti ruangan di kantor. Yang berhuruf besar adalah ruang rapat — siapa pun boleh masuk. Yang berhuruf kecil adalah laci pribadi di mejamu — hanya untuk keperluan internal.

`fmt.Println` berhuruf besar karena package `fmt` memang bermaksud kamu memakainya. Kalau ada fungsi di dalam `fmt` yang berhuruf kecil, kamu tidak bisa menyentuhnya sama sekali.

**Untuk sekarang praktisnya:** semua variabel di dalam `func main` kamu tulis huruf kecil. Aturan ini baru benar-benar terasa saat kamu mulai membuat package sendiri.

Tapi mulai sekarang kamu tahu kenapa `fmt.Println` huruf P-nya besar — dan kenapa `fmt.println` tidak akan pernah ditemukan.

---

## 13. Membaca pesan error tanpa panik

Kamu akan sering ditolak compiler. Ini keterampilan yang membedakan orang yang bisa maju sendiri dari yang selalu mentok — dan ini bisa dipelajari.

### Bentuk pesan error Go

```
./01-halo.go:8:6: declared and not used: nama
```

Pecah jadi tiga bagian:

```
./01-halo.go : 8 : 6 : declared and not used: nama
     │          │   │          │
     │          │   │          └── apa masalahnya
     │          │   └───────────── kolom (karakter ke berapa)
     │          └───────────────── baris ke berapa
     └──────────────────────────── file mana
```

**Baca dari kiri ke kanan: file mana → baris berapa → apa masalahnya.**

Pesan error Go relatif ramah dibanding banyak bahasa lain — biasanya langsung menyebutkan nama variabel atau tipe yang bermasalah. Bacalah sampai selesai, jangan cuma melihat sekilas lalu panik.

### Error yang akan sering kamu temui

Berikut yang paling umum di minggu pertama, beserta artinya. (Kata-kata persisnya bisa sedikit berbeda antar versi Go.)

**`declared and not used: nama`**
Kamu membuat variabel lalu tidak memakainya. Pakai atau hapus.

**`"os" imported and not used`**
Kamu mengambil package lalu tidak memakainya. VS Code biasanya menghapusnya otomatis saat menyimpan.

**`undefined: fmt`**
Kamu memakai sesuatu yang tidak dikenal Go. Biasanya: lupa `import`, atau salah ketik nama.

**`invalid operation: a + b (mismatched types int and float64)`**
Kamu mencampur dua tipe berbeda. Konversi salah satunya: `float64(a) + b`.

**`cannot use "20" (untyped string constant) as int value`**
Kamu memasukkan teks ke kotak yang khusus untuk angka. Periksa tanda kutipnya — mungkin kamu menulis `"20"` padahal maksudnya `20`.

**`syntax error: unexpected ...`**
Ada yang salah struktur — kurung kurawal belum ditutup, kutip belum ditutup. Periksa baris yang disebut **dan baris sebelumnya**.

**`no new variables on left side of :=`**
Kamu memakai `:=` untuk variabel yang sudah ada. Ganti dengan `=`.

**`non-declaration statement outside function body`**
Kamu memakai `:=` di luar fungsi. Ganti dengan `var`.

### Kebiasaan yang menolong

**Perbaiki error paling atas dulu, lalu jalankan lagi.**

Compiler sering menampilkan beberapa error sekaligus, dan yang di bawah biasanya **akibat** dari yang di atas. Satu kurung yang belum ditutup bisa memunculkan lima pesan error yang terlihat tidak berhubungan.

Jangan mencoba memperbaiki semuanya sekaligus. Perbaiki yang pertama, jalankan lagi, lihat apa yang tersisa. Sering kali empat error lainnya ikut hilang sendiri.

---

## 14. Rangkuman

| Yang kamu pelajari | Intinya |
|---|---|
| `package main` | Menandakan ini program yang bisa dijalankan |
| `func main()` | Titik awal program |
| `import "fmt"` | Mengambil package untuk cetak-mencetak |
| `fmt.Println` | Cetak + pindah baris, otomatis beri spasi antar nilai |
| `fmt.Printf` | Cetak dengan format. **Tidak** otomatis pindah baris |
| `%v` `%d` `%s` `%.2f` `%T` | Kode format yang paling sering dipakai |
| `var x int = 5` | Membuat variabel, lengkap |
| `x := 5` | Cara singkat. Hanya di dalam fungsi |
| Zero value | Variabel tanpa isi otomatis `0`, `""`, atau `false` |
| Tipe permanen | Sekali `int`, selamanya `int` |
| `float64(a)` | Konversi tipe — Go tidak pernah melakukannya sendiri |
| `7 / 2` = `3` | Pembagian bilangan bulat memotong sisanya |
| `%` | Sisa pembagian. `n % 2 == 0` → genap |
| `i++` | Perintah tersendiri, tidak bisa diselipkan ke ekspresi |
| `==` vs `=` | Membandingkan vs mengisi |
| Huruf besar di awal | Bisa dipakai dari luar package |
| `_` | Buang nilai yang sengaja tidak dipakai |

---

## 15. Kesalahan yang paling sering terjadi

Bukan untuk dihafal — untuk dilihat lagi saat kodemu bermasalah.

| Gejala | Kemungkinan penyebab |
|---|---|
| `declared and not used` | Variabel dibuat tapi tidak dipakai. Pakai atau hapus |
| Semua output menempel satu baris | Lupa `\n` di akhir `Printf` |
| `mismatched types` | Mencampur `int` dan `float64`. Konversi salah satunya |
| Rata-rata atau persentase hasilnya `0` | Pembagian bilangan bulat. Bungkus dengan `float64()` |
| `no new variables on left side of :=` | Variabelnya sudah ada. Pakai `=` |
| `non-declaration statement outside function body` | `:=` dipakai di luar fungsi. Pakai `var` |
| `undefined: fmt` | Lupa `import "fmt"` |
| `fmt.println` tidak ditemukan | Huruf P harus besar |
| Mengambil `nama[0]` malah dapat angka | Itu byte. Pakai `%c` untuk melihat hurufnya |
| Total uang meleset sedikit | Pakai `float64` untuk uang. Ganti ke `int` |
| Kode berubah sendiri saat disimpan | Itu `gofmt` merapikan. Normal, biarkan |

---

## Langkah berikutnya

Buka `SOAL.md`.

Ada soal prediksi output, soal menulis kode, dan soal memperbaiki kode yang ditolak compiler. Yang terakhir itu penting — sebagian besar waktu belajarmu di minggu pertama akan dihabiskan membaca penolakan compiler, jadi lebih baik dilatih dengan sengaja.

Dua pengingat:

**Kerjakan dulu, baru buka kunci.** Minimal 20 menit mencoba, dan kodemu sudah dijalankan. Melihat kunci lebih awal membuatmu belajar *membaca* kode, bukan *menulis* kode — dan yang dinilai saat interview adalah yang kedua.

**Kalau mentok lebih dari 30 menit, tanya saya.** Mentok itu wajar. Mentok berjam-jam tanpa kemajuan itu pemborosan waktu yang tidak mengajarkan apa-apa.

Simpan semua jawabanmu di folder `latihan/`.
