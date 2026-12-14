# Kunci Jawaban Modul 01 — Go

> ⛔ **Berhenti.** Kalau kamu belum mengerjakan `SOAL.md` sampai selesai dan menjalankan kodenya, tutup file ini.
>
> Membaca kunci lebih dulu terasa produktif tapi tidak membentuk kemampuan apa pun.

---

> ### ⚠️ Catatan kejujuran soal file ini
>
> Kunci jawaban PHP di folder sebelah saya susun dengan **menjalankan** tiap kodenya di komputermu, lalu menyalin outputnya. Untuk Go saya belum bisa melakukan itu — Go belum terpasang saat file ini ditulis.
>
> Jadi output di bawah ini saya turunkan dengan hati-hati dari aturan bahasa Go, bukan dari hasil eksekusi. Saya cukup yakin, tapi **kalau ada satu saja yang berbeda dengan hasil di komputermu, hasil komputermu yang benar** — bukan file ini.
>
> Kalau menemukan perbedaan, laporkan ke saya. Setelah Go terpasang, bilang **"Go sudah terpasang, verifikasi kunci Modul 01"** dan saya akan menjalankan semuanya lalu memperbaiki yang meleset.

---

## BAGIAN A — Prediksi Output

### A1
```
3
```
**Bisa dikompilasi.** Tapi hasilnya bukan 3.5.

`a` dan `b` keduanya `int`, jadi Go melakukan pembagian bilangan bulat — sisanya dibuang, bukan dibulatkan. `7 / 2` = 3 sisa 1, dan sisanya hilang.

Untuk mendapat 3.5:
```go
fmt.Println(float64(a) / float64(b))   // 3.5
```

### A2
```
0 0 false
""
```
**Bisa dikompilasi.** Tidak ada satu pun variabel yang diisi, tapi semuanya punya nilai — inilah *zero value*.

Perhatikan `harga` yang bertipe `float64` tercetak sebagai `0`, bukan `0.0`. `Println` menampilkan angka desimal dalam bentuk paling ringkas.

Dan perhatikan kenapa `nama` dicetak terpisah dengan `%q`: kalau ikut di `Println`, string kosong tidak terlihat sama sekali — kamu hanya akan melihat spasi ekstra dan bertanya-tanya apakah variabelnya ada. `%q` menampilkannya sebagai `""` sehingga jelas.

### A3
```
DITOLAK COMPILER
```
```
invalid operation: a + b (mismatched types int and float64)
```

Menjumlahkan `int` dengan `float64` — hal paling wajar di dunia — ditolak Go.

Alasannya: kalau boleh dicampur, Go harus memutuskan hasilnya jadi apa. Jadi `int`? Angka di belakang koma hilang diam-diam. Jadi `float64`? Kamu diam-diam pindah ke tipe yang punya masalah ketelitian. Go menolak menebak dan memintamu menyatakan maksudmu:

```go
fmt.Println(float64(a) + b)   // 7.5
```

### A4
```
DITOLAK COMPILER
```
```
declared and not used: nama
```

Bukan warning — penolakan total. Programnya tidak jalan sama sekali, bahkan `fmt.Println("Halo")` pun tidak.

Ingat alasannya: variabel menganggur hampir selalu berarti salah ketik di tempat lain, kode yang belum selesai, atau sisa kode lama. Ketiganya bug.

### A5
```
SatuDuaTiga
Empat
```
`Print` tidak menambah baris baru, jadi "Satu" dan "Dua" menempel. Lalu `Println("Tiga")` mencetak "Tiga" — masih di baris yang sama — baru kemudian pindah baris.

Jadi pindah baris itu terjadi **setelah** teksnya, bukan sebelum. Ini yang sering tertukar.

### A6
```
Nilai: 10Nilai: 20
```
**Bisa dikompilasi**, dan inilah kesalahan yang akan paling sering kamu buat minggu ini.

`Printf` **tidak** menambahkan baris baru. Kamu harus menulis `\n` sendiri. Tanpa itu, semua output menempel jadi satu baris — dan biasanya prompt terminalmu ikut menempel di ujungnya, membuat tampilannya makin membingungkan.

Perbaikannya:
```go
fmt.Printf("Nilai: %d\n", 10)
```

