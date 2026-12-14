# Soal Modul 01 — Dasar Go

**Aturan:**

1. Kerjakan **berurutan**. Soal belakang bergantung pada pemahaman soal depan.
2. Simpan tiap jawaban sebagai file terpisah di folder `latihan/`.
3. **Jangan buka `KUNCI.md`** sebelum kodemu kamu jalankan dan kamu lihat hasilnya.
4. Setiap file berdiri sendiri, jadi setiap file butuh kerangka lengkapnya:

```go
package main

import "fmt"

func main() {
	// kode kamu di sini
}
```

> **Catatan soal `go run`:** karena setiap file punya `func main` sendiri, kamu tidak bisa menjalankan seluruh folder sekaligus. Jalankan satu per satu:
>
> ```bash
> go run soal-01.go
> ```
>
> Kalau kamu menjalankan `go run .` dan mendapat error `main redeclared in this block`, itu penyebabnya — Go menemukan banyak `func main` dalam satu folder.

---

## BAGIAN A — Prediksi Dulu, Jalankan Kemudian

Ini bagian terpenting. Tujuannya melatih kamu **menjalankan kode di kepala** — keterampilan yang dipakai setiap hari saat mencari bug.

Untuk Go, ada satu pertanyaan tambahan yang tidak ada di bahasa lain: **apakah kode ini akan dikompilasi sama sekali?**

Buat file `latihan/bagian-a.md`. Untuk tiap soal tulis:

```
A1. Prediksi saya    : ___
    Apakah bisa jalan?: bisa / ditolak compiler
    Hasil sebenarnya  : ___
    Kalau berbeda, kenapa: ___
```

---

**A1.**
```go
a := 7
b := 2
fmt.Println(a / b)
```

**A2.**
```go
var jumlah int
var harga float64
var nama string
var aktif bool

fmt.Println(jumlah, harga, aktif)
fmt.Printf("%q\n", nama)
```

**A3.**
```go
var a int = 5
var b float64 = 2.5
fmt.Println(a + b)
```

**A4.**
```go
nama := "Afird"
fmt.Println("Halo")
```

**A5.**
```go
fmt.Print("Satu")
fmt.Print("Dua")
fmt.Println("Tiga")
fmt.Println("Empat")
```

**A6.**
```go
fmt.Printf("Nilai: %d", 10)
fmt.Printf("Nilai: %d", 20)
```
(Petunjuk: perhatikan apa yang **tidak** ada di kedua baris itu.)

**A7.**
```go
nama := "Halo"
fmt.Println(nama[0])
fmt.Printf("%c\n", nama[0])
```

**A8.**
```go
fmt.Println(len("Halo"))
fmt.Println(len("naïve"))
```
(Hitung dulu hurufnya dengan mata. Cocok atau tidak dengan jawaban Go?)

**A9.**
```go
benar := 7
total := 10
fmt.Println(benar / total * 100)
```
(Ini soal yang paling penting di Bagian A. Kode ini **berhasil dikompilasi**. Apakah hasilnya benar?)

**A10.**
```go
x := 10
x := 20
fmt.Println(x)
```

---

## BAGIAN B — Menulis Kode

Modul ini belum membahas cara membaca ketikan user, jadi semua nilai kamu tulis langsung di dalam kode. Membaca input kita bahas nanti.

### B1 — Biodata (`latihan/soal-01.go`)

Simpan data dirimu dalam variabel, lalu tampilkan rapi memakai `Printf`.

Variabel yang harus ada: `namaLengkap` (string), `umur` (int), `kota` (string), `tinggiBadan` (float64), `sedangMencariKerja` (bool).

Output yang diharapkan:

```
=== BIODATA ===
Nama          : Afird
Umur          : 20 tahun
Kota          : Bandung
Tinggi Badan  : 170.5 cm
Mencari Kerja : true
```

Syarat:
- Gunakan `Printf` untuk semua baris, bukan `Println`
- Tinggi badan ditampilkan dengan **satu** angka di belakang koma
- Tambahkan satu baris terakhir yang menampilkan **tipe** dari setiap variabel memakai `%T`

---

### B2 — Kalkulator Belanja (`latihan/soal-02.go`)

