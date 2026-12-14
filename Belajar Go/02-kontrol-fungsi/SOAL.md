# Soal Modul 02 — Kontrol Alur & Fungsi

**Aturan sama seperti Modul 01.** Setiap file berdiri sendiri dengan kerangka lengkapnya:

```go
package main

import "fmt"

func main() {
	// kode kamu
}
```

Jalankan satu per satu: `go run soal-01.go`

Beberapa soal di Bagian B adalah **soal tes teknis nyata**. B2 (FizzBuzz) khususnya — dipakai banyak perusahaan sebagai penyaring awal, dan sebagian besar pelamar gagal mengerjakannya. Kerjakan sampai bisa tanpa mencontek.

---

## BAGIAN A — Prediksi Dulu, Jalankan Kemudian

Tulis prediksimu, lalu jalankan. Simpan di `latihan/bagian-a.md`.

Untuk tiap soal jawab **dua** pertanyaan: apakah kode ini bisa dikompilasi, dan kalau bisa, apa outputnya.

```
A1. Bisa dikompilasi?: ya / tidak
    Prediksi output   : ___
    Hasil sebenarnya  : ___
    Kalau berbeda, kenapa: ___
```

---

**A1.**
```go
nilai := 95

if nilai >= 60 {
	fmt.Println("D")
} else if nilai >= 90 {
	fmt.Println("A")
}
```

**A2.**
```go
hari := 1

switch hari {
case 1:
	fmt.Println("Senin")
case 2:
	fmt.Println("Selasa")
}
```
(Kalau kamu pernah memakai bahasa lain, prediksimu mungkin salah di sini. Perhatikan apa yang **tidak** ada.)

**A3.**
```go
for i := 0; i <= 5; i++ {
	fmt.Print("*")
}
fmt.Println()
```
(Berapa bintang? Hitung dulu di kepala.)

**A4.**
```go
for i := 1; i <= 6; i++ {
	if i == 3 {
		continue
	}
	if i == 5 {
		break
	}
	fmt.Print(i, " ")
}
fmt.Println()
```

**A5.**
```go
func main() {
	defer fmt.Println("satu")
	defer fmt.Println("dua")

	fmt.Println("tiga")
}
```

**A6.**
```go
if x := 10; x > 5 {
	fmt.Println(x)
}

fmt.Println(x)
```

**A7.**
```go
umur := 20

if true {
	umur := 30
	fmt.Println(umur)
}

fmt.Println(umur)
```

**A8.**
```go
nilai := 95

switch {
case nilai >= 60:
	fmt.Println("D")
case nilai >= 90:
	fmt.Println("A")
}
```
(Bandingkan dengan A1. Apa pelajarannya?)

**A9.**
```go
for i := 1; i <= 3; i++ {
	for j := 1; j <= 3; j++ {
		if j == 2 {
			break
		}
		fmt.Printf("%d-%d ", i, j)
	}
}
fmt.Println()
```

**A10.**
```go
func bagi(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("bagi nol")
	}
	return a / b, nil
}

func main() {
	hasil, err := bagi(10, 2)
	fmt.Println(hasil)
}
```

---

## BAGIAN B — Menulis Kode

### B1 — Kalkulator Grade (`latihan/soal-01.go`)

```go
nilai := 82
```

Tampilkan grade beserta keterangannya:

| Nilai | Grade | Keterangan |
|---|---|---|
| 90–100 | A | Sangat Baik |
| 80–89 | B | Baik |
| 70–79 | C | Cukup |
| 60–69 | D | Kurang |
| 0–59 | E | Gagal |

Syarat:
- Tolak nilai di luar 0–100 dengan pesan yang jelas, lalu hentikan program
- Kerjakan **dua versi** dalam satu file: satu memakai `if / else if`, satu memakai `switch` tanpa kondisi
- Tulis kesimpulanmu di komentar: mana yang lebih enak dibaca, dan kenapa

---

### B2 — FizzBuzz (`latihan/soal-02.go`)

Cetak angka 1 sampai 100 dengan aturan:

- Kelipatan 3 → cetak `Fizz`
- Kelipatan 5 → cetak `Buzz`
- Kelipatan 3 **dan** 5 → cetak `FizzBuzz`
- Selain itu → cetak angkanya

Awal outputnya:

```
1
2
Fizz
4
Buzz
Fizz
7
8
Fizz
Buzz
11
Fizz
13
14
FizzBuzz
```

**Peringatan:** urutan pengecekan menentukan. Kalau kamu memeriksa kelipatan 3 lebih dulu, `15` akan tercetak sebagai `Fizz`, bukan `FizzBuzz`. Pikirkan kenapa.

Setelah berhasil, kerjakan **versi kedua** yang tidak memakai `else if` sama sekali — bangun teksnya bertahap dengan `+=`. Versi ini yang biasanya membuat pewawancara terkesan, dan alasannya akan jelas saat kamu menulisnya.

---

### B3 — Piramida Bintang (`latihan/soal-03.go`)

```go
tinggi := 5
```

Output:

```
    *
   ***
  *****
 *******
*********
```

Petunjuk:
- `strings.Repeat("*", n)` mengulang teks sebanyak `n` kali. Perlu `import "strings"`.
- **Jangan langsung menulis kode.** Buat tabel dulu di kertas: baris 1 berapa spasi berapa bintang, baris 2 berapa, dan seterusnya. Cari polanya, baru terjemahkan ke kode.

Setelah selesai, buat juga versi terbaliknya:

```
*********
 *******
  *****
   ***
    *
```

Petunjuk untuk versi terbalik: kamu **tidak** butuh rumus baru.

---

### B4 — Bilangan Prima (`latihan/soal-04.go`)

Tampilkan semua bilangan prima dari 1 sampai 100.

Bilangan prima = bilangan lebih dari 1 yang hanya habis dibagi 1 dan dirinya sendiri.

```
Bilangan prima 1-100:
2 3 5 7 11 13 17 19 23 29 31 37 41 43 47 53 59 61 67 71 73 79 83 89 97
Total: 25 bilangan
```

Syarat: gunakan `break` untuk berhenti memeriksa begitu ketahuan tidak prima.

**Bonus (kerjakan setelah versi dasar jalan):** loop pemeriksaan tidak perlu berjalan sampai `n` — cukup sampai akar `n`. Cari tahu kenapa, lalu buat versi optimalnya.

Petunjuk untuk versi optimal: tulis kondisinya sebagai `d*d <= n`, bukan `d <= math.Sqrt(n)`. Jelaskan di komentar kenapa bentuk pertama lebih baik. (Kaitkan dengan pembahasan `float64` di Modul 01.)

---

### B5 — Deret Fibonacci (`latihan/soal-05.go`)

Tampilkan 15 bilangan Fibonacci pertama. Setiap bilangan adalah jumlah dua bilangan sebelumnya:

```
0 1 1 2 3 5 8 13 21 34 55 89 144 233 377
```

Syarat: **hanya boleh memakai variabel biasa**, tidak boleh menyimpan hasilnya dalam kumpulan data. Cukup dengan beberapa variabel dan sebuah loop.

Ini menguji apakah kamu paham cara nilai berpindah antar variabel.

---

### B6 — Kalkulator dengan Fungsi (`latihan/soal-06.go`)

Buat empat fungsi: `tambah`, `kurang`, `kali`, dan `bagi`.

Ketiga fungsi pertama menerima dua `float64` dan mengembalikan satu `float64`.

**`bagi` berbeda:** ia harus mengembalikan **dua** nilai — hasilnya dan sebuah `error`. Kalau pembaginya nol, kembalikan error dengan pesan yang jelas.

Di `main`, panggil keempatnya dan tampilkan hasilnya. Untuk `bagi`, uji **dua kali**: sekali dengan pembagi normal, sekali dengan pembagi nol — dan tangani errornya dengan benar.

```
10 + 3 = 13.00
10 - 3 = 7.00
10 * 3 = 30.00
10 / 3 = 3.33
10 / 0 = error: tidak bisa membagi dengan nol
```

Petunjuk: untuk membuat error, pakai `errors.New("pesan")` dengan `import "errors"`.

---

### B7 — Rata-rata dengan Parameter Bebas (`latihan/soal-07.go`)

Buat fungsi `rataRata` yang menerima **berapa pun** angka `float64` dan mengembalikan rata-ratanya beserta `error`.

Kalau tidak ada angka sama sekali yang diberikan, kembalikan error — jangan membagi dengan nol.

Uji dengan tiga panggilan:

```go
rataRata(80, 90, 70)
rataRata(100)
rataRata()
```