### A7
```
72
H
```
`nama[0]` tidak memberi huruf — ia memberi **byte**, dan byte ditampilkan sebagai angka. 72 adalah kode untuk huruf `H`.

Untuk melihatnya sebagai karakter, pakai `%c`.

Kenapa begini? Karena di Go, string sebenarnya adalah **deretan byte**, bukan deretan huruf. Untuk teks Inggris/Indonesia biasa keduanya kebetulan sama, tapi begitu ada huruf beraksen atau emoji, satu huruf bisa memakan beberapa byte — persis yang kamu lihat di A8.

### A8
```
4
6
```
"Halo" — 4 huruf, 4 byte. Cocok.

"naïve" — **5 huruf, tapi 6 byte.** Huruf `ï` membutuhkan dua byte untuk disimpan.

`len()` pada string menghitung **byte**, bukan huruf. Untuk teks Indonesia sehari-hari ini jarang jadi masalah, tapi begitu ada nama dengan huruf beraksen atau emoji, angkanya melenceng.

(Cara menghitung huruf yang sebenarnya melibatkan `rune`, dan kita bahas di modul pengolahan teks.)

### A9
```
0
```
**Ini soal terpenting di Bagian A.**

Kode ini dikompilasi tanpa keluhan sedikit pun. Tidak ada error, tidak ada warning. Dan hasilnya **salah** — seharusnya 70.

Jejaknya:
```
benar / total * 100
7 / 10 * 100
0 * 100          ← 7/10 dalam bilangan bulat adalah 0
0
```

Pembagian bilangan bulat memotong hasilnya menjadi 0 sebelum sempat dikalikan 100.

**Dua cara memperbaiki:**

```go
// Cara 1 — kalikan dulu, baru bagi (tetap int)
fmt.Println(benar * 100 / total)              // 70

// Cara 2 — pakai float64 kalau memang butuh desimal
fmt.Println(float64(benar) / float64(total) * 100)   // 70
```

Cara 1 lebih disukai kalau hasilnya memang harus bilangan bulat: `7 * 100` = 700 dulu, baru `700 / 10` = 70. Tidak ada yang terpotong di tengah jalan.

**Kenapa bug ini berbahaya:** compiler tidak bisa menolongmu. Secara teknis tidak ada yang salah — kamu memang membagi dua `int`, dan Go memberi jawaban yang benar untuk pertanyaan yang kamu ajukan. Masalahnya kamu mengajukan pertanyaan yang salah.

Ini pelajaran yang lebih besar: **compiler menangkap kesalahan tipe, bukan kesalahan berpikir.**

### A10
```
DITOLAK COMPILER
```
```
no new variables on left side of :=
```

`:=` berarti "**buat** variabel baru". Baris kedua mencoba membuat `x` untuk kedua kalinya, padahal sudah ada.

Yang kamu maksud adalah **mengisi ulang**, dan itu memakai `=` biasa:

```go
x := 10
x = 20
fmt.Println(x)   // 20
```

Aturan sederhananya: `:=` sekali di awal, `=` untuk seterusnya.

---

## BAGIAN B — Menulis Kode

### B1 — Biodata

```go
package main

import "fmt"

func main() {
	namaLengkap := "Afird"
	umur := 20
	kota := "Bandung"
	tinggiBadan := 170.5
	sedangMencariKerja := true

	fmt.Printf("=== BIODATA ===\n")
	fmt.Printf("Nama          : %s\n", namaLengkap)
	fmt.Printf("Umur          : %d tahun\n", umur)
	fmt.Printf("Kota          : %s\n", kota)
	fmt.Printf("Tinggi Badan  : %.1f cm\n", tinggiBadan)
	fmt.Printf("Mencari Kerja : %t\n", sedangMencariKerja)

	fmt.Printf("\nTipe: %T, %T, %T, %T, %T\n",
		namaLengkap, umur, kota, tinggiBadan, sedangMencariKerja)
}
```

```
=== BIODATA ===
Nama          : Afird
Umur          : 20 tahun
Kota          : Bandung
Tinggi Badan  : 170.5 cm
Mencari Kerja : true

Tipe: string, int, string, float64, bool
```

**Yang diuji di soal ini:**