```go
namaBarang := "Keyboard Mekanik"
hargaSatuan := 450000
jumlah := 3
diskonPersen := 10
ppnPersen := 11
```

Hitung dan tampilkan:

```
Barang         : Keyboard Mekanik
Subtotal       : Rp 1350000
Diskon 10%     : Rp 135000
Setelah diskon : Rp 1215000
PPN 11%        : Rp 133650
TOTAL          : Rp 1348650
```

Syarat penting:
- **Semua nilai uang harus bertipe `int`.** Ingat pembahasan `float64` dan uang di materi.
- Jangan memakai `float64` sama sekali di soal ini.

Petunjuk: untuk menghitung 10% dari sebuah `int`, kalikan dulu baru bagi (`nilai * 10 / 100`), jangan sebaliknya. Pikirkan kenapa urutannya penting — jawabannya ada hubungannya dengan pembagian bilangan bulat.

**Tantangan tambahan:** untuk menampilkan tanda `%` di dalam `Printf`, satu tanda persen saja tidak cukup. Cari tahu caranya.

---

### B3 — Konversi Suhu (`latihan/soal-03.go`)

```go
celsius := 30.0
```

Tampilkan:

```
30.0°C = 86.0°F
30.0°C = 303.15K
```

Rumus: `F = (C × 9 / 5) + 32`, `K = C + 273.15`

Syarat:
- `celsius` harus bertipe `float64`
- Tampilkan Celsius dan Fahrenheit dengan satu angka di belakang koma, Kelvin dengan dua

**Setelah berhasil, lakukan eksperimen ini:** ubah `celsius := 30.0` menjadi `celsius := 30` (tanpa `.0`), lalu jalankan lagi. Catat apa yang terjadi dan kenapa.

---

### B4 — Pecah Angka (`latihan/soal-04.go`)

```go
angka := 472
```

Tampilkan tiap digitnya dan jumlahnya:

```
Angka   : 472
Ratusan : 4
Puluhan : 7
Satuan  : 2
Jumlah  : 13
```

Syarat: **hanya gunakan operator aritmatika** (`/` dan `%`). Dilarang mengubah angka menjadi teks.

Ini soal klasik yang menguji pemahaman modulo dan pembagian bilangan bulat. Sering muncul di tes teknis.

---

### B5 — Detik ke Waktu (`latihan/soal-05.go`)

```go
totalDetik := 9375
```

Output:

```
9375 detik = 2 jam 36 menit 15 detik
Format: 02:36:15
```

Petunjuk: `%02d` di dalam `Printf` menampilkan angka dengan minimal dua digit, ditambali nol di depan.

---

### B6 — Penjelajah Tipe (`latihan/soal-06.go`)

Buat enam variabel: satu `string`, satu `int`, satu `float64`, satu `bool`, satu `int` yang **tidak diisi**, dan satu `string` yang **tidak diisi**.

Untuk setiap variabel tampilkan satu baris berisi: nama, nilai, dan tipenya.

Contoh baris:

```
umur       | nilai: 20   | tipe: int
kosongInt  | nilai: 0    | tipe: int
kosongStr  | nilai: ""   | tipe: string
```

Syarat:
- Gunakan `%v` untuk nilai dan `%T` untuk tipe
- Untuk string, gunakan `%q` supaya string kosong terlihat jelas sebagai `""` dan bukan ruang kosong

Perhatikan baik-baik dua variabel yang tidak diisi. Apa yang ditampilkan?

---

### B7 — Luas Lingkaran (`latihan/soal-07.go`)

```go
jariJari := 7.0
```

Tampilkan:

```
Jari-jari : 7.00
Luas      : 153.94
Keliling  : 43.98
```

Rumus: `luas = π × r × r`, `keliling = 2 × π × r`

Syarat: **jangan menulis 3.14 sendiri.** Gunakan `math.Pi` — yang berarti kamu perlu menambahkan `"math"` ke bagian `import`.

Untuk mengimpor dua package sekaligus:

```go
import (
	"fmt"
	"math"
)
```

Ini soal pertama yang memakai package selain `fmt`. Setelah selesai, coba juga `math.Sqrt(16)` dan `math.Pow(2, 10)` untuk melihat apa lagi yang ada di sana.