Output yang diharapkan:

```
Rata-rata: 80.00
Rata-rata: 100.00
Error: tidak ada data untuk dihitung
```

Petunjuk: `len(angka)` memberi jumlah angka yang diterima, bertipe `int`. Perhatikan ini saat membaginya dengan total yang bertipe `float64` — ingat pelajaran konversi tipe di Modul 01.

---

## BAGIAN C — Perbaiki Kode yang Ditolak

Salin tiap kode, jalankan, **baca pesan errornya**, lalu perbaiki. Tulis di komentar: pesan errornya, kenapa terjadi, dan apa perbaikanmu.

### C1 (`latihan/soal-c1.go`)

```go
package main

import "fmt"

func main() {
	umur := 20

	if umur >= 17
	{
		fmt.Println("Dewasa")
	}
}
```

### C2 (`latihan/soal-c2.go`)

```go
package main

import "fmt"

func main() {
	jumlahItem := 3

	if jumlahItem {
		fmt.Println("Keranjang tidak kosong")
	}
}
```

### C3 (`latihan/soal-c3.go`)

```go
package main

import "fmt"

func main() {
	i := 1

	for i <= 5 {
		fmt.Println(i)
	}
}
```
(Jalankan, lalu **tekan `Ctrl+C`**. Tulis apa yang terjadi dan kenapa.)

### C4 (`latihan/soal-c4.go`)

```go
package main

import "fmt"

func cekUmur(umur int) string {
	if umur >= 17 {
		return "Dewasa"
	}
}

func main() {
	fmt.Println(cekUmur(20))
}
```

### C5 (`latihan/soal-c5.go`)

```go
package main

import (
	"errors"
	"fmt"
)

func ambilData(id int) (string, error) {
	if id <= 0 {
		return "", errors.New("id tidak valid")
	}
	return "Data ke-" + fmt.Sprint(id), nil
}

func main() {
	data, err := ambilData(-5)

	fmt.Println("Hasil:", data)
}
```
(Ada satu error kompilasi. Setelah kamu memperbaikinya dengan cara yang **paling mudah**, program akan jalan tapi menyembunyikan masalah serius. Perbaiki dengan cara yang **benar**, dan jelaskan bedanya.)

### C6 (`latihan/soal-c6.go`)

```go
package main

import "fmt"

func main() {
	total := 0

	for i := 1; i <= 5; i++ {
		total := total + i
		fmt.Println("Sementara:", total)
	}

	fmt.Println("Total akhir:", total)
}
```

**Kode ini berhasil dikompilasi dan jalan tanpa error.** Tapi "Total akhir" selalu `0`. Cari penyebabnya.

Petunjuk: perhatikan sangat teliti operator di dalam loop. Bedanya cuma satu karakter.

---

## BAGIAN D — Tes Pemahaman

Tanpa membuka materi, tanpa Google, tanpa bertanya ke AI. Tulis di `latihan/tes-pemahaman.md`.

1. Kenapa Go menolak `if angka {` padahal `angka` bernilai 1? Apa untungnya aturan itu?

2. Kenapa urutan kondisi di `else if` penting? Beri contoh urutan yang salah dan akibatnya.

3. Apa bedanya `switch` di Go dengan `switch` di bahasa lain seperti C atau PHP? Kenapa Go mengubahnya?

4. Kapan `fallthrough` dipakai, dan kenapa jarang?

5. Go hanya punya `for`. Sebutkan tiga bentuk penulisannya dan kapan masing-masing dipakai.

6. Apa itu infinite loop, apa dua penyebab paling umumnya, dan bagaimana menghentikan programnya?

7. Apa bedanya `break` dan `continue`?

8. Kenapa banyak fungsi Go mengembalikan **dua** nilai? Apa nama polanya, dan apa yang wajib dilakukan pemanggilnya?

9. Apa gunanya `defer`? Beri satu contoh situasi nyata di mana tanpa `defer` kodemu rawan bug.

10. Apa itu *shadowing*? Kenapa `:=` di dalam blok bisa membuat perubahan nilaimu "hilang"?

---

## Cara mengumpulkan

> **"Modul Go 02 selesai, koreksi jawaban saya"**

Kalau mentok lebih dari 30 menit di satu soal, tanya sekarang. B2, B4, dan C6 biasanya yang paling memakan waktu.