- **`tinggiBadan := 170.5` otomatis menjadi `float64`.** Go melihat ada titik desimal dan menyimpulkan tipenya. Kamu tidak perlu menulis `var tinggiBadan float64`.
- **Kode format harus cocok dengan tipenya.** Kalau kamu memakai `%d` untuk `tinggiBadan`, hasilnya bukan error — melainkan tulisan aneh seperti `%!d(float64=170.5)`. Itu cara `Printf` bilang "kamu memberi saya tipe yang tidak cocok". Coba sendiri sekali supaya kamu mengenali bentuknya nanti.
- **Baris terakhir memakai `\n` di depan** untuk memberi satu baris kosong sebagai pemisah.

**Kesalahan umum:** memakai `%s` untuk `sedangMencariKerja`. Untuk `bool`, kodenya `%t`. (`%v` juga jalan — `%v` menerima apa saja.)

---

### B2 — Kalkulator Belanja

```go
package main

import "fmt"

func main() {
	namaBarang := "Keyboard Mekanik"
	hargaSatuan := 450000
	jumlah := 3
	diskonPersen := 10
	ppnPersen := 11

	subtotal := hargaSatuan * jumlah
	diskon := subtotal * diskonPersen / 100
	setelahDiskon := subtotal - diskon
	ppn := setelahDiskon * ppnPersen / 100
	total := setelahDiskon + ppn

	fmt.Printf("Barang         : %s\n", namaBarang)
	fmt.Printf("Subtotal       : Rp %d\n", subtotal)
	fmt.Printf("Diskon %d%%     : Rp %d\n", diskonPersen, diskon)
	fmt.Printf("Setelah diskon : Rp %d\n", setelahDiskon)
	fmt.Printf("PPN %d%%        : Rp %d\n", ppnPersen, ppn)
	fmt.Printf("TOTAL          : Rp %d\n", total)
}
```

```
Barang         : Keyboard Mekanik
Subtotal       : Rp 1350000
Diskon 10%     : Rp 135000
Setelah diskon : Rp 1215000
PPN 11%        : Rp 133650
TOTAL          : Rp 1348650
```

**Jawaban tantangan tambahan:** untuk menampilkan tanda persen, tulis **`%%`**. Satu `%` saja akan dikira awal kode format dan menghasilkan output aneh.

**Kenapa urutan `* 10 / 100` penting?**

Bandingkan dua cara menghitung 10% dari sebuah `int`:

```go
nilai := 1355

fmt.Println(nilai * 10 / 100)   // 135  ← kalikan dulu
fmt.Println(nilai / 100 * 10)   // 130  ← bagi dulu
```

Cara kedua meleset 5. Karena `1355 / 100` dalam bilangan bulat adalah `13` — angka 0,55 hilang — lalu `13 * 10` = 130.

**Kalikan dulu, bagi belakangan.** Dengan begitu pemotongan hanya terjadi sekali di akhir, bukan di tengah jalan.

Di soal ini kebetulan angkanya habis dibagi rata jadi kedua cara memberi hasil sama. Tapi kebiasaannya harus benar sejak sekarang — karena di data nyata, angka jarang sebulat itu.

**Kenapa semuanya `int` dan bukan `float64`?**

Karena ini uang. `float64` menyimpan angka secara mendekati, dan selisih kecil itu menumpuk. Dengan `int`, setiap rupiah tercatat persis.

Ini bukan teori — sistem keuangan sungguhan memang menyimpan uang sebagai bilangan bulat dalam satuan terkecil.

---

### B3 — Konversi Suhu

```go
package main

import "fmt"

func main() {
	celsius := 30.0

	fahrenheit := (celsius * 9 / 5) + 32
	kelvin := celsius + 273.15

	fmt.Printf("%.1f°C = %.1f°F\n", celsius, fahrenheit)
	fmt.Printf("%.1f°C = %.2fK\n", celsius, kelvin)
}
```

```
30.0°C = 86.0°F
30.0°C = 303.15K
```

**Hasil eksperimen mengubah `30.0` menjadi `30`:**

Programnya **ditolak compiler**. Pesannya kira-kira:

```
constant 273.15 truncated to integer
```

Kenapa? Karena `celsius := 30` (tanpa titik desimal) membuat Go menyimpulkan tipenya `int`. Lalu `celsius + 273.15` mencoba menjumlahkan `int` dengan angka desimal — dan Go tidak bisa memasukkan 273.15 ke dalam `int` tanpa membuang 0,15.