---

## BAGIAN C — Perbaiki Kode yang Ditolak

Salin tiap kode ke file yang disebutkan, jalankan, **baca pesan errornya**, lalu perbaiki.

Di setiap file, tulis komentar berisi tiga hal: pesan error persisnya, kenapa itu terjadi, dan apa perbaikanmu.

### C1 (`latihan/soal-c1.go`)

```go
package main

import "fmt"

func main() {
	nama := "Afird"
	umur := 20

	fmt.Println("Halo", nama)
}
```

### C2 (`latihan/soal-c2.go`)

```go
package main

func main() {
	fmt.Println("Halo")
}
```

### C3 (`latihan/soal-c3.go`)

```go
package main

import "fmt"

namaApp := "Jasaq"

func main() {
	fmt.Println(namaApp)
}
```

### C4 (`latihan/soal-c4.go`)

```go
package main

import "fmt"

func main() {
	hargaSatuan := 15000
	diskon := 0.15

	potongan := hargaSatuan * diskon

	fmt.Println(potongan)
}
```

### C5 (`latihan/soal-c5.go`)

```go
package main

import "fmt"

func main() {
	umur := 20

	fmt.println("Umur saya " + umur)
}
```
(Ada **dua** kesalahan di baris terakhir. Temukan keduanya.)

### C6 (`latihan/soal-c6.go`)

```go
package main

import "fmt"

func main() {
	jumlahLulus := 18
	jumlahSiswa := 40

	persentase := jumlahLulus / jumlahSiswa * 100

	fmt.Printf("Tingkat kelulusan: %d%%\n", persentase)
}
```

**Kode ini berhasil dikompilasi dan jalan tanpa error.** Tapi hasilnya salah — seharusnya 45%.

Ini jenis bug yang paling berbahaya: compiler tidak bisa menolongmu, karena secara teknis tidak ada yang salah. Cari penyebabnya, perbaiki, dan jelaskan di komentar kenapa compiler diam saja.

---

## BAGIAN D — Tes Pemahaman

**Kerjakan tanpa membuka materi, tanpa Google, tanpa bertanya ke AI.**

Tulis di `latihan/tes-pemahaman.md` dengan bahasamu sendiri. Satu-dua kalimat per nomor sudah cukup — yang dinilai apakah kamu paham, bukan panjangnya.

1. Apa bedanya *compile error* dan *runtime error*? Kenapa Go punya banyak compile error dibanding bahasa lain?

2. Apa arti `package main` dan `func main()`? Kenapa keduanya wajib?

3. Kapan kamu pakai `var`, kapan pakai `:=`? Sebutkan satu situasi di mana `:=` tidak bisa dipakai.

4. Apa itu *zero value*? Sebutkan zero value dari `int`, `string`, dan `bool`.

5. Kenapa Go menolak `5 + 2.5` ketika keduanya disimpan di variabel bertipe `int` dan `float64`? Apa untungnya penolakan itu?

6. Kenapa `7 / 2` menghasilkan `3` di Go? Bagaimana cara mendapatkan `3.5`?

7. Kenapa `float64` tidak boleh dipakai untuk menyimpan uang? Apa gantinya?

8. Kenapa Go menolak dikompilasi kalau ada variabel yang tidak dipakai? Menurutmu apakah itu berlebihan atau bermanfaat — dan kenapa?

9. Apa arti huruf besar di awal nama, seperti pada `fmt.Println`?

10. Apa beda `fmt.Println` dan `fmt.Printf`? Satu hal apa yang paling sering dilupakan orang saat memakai `Printf`?

---

## Cara mengumpulkan

Setelah semua selesai, bilang:

> **"Modul Go 01 selesai, koreksi jawaban saya"**

Saya akan membaca semua file di `latihan/`, mengoreksinya, menunjukkan bagian yang perlu diperbaiki, dan menyiapkan Modul 02 yang disesuaikan dengan kesalahan yang kamu buat.

Kalau ada satu soal yang membuatmu mentok lebih dari 30 menit — tanya sekarang, jangan tunggu selesai. Soal A9, B2, dan C6 biasanya yang paling menjebak.