**Ini pelajaran penting:** di Go, **`30` dan `30.0` adalah dua hal yang berbeda.**

- `30` → Go menyimpulkan `int`
- `30.0` → Go menyimpulkan `float64`

Satu karakter titik menentukan tipe variabelmu untuk selamanya. Kalau kamu tahu sebuah nilai akan dipakai dalam perhitungan desimal, tulis titiknya — atau nyatakan tipenya secara eksplisit:

```go
var celsius float64 = 30
```

Bentuk ini juga sah dan sering lebih jelas maksudnya.

---

### B4 — Pecah Angka

```go
package main

import "fmt"

func main() {
	angka := 472

	ratusan := angka / 100        // 472 / 100 = 4  (sisanya dibuang)
	puluhan := angka / 10 % 10    // 472 / 10 = 47, lalu 47 % 10 = 7
	satuan := angka % 10          // 472 % 10 = 2

	jumlah := ratusan + puluhan + satuan

	fmt.Printf("Angka   : %d\n", angka)
	fmt.Printf("Ratusan : %d\n", ratusan)
	fmt.Printf("Puluhan : %d\n", puluhan)
	fmt.Printf("Satuan  : %d\n", satuan)
	fmt.Printf("Jumlah  : %d\n", jumlah)
}
```

```
Angka   : 472
Ratusan : 4
Puluhan : 7
Satuan  : 2
Jumlah  : 13
```

**Dua pola yang harus kamu kuasai — ini muncul terus di tes teknis:**

- **`n % 10`** → mengambil **digit terakhir**
- **`n / 10`** → **membuang** digit terakhir (karena pembagian bilangan bulat)

Kombinasi keduanya bisa mengambil digit ke berapa pun. Untuk digit puluhan: buang satuannya dulu (`/ 10`), lalu ambil digit terakhir dari sisanya (`% 10`).

Perhatikan bahwa **pembagian bilangan bulat yang tadi menjadi bug di A9, di sini justru yang kita butuhkan.** `472 / 100` memberi `4` persis seperti yang diinginkan.

Ini poin yang lebih besar: pembagian bilangan bulat bukan kelemahan Go. Ia jadi bug hanya ketika kamu lupa itu sedang terjadi.

**Urutan `angka / 10 % 10` dibaca dari kiri:** bagi dulu, baru modulo. `/` dan `%` punya prioritas sama sehingga dikerjakan berurutan. Kalau ragu, pakai kurung: `(angka / 10) % 10`.

---

### B5 — Detik ke Waktu

```go
package main

import "fmt"

func main() {
	totalDetik := 9375

	jam := totalDetik / 3600            // 9375 / 3600 = 2
	menit := (totalDetik % 3600) / 60   // sisa 2175, lalu / 60 = 36
	detik := totalDetik % 60            // 9375 % 60 = 15

	fmt.Printf("%d detik = %d jam %d menit %d detik\n", totalDetik, jam, menit, detik)
	fmt.Printf("Format: %02d:%02d:%02d\n", jam, menit, detik)
}
```

```
9375 detik = 2 jam 36 menit 15 detik
Format: 02:36:15
```

**Perhatikan urutan pengambilan sisa:**

1. Ambil jam penuh: `9375 / 3600` = 2
2. **Sisa** setelah jam diambil: `9375 % 3600` = 2175
3. Dari sisa itu, ambil menit: `2175 / 60` = 36
4. Detik: `9375 % 60` = 15

**Kesalahan umum:** menulis `totalDetik / 60` untuk menit. Itu memberi **total** menit (156), bukan menit setelah jam dikeluarkan.

**Soal `%02d`:** angka `2` berarti "minimal dua digit", dan `0` di depannya berarti "tambali dengan nol, bukan spasi". Jadi `2` menjadi `02`. Tanpa nol itu (`%2d`), hasilnya ` 2` dengan spasi — rapi di tabel, tapi salah untuk format jam.

---

### B6 — Penjelajah Tipe

```go
package main

import "fmt"

func main() {
	nama := "Afird"
	umur := 20
	tinggi := 170.5
	aktif := true

	var kosongInt int
	var kosongStr string

	fmt.Printf("nama       | nilai: %-8q | tipe: %T\n", nama, nama)
	fmt.Printf("umur       | nilai: %-8v | tipe: %T\n", umur, umur)
	fmt.Printf("tinggi     | nilai: %-8v | tipe: %T\n", tinggi, tinggi)
	fmt.Printf("aktif      | nilai: %-8v | tipe: %T\n", aktif, aktif)
	fmt.Printf("kosongInt  | nilai: %-8v | tipe: %T\n", kosongInt, kosongInt)
	fmt.Printf("kosongStr  | nilai: %-8q | tipe: %T\n", kosongStr, kosongStr)
}
```

```
nama       | nilai: "Afird"  | tipe: string
umur       | nilai: 20       | tipe: int
tinggi     | nilai: 170.5    | tipe: float64
aktif      | nilai: true     | tipe: bool
kosongInt  | nilai: 0        | tipe: int
kosongStr  | nilai: ""       | tipe: string
```

**Yang harus kamu perhatikan di dua baris terakhir:**

`kosongInt` dan `kosongStr` tidak pernah diisi apa pun. Tapi keduanya **punya nilai** dan **punya tipe**. Itulah *zero value*.

Ini berbeda dari banyak bahasa lain, di mana variabel yang belum diisi berisi sesuatu yang tidak jelas atau menyebabkan error. Di Go, setiap variabel selalu punya nilai yang bisa diandalkan sejak detik pertama.

**Sisi lain yang perlu kamu waspadai:** kalau programmu menampilkan `0` padahal seharusnya ada angka, kemungkinan besar ada nilai yang lupa kamu isi. Zero value tidak mencegah bug — ia hanya membuat bugnya lebih mudah ditebak, karena kamu tahu persis nilai apa yang muncul.

**Bonus — `%-8v` itu apa?**

Angka `8` berarti "pakai ruang selebar 8 karakter", dan tanda `-` berarti "rata kiri". Itu yang membuat kolom `| tipe:` sejajar rapi.

Kalau kamu menulis `%v` biasa tanpa itu, hasilnya tetap benar — hanya kolomnya bergerigi. Bukan kesalahan.

---

### B7 — Luas Lingkaran

```go
package main

import (
	"fmt"
	"math"
)

func main() {
	jariJari := 7.0

	luas := math.Pi * jariJari * jariJari
	keliling := 2 * math.Pi * jariJari

	fmt.Printf("Jari-jari : %.2f\n", jariJari)
	fmt.Printf("Luas      : %.2f\n", luas)
	fmt.Printf("Keliling  : %.2f\n", keliling)
}
```

```
Jari-jari : 7.00
Luas      : 153.94
Keliling  : 43.98
```

**Soal bentuk `import` berkurung:**

```go
import (
	"fmt"
	"math"
)
```

Untuk lebih dari satu package, bentuk ini yang dipakai. Kamu **boleh** menulis dua baris `import "fmt"` dan `import "math"` terpisah, tapi tidak ada yang melakukannya — dan `gofmt` akan menggabungkannya sendiri saat kamu menyimpan.

**Kenapa `math.Pi` dan bukan `3.14`?**

Tiga alasan:

1. **Lebih teliti.** `math.Pi` punya belasan angka di belakang koma. `3.14` hanya dua, dan kesalahannya menumpuk di perhitungan berantai.
2. **Lebih jelas maksudnya.** Pembaca kodemu langsung tahu itu π, bukan angka ajaib yang entah dari mana.
3. **Satu tempat untuk semua.** Tidak ada risiko kamu menulis `3.14` di satu tempat dan `3.14159` di tempat lain.

Perhatikan huruf P besar pada `math.Pi` — sesuai aturan yang kita bahas di bagian 12 materi: yang berhuruf besar bisa dipakai dari luar package.

**Yang bisa kamu jelajahi di `math`:**

```go
fmt.Println(math.Sqrt(16))     // 4      akar kuadrat
fmt.Println(math.Pow(2, 10))   // 1024   pangkat
fmt.Println(math.Abs(-5.5))    // 5.5    nilai mutlak
fmt.Println(math.Round(3.7))   // 4      pembulatan
fmt.Println(math.Max(3, 7))    // 7      yang terbesar
```

**Catatan:** semua fungsi ini bekerja dengan `float64`. Kalau kamu punya `int`, konversi dulu: `math.Sqrt(float64(n))`.

Di sinilah `math.Pow` menjawab pertanyaan dari materi — Go tidak punya operator pangkat seperti `**`, jadi inilah gantinya.

---

## BAGIAN C — Perbaiki Kode yang Ditolak

### C1 — Variabel menganggur

**Error:**
```
./soal-c1.go:7:2: declared and not used: umur
```

**Penyebab:** `umur` dibuat tapi tidak pernah dipakai.

**Perbaikan — dua pilihan, keduanya sah:**

```go
// Pilihan 1: pakai variabelnya
fmt.Println("Halo", nama, "umur", umur)

// Pilihan 2: hapus barisnya
// umur := 20   ← dihapus
```

Pilih yang sesuai maksudmu. Kalau `umur` memang tidak dibutuhkan, hapus — jangan memaksakan memakainya hanya untuk menyenangkan compiler.

**Yang tidak boleh dilakukan:** menuliskan `_ = umur` supaya compiler diam. Itu membungkam peringatan yang benar. `_` dipakai untuk situasi lain, yang akan kamu temui di Modul 02.

---

### C2 — Import hilang

**Error:**
```
./soal-c2.go:4:2: undefined: fmt
```

**Penyebab:** `fmt` dipakai tapi tidak pernah diimpor. Go tidak menyediakan apa pun secara otomatis — kamu harus mengambil yang kamu butuhkan.

**Perbaikan:**
```go
package main

import "fmt"

func main() {
	fmt.Println("Halo")
}
```

**Catatan praktis:** ini jarang terjadi kalau extension Go sudah aktif, karena VS Code otomatis menambahkan import saat kamu mengetik `fmt.` dan menyimpan file. Kalau kamu harus menambahkannya manual terus-menerus, periksa apakah `gopls` benar-benar terpasang (lihat Modul 00 bagian 4.2).

---

### C3 — `:=` di luar fungsi

**Error:**
```
./soal-c3.go:5:10: syntax error: non-declaration statement outside function body
```

**Penyebab:** `:=` hanya boleh dipakai **di dalam** sebuah fungsi. Di luar fungsi, Go hanya menerima deklarasi resmi: `var`, `const`, `func`, `type`, `import`.

**Perbaikan:**
```go
package main

import "fmt"

var namaApp = "Jasaq"

func main() {
	fmt.Println(namaApp)
}
```

**Kenapa aturannya begitu?** Bagian di luar fungsi adalah "daftar isi" programmu — pengumuman tentang apa saja yang ada. `:=` adalah perintah yang dijalankan, dan perintah harus punya tempat untuk dijalankan, yaitu di dalam fungsi.

Untuk nilai yang tidak akan berubah, `const` bahkan lebih tepat di sini:

```go
const namaApp = "Jasaq"
```

---

### C4 — Mencampur `int` dan `float64`

**Error:**
```
invalid operation: hargaSatuan * diskon (mismatched types int and float64)
```

**Penyebab:** `hargaSatuan := 15000` menjadi `int`, sedangkan `diskon := 0.15` menjadi `float64`. Go menolak mengalikannya.

**Perbaikan 1 — konversi:**
```go
potongan := float64(hargaSatuan) * diskon
fmt.Println(potongan)   // 2250
```

**Perbaikan 2 — dan ini yang sebenarnya lebih tepat:**

Ini uang. Jangan bawa ke `float64` sama sekali. Nyatakan diskon sebagai persen dalam bentuk `int`:

```go
hargaSatuan := 15000
diskonPersen := 15

potongan := hargaSatuan * diskonPersen / 100

fmt.Println(potongan)   // 2250
```

Hasilnya sama, tapi tidak pernah menyentuh `float64` — jadi tidak ada risiko selisih ketelitian yang menumpuk.

**Pelajarannya:** ketika compiler menolak karena tipe tidak cocok, jangan langsung menambahkan konversi supaya diam. Tanyakan dulu: **apakah tipe yang saya pilih memang sudah tepat?** Cukup sering, penolakan compiler sedang menunjukkan kesalahan rancangan, bukan sekadar kesalahan ketik.

---

### C5 — Dua kesalahan sekaligus

**Kesalahan 1 — huruf kecil:**
```
./soal-c5.go:9:6: undefined: fmt.println
```

Harus `fmt.Println` dengan **P besar**. Ingat aturan dari bagian 12 materi: hanya nama berhuruf besar yang bisa dipakai dari luar package. `println` huruf kecil tidak akan pernah ditemukan.

(Versi Go yang lebih lama memberi pesan berbeda: `cannot refer to unexported name fmt.println`. Artinya sama.)

**Kesalahan 2 — menggabung teks dengan angka:**
```
invalid operation: "Umur saya " + umur (mismatched types untyped string and int)
```

Operator `+` bisa menggabungkan dua string, dan bisa menjumlahkan dua angka. Tapi tidak bisa mencampur keduanya.

**Perbaikan — tiga cara, semuanya benar:**

```go
// Cara 1: paling mudah — biarkan Println yang mengurus
fmt.Println("Umur saya", umur)

// Cara 2: kalau butuh format khusus
fmt.Printf("Umur saya %d\n", umur)

// Cara 3: benar-benar mengubah angka jadi teks
import "strconv"
fmt.Println("Umur saya " + strconv.Itoa(umur))
```

Cara 1 dan 2 yang kamu pakai sehari-hari. Cara 3 baru diperlukan kalau kamu benar-benar butuh hasilnya sebagai satu string utuh — misalnya untuk disimpan ke variabel.

(`strconv.Itoa` = *integer to ASCII*, nama peninggalan sejarah dari bahasa C.)

---

### C6 — Kode yang jalan tapi salah

**Output saat ini:**
```
Tingkat kelulusan: 0%
```

Seharusnya 45%.

**Penyebab:** pembagian bilangan bulat, persis seperti A9.

```
jumlahLulus / jumlahSiswa * 100
18 / 40 * 100
0 * 100            ← 18/40 dalam bilangan bulat adalah 0
0
```

**Perbaikan 1 — kalikan dulu:**
```go
persentase := jumlahLulus * 100 / jumlahSiswa
// 18 * 100 = 1800, lalu 1800 / 40 = 45
fmt.Printf("Tingkat kelulusan: %d%%\n", persentase)   // 45%
```

**Perbaikan 2 — kalau butuh angka di belakang koma:**
```go
persentase := float64(jumlahLulus) / float64(jumlahSiswa) * 100
fmt.Printf("Tingkat kelulusan: %.1f%%\n", persentase)   // 45.0%
```

Perhatikan kode formatnya ikut berubah dari `%d` menjadi `%.1f`. Kalau kamu mengubah tipe tapi lupa mengubah kode formatnya, hasilnya bukan error — melainkan tulisan aneh seperti `%!d(float64=45)`.

**Jawaban pertanyaan: kenapa compiler diam saja?**

Karena secara teknis **tidak ada yang salah**. Semua variabelnya `int`, dan membagi `int` dengan `int` adalah operasi yang sepenuhnya sah. Go memberi jawaban yang benar untuk pertanyaan yang kamu ajukan — masalahnya kamu mengajukan pertanyaan yang salah.

> **Ini pelajaran terpenting dari seluruh Bagian C:**
>
> **Compiler menangkap kesalahan tipe. Compiler tidak menangkap kesalahan berpikir.**
>
> Go akan menyelamatkanmu dari banyak hal — tapi tidak dari logika yang keliru. Untuk itu kamu butuh menguji kodemu dengan angka yang kamu tahu jawabannya, dan nanti, menulis test otomatis.

---

## BAGIAN D — Tes Pemahaman

Bandingkan dengan jawabanmu. **Yang dinilai bukan kesamaan kata**, tapi apakah inti konsepnya kamu tangkap.

**1. Compile error vs runtime error?**
*Compile error* ketahuan saat kode diperiksa, sebelum program jalan sama sekali — misalnya salah tipe atau variabel menganggur. *Runtime error* baru muncul saat program berjalan, misalnya membagi dengan nol. Go punya banyak compile error karena ia memeriksa seluruh kode lebih dulu, dan itu disengaja: kesalahan yang ditangkap compiler tidak pernah sampai ke pengguna.

**2. `package main` dan `func main()`?**
`package main` menandakan file ini bagian dari program yang bisa dijalankan, bukan sekadar library. `func main()` adalah titik awal — Go selalu mulai dari sana. Tanpa keduanya, Go tidak tahu apa yang harus dijalankan.

**3. `var` vs `:=`?**
`:=` lebih singkat dan dipakai di dalam fungsi ketika langsung diisi. `var` dipakai di luar fungsi, ketika ingin membuat variabel tanpa mengisinya, atau ketika tipenya perlu berbeda dari tebakan Go. **`:=` tidak bisa dipakai di luar fungsi.**

**4. Zero value?**
Nilai bawaan yang otomatis diisi Go ke variabel yang tidak kamu isi. `int` → `0`, `string` → `""`, `bool` → `false`. Artinya di Go tidak ada variabel yang isinya tidak jelas.

**5. Kenapa `int + float64` ditolak?**
Karena Go harus memutuskan hasilnya bertipe apa, dan kedua pilihan punya kerugian: jadi `int` berarti membuang desimal diam-diam, jadi `float64` berarti diam-diam pindah ke tipe yang punya masalah ketelitian. Go menolak menebak dan memintamu menyatakan maksud. Untungnya: tidak ada konversi diam-diam yang bisa mengubah hasil perhitunganmu tanpa kamu sadari.

**6. Kenapa `7 / 2` = `3`?**
Karena keduanya `int`, dan pembagian bilangan bulat memotong sisanya. Untuk mendapat `3.5`, konversi dulu: `float64(a) / float64(b)`.

**7. Kenapa `float64` tidak boleh untuk uang?**
Karena komputer menyimpan pecahan dalam basis 2 secara mendekati, bukan persis — sehingga `0.1 + 0.2` tidak sama dengan `0.3`. Selisih kecil itu menumpuk di ribuan transaksi sampai laporan tidak balance. Gantinya: simpan sebagai `int`, dalam satuan terkecil (rupiah, atau sen).

**8. Kenapa variabel menganggur ditolak?**
Karena situasi itu hampir selalu berarti bug: salah ketik nama di tempat lain, kode yang belum selesai, atau sisa kode lama. Go menghentikanmu saat perbaikannya masih sepele. (Soal berlebihan atau bermanfaat — itu pendapatmu sendiri, dan boleh berbeda. Yang penting kamu paham alasannya.)

**9. Huruf besar di awal nama?**
Menandakan nama itu bisa dipakai **dari luar package**-nya (*exported*). Huruf kecil berarti hanya untuk pemakaian internal di dalam package itu sendiri. Karena itu `fmt.Println` huruf P-nya besar — package `fmt` memang bermaksud kamu memakainya.

**10. `Println` vs `Printf`?**
`Println` mencetak nilai apa adanya, menyisipkan spasi antar nilai, dan **otomatis pindah baris**. `Printf` mencetak sesuai format yang kamu atur dengan `%d`, `%s`, dan sejenisnya — tapi **tidak otomatis pindah baris**. Yang paling sering dilupakan: **`\n` di akhir `Printf`**.

---

## Penilaian mandiri

| Capaian | Artinya |
|---|---|
| Bagian A benar 8–10 | Sangat baik. Kamu sudah bisa menjalankan kode Go di kepala |
| Bagian A benar 5–7 | Cukup. Baca ulang bagian yang salah, jangan sekadar menerima kuncinya |
| **A9 atau C6 tidak ketemu sendiri** | Wajar — itu memang jebakan. Tapi pastikan sekarang kamu benar-benar paham kenapa `18 / 40 * 100` = 0 |
| Bagian A benar < 5 | **Ulangi materi bagian 7 dan 8** (tipe data dan konversi). Jangan lanjut — seluruh Modul 02 dibangun di atas pemahaman tipe |

Untuk Tes Pemahaman: kalau ada **satu** nomor yang tidak bisa kamu jawab tanpa mencontek, baca ulang bagian materinya sebelum lanjut.

---

Sudah selesai? Bilang:

> **"Modul Go 01 selesai, koreksi jawaban saya"**

Saya akan membaca file-file di `latihan/`, mengoreksinya, dan menyiapkan Modul 02 — di mana kodemu mulai bisa mengambil keputusan dan mengulang.
