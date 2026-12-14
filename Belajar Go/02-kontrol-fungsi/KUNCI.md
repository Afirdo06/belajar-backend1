# Kunci Jawaban Modul 02 — Go

> ⛔ **Berhenti.** Kalau kamu belum mengerjakan `SOAL.md` sampai selesai dan menjalankan kodenya, tutup file ini.

---

> ### ⚠️ Catatan kejujuran
>
> Seperti Modul 01, output di bawah ini saya turunkan dari aturan bahasa Go, **bukan dari hasil menjalankan kodenya** — Go belum terpasang saat file ini ditulis.
>
> Kalau ada yang berbeda dengan hasil di komputermu, **hasil komputermu yang benar.** Laporkan ke saya.
>
> Setelah Go terpasang, bilang **"Go sudah terpasang, verifikasi kunci Modul 01 dan 02"** dan saya jalankan semuanya lalu perbaiki yang meleset.

---

## BAGIAN A — Prediksi Output

### A1
**Bisa dikompilasi.** Output:
```
D
```
Nilai 95 memenuhi `>= 60` di cabang **pertama**, jadi Go berhenti di situ. Cabang `>= 90` tidak pernah diperiksa.

Kondisi `>= 60` terlalu longgar untuk ditaruh di atas — semua nilai di atas 90 juga di atas 60.

**Aturannya: susun dari paling ketat ke paling longgar.**

### A2
**Bisa dikompilasi.** Output:
```
Senin
```

Kalau prediksimu `Senin` lalu `Selasa`, kamu sedang berpikir dalam bahasa lain — dan itu wajar.

Di C, Java, JavaScript, dan PHP, `case` tanpa `break` akan **jatuh** ke case berikutnya dan ikut dijalankan. Lupa `break` adalah bug klasik yang sudah menjebak programmer selama puluhan tahun.

**Go membalik aturannya.** Setiap `case` otomatis berhenti. Tidak ada yang jatuh, tidak ada yang perlu diingat.

Kalau kamu benar-benar ingin jatuh ke bawah, ada `fallthrough` — dan karena harus ditulis eksplisit, pembaca kodemu tahu itu disengaja.

### A3
**Bisa dikompilasi.** Output: **enam** bintang.
```
******
```

`i` mengambil nilai 0, 1, 2, 3, 4, 5 — enam nilai, bukan lima.

Ini *off-by-one error*, kesalahan paling umum dalam pemrograman. Dua pola aman:

```go
for i := 0; i < n; i++     // mulai dari 0  → pakai <
for i := 1; i <= n; i++    // mulai dari 1  → pakai <=
```

### A4
**Bisa dikompilasi.** Output:
```
1 2 4 
```

Jejaknya:

| `i` | Yang terjadi |
|---|---|
| 1 | bukan 3, bukan 5 → cetak `1` |
| 2 | bukan 3, bukan 5 → cetak `2` |
| 3 | **`continue`** → lewati, tidak dicetak |
| 4 | bukan 3, bukan 5 → cetak `4` |
| 5 | **`break`** → loop berhenti total |
| 6 | tidak pernah tercapai |

`continue` melewati satu putaran; `break` menghentikan seluruh loop.

### A5
**Bisa dikompilasi.** Output:
```
tiga
dua
satu
```

`defer` menjadwalkan sesuatu untuk dijalankan **saat fungsi selesai**, bukan saat baris itu dibaca. Jadi `tiga` yang dicetak duluan.

Dan urutan `defer` **terbalik**: yang terakhir dijadwalkan, dijalankan duluan. Seperti tumpukan piring — yang terakhir ditaruh, yang pertama diambil.

### A6
```
DITOLAK COMPILER
```
```
undefined: x
```

`if x := 10; x > 5` membuat `x` yang **hanya hidup di dalam blok `if`**. Begitu kurawal ditutup, `x` lenyap.

Ini disengaja dan bermanfaat: variabel yang hanya dibutuhkan untuk satu pemeriksaan tidak berkeliaran mengotori sisa fungsimu.

### A7
**Bisa dikompilasi.** Output:
```
30
20
```

Ini **shadowing**, dan penting kamu pahami.

Baris `umur := 30` di dalam `if` tidak mengubah `umur` yang di luar — ia membuat variabel **baru** yang kebetulan bernama sama. Yang luar tidak tersentuh.

Kalau maksudmu mengubah yang di luar, pakai `=` bukan `:=`:

```go
	umur := 20

	if true {
		umur = 30           // = saja
	}

	fmt.Println(umur)       // 30
```

**Ingat bedanya: `:=` membuat, `=` mengubah.** Ini akan jadi penyebab bug di soal C6.

### A8
**Bisa dikompilasi.** Output:
```
D
```

Jebakan yang **sama persis** dengan A1, hanya berganti bentuk.

`switch` tanpa kondisi juga memeriksa berurutan dari atas dan berhenti di `case` pertama yang benar.

**Pelajarannya:** mengganti `if / else if` dengan `switch` membuat kodemu lebih rapi, tapi **tidak** menyelamatkanmu dari kesalahan urutan. Urutan tetap harus dari ketat ke longgar.

### A9
**Bisa dikompilasi.** Output:
```
1-1 2-1 3-1 
```

`break` hanya keluar dari loop **terdekat**, yaitu loop dalam. Loop luar tetap berjalan tiga kali penuh.

Setiap putaran loop luar, loop dalam mencetak `j = 1` lalu langsung `break` saat `j = 2`.

Untuk keluar dari kedua loop sekaligus, kamu butuh label (`break Luar`) — atau, jauh lebih baik, pindahkan loopnya ke sebuah fungsi dan pakai `return`.

### A10
```
DITOLAK COMPILER
```
```
declared and not used: err
```

`bagi` mengembalikan dua nilai, kamu menampung keduanya, tapi hanya memakai `hasil`.

**Ini fitur, bukan gangguan.** Go memaksamu berhadapan dengan kemungkinan gagal. Kamu punya dua pilihan, dan keduanya harus disengaja:

```go
	// Benar: periksa errornya
	hasil, err := bagi(10, 2)
	if err != nil {
		fmt.Println("Gagal:", err)
		return
	}
	fmt.Println(hasil)

	// Boleh, tapi HANYA kalau kamu benar-benar yakin
	hasil, _ := bagi(10, 2)
	fmt.Println(hasil)
```

Yang tidak boleh: memakai `_` hanya supaya compiler diam. Kamu baru saja mematikan satu-satunya cara mengetahui bahwa fungsi itu gagal.

---

## BAGIAN B — Menulis Kode

### B1 — Kalkulator Grade

```go
package main

import "fmt"

func main() {
	nilai := 82

	if nilai < 0 || nilai > 100 {
		fmt.Println("Nilai harus antara 0 dan 100.")
		return
	}

	// ---------- Versi 1: if / else if ----------
	var grade1, ket1 string

	if nilai >= 90 {
		grade1, ket1 = "A", "Sangat Baik"
	} else if nilai >= 80 {
		grade1, ket1 = "B", "Baik"
	} else if nilai >= 70 {
		grade1, ket1 = "C", "Cukup"
	} else if nilai >= 60 {
		grade1, ket1 = "D", "Kurang"
	} else {
		grade1, ket1 = "E", "Gagal"
	}

	fmt.Printf("[if]     Nilai %d = %s (%s)\n", nilai, grade1, ket1)

	// ---------- Versi 2: switch tanpa kondisi ----------
	var grade2, ket2 string

	switch {
	case nilai >= 90:
		grade2, ket2 = "A", "Sangat Baik"
	case nilai >= 80:
		grade2, ket2 = "B", "Baik"
	case nilai >= 70:
		grade2, ket2 = "C", "Cukup"
	case nilai >= 60:
		grade2, ket2 = "D", "Kurang"
	default:
		grade2, ket2 = "E", "Gagal"
	}

	fmt.Printf("[switch] Nilai %d = %s (%s)\n", nilai, grade2, ket2)
}

// Kesimpulan:
// Versi switch lebih enak dibaca karena tidak ada "} else if" berulang —
// setiap kondisi berdiri sendiri di satu baris yang rata kiri.
// Untuk lebih dari dua cabang, switch hampir selalu pilihan yang lebih baik.
```

```
[if]     Nilai 82 = B (Baik)
[switch] Nilai 82 = B (Baik)
```

**Tiga hal yang diuji soal ini:**

**`grade1, ket1 = "A", "Sangat Baik"`** — Go bisa mengisi beberapa variabel sekaligus dalam satu baris. Perhatikan memakai `=`, bukan `:=`, karena variabelnya sudah dibuat di atas dengan `var`.

**Kenapa `var grade1, ket1 string` dideklarasikan di luar?** Karena kalau kamu memakai `:=` di dalam setiap cabang, variabelnya hanya hidup di dalam cabang itu dan lenyap begitu kurawal ditutup — persis masalah shadowing di A7.

**`return` di dalam `main`** menghentikan program. Sah dan lazim untuk validasi di awal — ini pola guard clause yang kamu pelajari di materi bagian 3.

---

### B2 — FizzBuzz

**Versi 1 — if / else if:**

```go
package main

import "fmt"

func main() {
	for n := 1; n <= 100; n++ {
		if n%15 == 0 {              // WAJIB diperiksa PERTAMA
			fmt.Println("FizzBuzz")
		} else if n%3 == 0 {
			fmt.Println("Fizz")
		} else if n%5 == 0 {
			fmt.Println("Buzz")
		} else {
			fmt.Println(n)
		}
	}
}
```

**Kenapa `% 15` harus diperiksa pertama?**

Angka 15 habis dibagi 3 **dan** 5. Kalau `% 3` diperiksa lebih dulu, 15 masuk ke cabang itu, mencetak "Fizz", dan cabang berikutnya tidak pernah dievaluasi.

Ini persis kesalahan urutan yang sama dengan A1 dan A8 — tiga soal berbeda, satu pelajaran yang sama. Itu disengaja.

Alternatif yang lebih jelas maksudnya: `if n%3 == 0 && n%5 == 0`.

**Versi 2 — bangun teks bertahap:**

```go
package main

import "fmt"

func main() {
	for n := 1; n <= 100; n++ {
		keluaran := ""

		if n%3 == 0 {
			keluaran += "Fizz"
		}

		if n%5 == 0 {
			keluaran += "Buzz"
		}

		if keluaran == "" {
			fmt.Println(n)
		} else {
			fmt.Println(keluaran)
		}
	}
}
```

Versi ini lebih baik, dan alasannya penting:

**Tidak ada kasus khusus.** Angka 15 memenuhi kedua `if`, jadi otomatis menghasilkan `"Fizz" + "Buzz"` = `"FizzBuzz"`. Kamu tidak perlu memikirkan urutan sama sekali — masalahnya hilang, bukan dihindari.

**Mudah diperluas.** Menambah aturan "kelipatan 7 → Bazz" cukup menambah satu blok `if`. Di versi pertama, kamu harus menangani kombinasi 3×7, 5×7, dan 3×5×7 — jumlah cabangnya meledak.

**Catatan:** kalau kamu ingin `keluaran` selalu berisi teks (misalnya untuk disimpan, bukan langsung dicetak), ubah angkanya jadi teks dengan `strconv.Itoa(n)` — perlu `import "strconv"`.

**Kenapa soal ini dipakai menyaring pelamar?** Bukan karena sulit — tapi karena menguji apakah kamu paham modulo, urutan kondisi, dan bisa menerjemahkan aturan berbahasa manusia menjadi kode. Banyak pelamar gagal karena mengabaikan kasus kelipatan 15.

---

### B3 — Piramida Bintang

Cari polanya dulu dengan tabel, untuk tinggi 5:

| Baris `i` | Spasi | Bintang |
|---|---|---|
| 1 | 4 | 1 |
| 2 | 3 | 3 |
| 3 | 2 | 5 |
| 4 | 1 | 7 |
| 5 | 0 | 9 |

Spasi = `tinggi - i`. Bintang = `2*i - 1` (deret ganjil).

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	tinggi := 5

	for i := 1; i <= tinggi; i++ {
		spasi := strings.Repeat(" ", tinggi-i)
		bintang := strings.Repeat("*", 2*i-1)
		fmt.Println(spasi + bintang)
	}

	fmt.Println("\n--- Terbalik ---")

	for i := tinggi; i >= 1; i-- {          // cukup balik arah loop
		spasi := strings.Repeat(" ", tinggi-i)
		bintang := strings.Repeat("*", 2*i-1)
		fmt.Println(spasi + bintang)
	}
}
```

```
    *
   ***
  *****
 *******
*********

--- Terbalik ---
*********
 *******
  *****
   ***
    *
```

**Versi terbalik tidak butuh rumus baru** — cukup jalankan loop yang sama dari `tinggi` mundur ke 1. Kalau kamu menulis rumus terpisah untuk versi terbalik, kamu bekerja lebih keras daripada perlu.

**Cara mengerjakan soal pola seperti ini:** jangan langsung menulis kode. Gambar hasilnya di kertas, hitung spasi dan bintang tiap baris, buat tabel seperti di atas, baru cari rumusnya.

Menebak-nebak rumus langsung di editor akan memakan waktu berkali lipat — dan ini berlaku untuk semua soal pola, termasuk yang muncul di tes teknis.

---

### B4 — Bilangan Prima

**Versi dasar:**

```go
package main

import "fmt"

func main() {
	total := 0

	fmt.Println("Bilangan prima 1-100:")

	for n := 2; n <= 100; n++ {          // mulai dari 2, karena 1 bukan prima
		prima := true

		for d := 2; d < n; d++ {
			if n%d == 0 {
				prima = false
				break                    // sudah pasti tidak prima, hentikan
			}
		}

		if prima {
			fmt.Print(n, " ")
			total++
		}
	}

	fmt.Printf("\nTotal: %d bilangan\n", total)
}
```

```
Bilangan prima 1-100:
2 3 5 7 11 13 17 19 23 29 31 37 41 43 47 53 59 61 67 71 73 79 83 89 97 
Total: 25 bilangan
```

**Kenapa `break` penting?** Untuk angka 100, tanpa `break` Go memeriksa 97 pembagi meskipun sudah ketahuan tidak prima di pembagi pertama (2). Dengan `break`, ia berhenti langsung.

Untuk rentang 1–100 bedanya tidak terasa, tapi polanya penting: **berhenti begitu jawabannya sudah pasti.**

**Versi optimal (bonus):**

```go
		for d := 2; d*d <= n; d++ {
			if n%d == 0 {
				prima = false
				break
			}
		}
```

**Kenapa cukup sampai akar `n`?**

Kalau `n` punya pembagi, pembagi itu selalu berpasangan: `n = a × b`. Kalau `a` lebih besar dari √n, maka `b` pasti lebih kecil dari √n — jadi kita **sudah menemukannya** sebelum mencapai √n.

Contoh 36: pasangannya 1×36, 2×18, 3×12, 4×9, 6×6. Setelah 6 (= √36), pasangannya hanya mengulang yang sudah lewat dalam urutan terbalik (9×4, 12×3, ...). Memeriksa di atas √n adalah pekerjaan sia-sia.

**Kenapa `d*d <= n` dan bukan `d <= math.Sqrt(float64(n))`?**

Tiga alasan:

1. **`math.Sqrt` menghasilkan `float64`**, dan kamu sudah tahu dari Modul 01 bahwa `float64` menyimpan angka secara mendekati. Di kasus batas — ketika `n` adalah kuadrat sempurna — perbandingannya bisa meleset satu langkah.
2. **Perkalian bilangan bulat selalu tepat.** Tidak ada ruang untuk galat.
3. **Lebih cepat**, karena tidak perlu konversi tipe dan perhitungan akar di setiap putaran.

**Dampaknya untuk `n = 1.000.000`:** dari 999.998 pemeriksaan menjadi 999. **Seribu kali lebih cepat.**

Ini contoh konkret kenapa efisiensi algoritma ditanyakan saat interview — bukan soal teori, tapi soal apakah programmu selesai dalam sedetik atau sejam.

---

### B5 — Fibonacci

```go
package main

import "fmt"

func main() {
	a, b := 0, 1

	for i := 1; i <= 15; i++ {
		fmt.Print(a, " ")
		a, b = b, a+b
	}

	fmt.Println()
}
```

```
0 1 1 2 3 5 8 13 21 34 55 89 144 233 377 
```

**Baris `a, b = b, a+b` adalah kunci soal ini.**

Di Go, sisi kanan dihitung **seluruhnya lebih dulu** memakai nilai lama, baru hasilnya ditugaskan ke kiri. Jadi:

| Putaran | Cetak | Sisi kanan dihitung | `a` baru | `b` baru |
|---|---|---|---|---|
| awal | — | — | 0 | 1 |
| 1 | 0 | `b`=1, `a+b`=1 | 1 | 1 |
| 2 | 1 | `b`=1, `a+b`=2 | 1 | 2 |
| 3 | 1 | `b`=2, `a+b`=3 | 2 | 3 |
| 4 | 2 | `b`=3, `a+b`=5 | 3 | 5 |

**Kalau kamu menulisnya dalam dua baris terpisah, hasilnya salah:**

```go
	a = b          // nilai lama a HILANG di sini
	b = a + b      // salah: a sudah bukan nilai lama
```

Baris pertama menimpa `a` sebelum nilainya sempat dipakai di baris kedua.

Kalau kamu terpaksa memisahnya, kamu butuh variabel bantu:

```go
	berikutnya := a + b
	a = b
	b = berikutnya
```

Ketiga baris ini melakukan hal yang sama dengan `a, b = b, a+b` — hanya lebih panjang. Bentuk satu barisnya adalah cara idiomatik di Go.

---

### B6 — Kalkulator dengan Fungsi

```go
package main

import (
	"errors"
	"fmt"
)

func tambah(a, b float64) float64 {
	return a + b
}

func kurang(a, b float64) float64 {
	return a - b
}

func kali(a, b float64) float64 {
	return a * b
}

func bagi(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("tidak bisa membagi dengan nol")
	}
	return a / b, nil
}

func main() {
	x, y := 10.0, 3.0

	fmt.Printf("%.0f + %.0f = %.2f\n", x, y, tambah(x, y))
	fmt.Printf("%.0f - %.0f = %.2f\n", x, y, kurang(x, y))
	fmt.Printf("%.0f * %.0f = %.2f\n", x, y, kali(x, y))

	if hasil, err := bagi(x, y); err != nil {
		fmt.Printf("%.0f / %.0f = error: %v\n", x, y, err)
	} else {
		fmt.Printf("%.0f / %.0f = %.2f\n", x, y, hasil)
	}

	if hasil, err := bagi(x, 0); err != nil {
		fmt.Printf("%.0f / 0 = error: %v\n", x, err)
	} else {
		fmt.Printf("%.0f / 0 = %.2f\n", x, hasil)
	}
}
```

```
10 + 3 = 13.00
10 - 3 = 7.00
10 * 3 = 30.00
10 / 3 = 3.33
10 / 0 = error: tidak bisa membagi dengan nol
```

**Empat hal yang diuji soal ini:**

**1. Kenapa hanya `bagi` yang mengembalikan error?** Karena hanya `bagi` yang **bisa gagal**. Menjumlahkan dua angka selalu berhasil; membagi dengan nol tidak.

Jangan menambahkan `error` ke setiap fungsi "supaya konsisten". Kembalikan error hanya kalau ada cara nyata untuk gagal — kalau tidak, kamu memaksa setiap pemanggil memeriksa sesuatu yang tidak pernah terjadi.

**2. `return 0, errors.New(...)` — kenapa `0` dan bukan dibiarkan kosong?**

Go menuntut kamu mengembalikan **semua** nilai yang dijanjikan di tanda tangan fungsi. Saat gagal, kembalikan zero value untuk hasilnya (`0` untuk `float64`) dan errornya di posisi kedua.

Ini kesepakatan yang dipegang seluruh ekosistem Go: **kalau `err != nil`, jangan percayai nilai hasilnya.**

**3. `return a / b, nil` — `nil` artinya "tidak ada error".**

Setiap jalur yang berhasil harus mengembalikan `nil` di posisi error. Itu cara fungsi bilang "semuanya baik-baik saja".

**4. `if hasil, err := bagi(x, y); err != nil`** — bentuk `if` dengan statement awal dari materi bagian 2.

`hasil` dan `err` hanya hidup di dalam blok `if`/`else`. Karena kedua panggilan `bagi` memakai nama variabel yang sama, tanpa bentuk ini kamu harus mencari nama berbeda untuk yang kedua (`hasil2`, `err2`) — dan itu tanda kode yang mulai berantakan.

**Catatan `%v` untuk error:** `%v` menampilkan error dalam bentuk terbacanya. Ini kode format yang lazim dipakai untuk error.

---

### B7 — Rata-rata dengan Parameter Bebas

```go
package main

import (
	"errors"
	"fmt"
)

func rataRata(angka ...float64) (float64, error) {
	if len(angka) == 0 {
		return 0, errors.New("tidak ada data untuk dihitung")
	}

	total := 0.0
	for _, n := range angka {
		total += n
	}

	return total / float64(len(angka)), nil
}

func main() {
	if hasil, err := rataRata(80, 90, 70); err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("Rata-rata: %.2f\n", hasil)
	}

	if hasil, err := rataRata(100); err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("Rata-rata: %.2f\n", hasil)
	}

	if hasil, err := rataRata(); err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("Rata-rata: %.2f\n", hasil)
	}
}
```

```
Rata-rata: 80.00
Rata-rata: 100.00
Error: tidak ada data untuk dihitung
```

**Bagian yang paling mudah salah: `float64(len(angka))`.**

`len()` selalu mengembalikan `int`. Sedangkan `total` bertipe `float64`. Membagi `float64` dengan `int` **ditolak compiler**:

```
invalid operation: total / len(angka) (mismatched types float64 and int)
```

Ini penerapan langsung dari pelajaran konversi tipe di Modul 01. Compiler menangkapnya untukmu — di bahasa yang lebih longgar, kesalahan seperti ini bisa diam-diam menghasilkan angka yang salah.

**Kenapa `total := 0.0` dan bukan `total := 0`?**

`0` membuat Go menyimpulkan tipenya `int`. Lalu `total += n` di mana `n` adalah `float64` akan ditolak. Satu karakter titik menentukan tipe variabelmu — sama seperti pelajaran `30` vs `30.0` di Modul 01.

**Kenapa memeriksa `len(angka) == 0`?**

Tanpa itu, `total / float64(0)` menghasilkan `NaN` (*Not a Number*) — nilai aneh yang akan menyebar ke seluruh perhitunganmu tanpa error apa pun. Jauh lebih baik gagal dengan jelas di awal.

Ini contoh bagus kapan sebuah fungsi **pantas** mengembalikan error: ada masukan yang tidak masuk akal, dan fungsi tidak bisa memutuskan sendiri apa yang benar untuk dilakukan.

**`for _, n := range angka`** — `range` memberi dua nilai: posisi dan isinya. Karena kita tidak butuh posisinya, kita buang dengan `_`.

---

## BAGIAN C — Perbaiki Kode yang Ditolak

### C1 — Kurawal pindah baris

**Error:**
```
syntax error: unexpected newline, expected { after if clause
```

**Penyebab:** `{` ditaruh di baris berikutnya.

Go menyisipkan titik koma otomatis di akhir baris. Ketika `if umur >= 17` berdiri sendiri di satu baris, Go mengira perintahnya sudah selesai — lalu bingung menemukan `{` yang menggantung.

**Perbaikan:**
```go
	if umur >= 17 {
		fmt.Println("Dewasa")
	}
```

**Aturannya sederhana: `{` selalu di baris yang sama.** Berlaku untuk `if`, `for`, `func`, `switch` — semuanya.

Ini bukan preferensi gaya yang bisa kamu ubah. Kalau kamu terbiasa menaruh kurawal di baris baru dari bahasa lain, kebiasaan itu harus ditinggalkan di Go. Kabar baiknya, karena tidak ada pilihan, tidak ada perdebatan.

---

### C2 — Kondisi bukan boolean

**Error:**
```
non-boolean condition in if statement
```

**Penyebab:** `jumlahItem` bertipe `int`, sedangkan `if` menuntut `bool`.

Di banyak bahasa, angka bukan-nol dianggap "benar". Go menolak konsep itu — kondisi harus benar-benar `bool`, tanpa tafsir.

**Perbaikan:**
```go
	if jumlahItem > 0 {
		fmt.Println("Keranjang tidak kosong")
	}
```

**Kenapa aturan ini bagus?** Karena ia memaksamu menyatakan **apa** yang sebenarnya kamu maksud.

"Keranjang tidak kosong" bisa berarti `> 0`, atau `!= 0`, atau bahkan `>= 1`. Ketiganya berbeda kalau `jumlahItem` bisa bernilai negatif karena bug di tempat lain. Menuliskannya eksplisit membuat maksudmu jelas — untuk compiler dan untuk pembaca.

---

### C3 — Infinite loop

Program mencetak `1` terus-menerus tanpa henti. **Tekan `Ctrl + C`.**

**Penyebab:** `i` tidak pernah berubah, jadi `i <= 5` selamanya benar.

**Perbaikan:**
```go
	i := 1

	for i <= 5 {
		fmt.Println(i)
		i++                  // ← tanpa ini, kondisi tidak pernah menjadi salah
	}
```

**Tapi perbaikan yang lebih baik adalah mengganti bentuk loopnya:**

```go
	for i := 1; i <= 5; i++ {
		fmt.Println(i)
	}
```

Dengan bentuk ini, `i++` menjadi **bagian dari struktur** dan tidak mungkin terlupa.

**Aturan praktisnya: kalau jumlah putaran diketahui, pakai bentuk lengkap `for i := ...; ...; ...`.** Bentuk kondisi saja (`for i <= 5`) hanya untuk situasi yang benar-benar tidak bisa dihitung di awal — dan di situlah kamu harus ekstra hati-hati.

---

### C4 — Fungsi tidak selalu mengembalikan nilai

**Error:**
```
missing return
```
(Kata-katanya bisa sedikit berbeda antar versi Go.)

**Penyebab:** fungsi berjanji mengembalikan `string`, tapi kalau `umur < 17`, tidak ada `return` yang dijalankan sama sekali. Go tidak mengizinkan itu.

**Perbaikan:**
```go
func cekUmur(umur int) string {
	if umur >= 17 {
		return "Dewasa"
	}
	return "Anak-anak"
}
```

**Kenapa Go seketat ini?** Karena di bahasa lain, fungsi yang lupa `return` di satu jalur akan diam-diam mengembalikan nilai kosong. Kamu baru menemukan masalahnya jauh di kemudian hari, dalam bentuk data yang hilang tanpa penjelasan.

Go menuntut **setiap jalur** menghasilkan nilai. Kalau ada satu jalur yang terlewat, programmu tidak jalan.

**Perhatikan juga:** ini contoh lain dari guard clause. Versi di atas lebih rapi daripada:

```go
	if umur >= 17 {
		return "Dewasa"
	} else {
		return "Anak-anak"
	}
```

Karena `return` sudah menghentikan fungsi, `else`-nya tidak diperlukan. `gofmt` tidak akan memaksamu, tapi programmer Go umumnya menghilangkan `else` yang tidak perlu setelah `return`.

---

### C5 — Error yang diabaikan

**Error kompilasi:**
```
declared and not used: err
```

**Perbaikan "paling mudah" — dan kenapa itu buruk:**

```go
	data, _ := ambilData(-5)
	fmt.Println("Hasil:", data)
```

Ini **berhasil dikompilasi** dan jalan. Outputnya:

```
Hasil: 
```

Kosong. Tidak ada tanda apa pun bahwa sesuatu telah gagal. Program berjalan seolah semuanya baik-baik saja, padahal `ambilData(-5)` jelas menolak permintaanmu.

Bayangkan ini di aplikasi nyata: user melihat halaman kosong, tidak tahu kenapa, dan kamu tidak punya jejak apa pun untuk melacaknya.

**Perbaikan yang benar:**

```go
	data, err := ambilData(-5)
	if err != nil {
		fmt.Println("Gagal mengambil data:", err)
		return
	}

	fmt.Println("Hasil:", data)
```

```
Gagal mengambil data: id tidak valid
```

**Bedanya:**

- Versi `_` membuat kegagalan **tidak terlihat**. Program lanjut dengan data kosong.
- Versi yang benar membuat kegagalan **terlihat dan tertangani**. Program berhenti di tempat yang tepat, dengan pesan yang menjelaskan apa yang salah.

> **Ini pelajaran terpenting dari Bagian C.**
>
> `declared and not used: err` bukan gangguan yang perlu dibungkam. Itu Go sedang bertanya: *"kamu mau apa kalau ini gagal?"*
>
> Menjawabnya dengan `_` berarti "saya tidak peduli" — dan hampir selalu, kamu sebenarnya peduli.

---

### C6 — Shadowing

**Output saat ini:**
```
Sementara: 1
Sementara: 2
Sementara: 3
Sementara: 4
Sementara: 5
Total akhir: 0
```

Setiap putaran menampilkan angka yang terlihat masuk akal, tapi total akhirnya `0`.

**Penyebab — satu karakter:**

```go
		total := total + i
		     ↑
		     titik dua
```

`:=` berarti **buat variabel baru**. Jadi setiap putaran loop membuat variabel `total` yang **baru**, yang hidup hanya sampai akhir putaran itu, lalu lenyap.

Variabel `total` yang asli — yang di luar loop — tidak pernah tersentuh. Ia tetap `0` dari awal sampai akhir.

Dan karena setiap putaran memulai dari `total` luar yang bernilai 0, hasilnya adalah `0 + i` — itulah kenapa angkanya terlihat "hampir benar" (1, 2, 3, 4, 5) dan bukan angka acak. Justru itu yang membuat bug ini sulit dikenali.

**Perbaikan:**

```go
	total := 0

	for i := 1; i <= 5; i++ {
		total = total + i           // = saja, bukan :=
		fmt.Println("Sementara:", total)
	}

	fmt.Println("Total akhir:", total)
```

```
Sementara: 1
Sementara: 3
Sementara: 6
Sementara: 10
Sementara: 15
Total akhir: 15
```

Bentuk yang lebih ringkas dan lazim: `total += i`.

**Kenapa compiler diam saja?**

Karena secara teknis tidak ada yang salah. Membuat variabel baru bernama sama dengan variabel di blok luar adalah hal yang **sah** di Go, dan kadang memang disengaja. Variabel barunya juga dipakai (di `fmt.Println`), jadi aturan "declared and not used" pun tidak terlanggar.

**Cara menghindarinya:**

- **Ingat bedanya: `:=` membuat, `=` mengubah.** Kalau variabelnya sudah ada dan kamu ingin mengubahnya, selalu `=`.
- Jalankan **`go vet ./...`** — alat bawaan Go yang mendeteksi pola mencurigakan seperti ini, yang lolos kompilasi tapi kemungkinan besar bukan yang kamu maksud.

Biasakan menjalankan `go vet` sebelum menganggap kode selesai. Ia menangkap kelas bug yang compiler sengaja biarkan lewat.

---

## BAGIAN D — Tes Pemahaman

**1. Kenapa `if angka {` ditolak?**
Karena `angka` bertipe `int`, sedangkan `if` di Go menuntut `bool`. Go tidak menganggap angka bukan-nol sebagai "benar". Untungnya: kamu dipaksa menyatakan **apa** yang sebenarnya kamu maksud (`> 0`? `!= 0`?), sehingga maksudmu jelas bagi pembaca dan tidak ada bug dari nilai yang "dianggap benar" secara tidak sengaja.

**2. Kenapa urutan `else if` penting?**
Go memeriksa dari atas dan berhenti di kondisi pertama yang benar. Contoh salah: `if n >= 60 {"D"} else if n >= 90 {"A"}` — nilai 95 mendapat "D" karena memenuhi syarat pertama, dan cabang "A" tidak pernah dievaluasi. Susun dari paling ketat ke paling longgar.

**3. `switch` Go vs bahasa lain?**
Di C/PHP/Java, setiap `case` harus diakhiri `break`; kalau lupa, eksekusi jatuh ke case berikutnya. Di Go, setiap `case` **otomatis berhenti**. Go mengubahnya karena bawaan lama itu lebih sering menyebabkan bug daripada menolong.

**4. `fallthrough`?**
Memaksa eksekusi jatuh ke `case` berikutnya, satu tingkat, tanpa memeriksa kondisinya. Jarang dipakai — nilainya justru karena harus **ditulis eksplisit**, sehingga pembaca tahu itu disengaja dan bukan `break` yang lupa.

**5. Tiga bentuk `for`:**
- `for i := 0; i < n; i++` — jumlah putaran diketahui
- `for kondisi` — jumlah putaran bergantung pada sesuatu yang berubah (pengganti `while`)
- `for { }` — berjalan terus sampai `break`, dipakai untuk menu atau server
- (Bonus: `for range` untuk menelusuri kumpulan data)

**6. Infinite loop?**
Perulangan yang kondisinya tidak pernah menjadi salah. Dua penyebab umum: lupa mengubah variabel kondisi, atau mengubahnya ke arah yang salah. Hentikan dengan **`Ctrl + C`**.

**7. `break` vs `continue`?**
`break` menghentikan seluruh loop. `continue` melewati sisa blok pada putaran itu saja dan lanjut ke putaran berikutnya.

**8. Kenapa dua nilai kembali?**
Karena fungsi perlu cara memberi tahu bahwa ia gagal, tanpa membuat program crash. Polanya `(hasil, error)`: kalau berhasil, kembalikan hasil dan `nil`; kalau gagal, kembalikan zero value dan sebuah error. **Pemanggil wajib memeriksa `if err != nil` sebelum memakai hasilnya.**

**9. `defer`?**
Menjadwalkan sesuatu untuk dijalankan tepat sebelum fungsi selesai, apa pun jalan keluarnya. Contoh nyata: menutup file. Tanpa `defer`, kamu harus menulis `file.Close()` sebelum setiap `return` — dan kalau ada lima titik keluar, cepat atau lambat satu terlewat, sehingga file menumpuk tidak tertutup sampai aplikasi kehabisan jatah.

**10. Shadowing?**
Membuat variabel baru di dalam blok yang namanya sama dengan variabel di blok luar. Karena `:=` berarti "buat baru", perubahanmu masuk ke variabel baru itu — dan lenyap begitu blok ditutup, sehingga variabel luar tidak pernah berubah. Gunakan `=` kalau maksudmu mengubah yang sudah ada.

---

## Penilaian mandiri

| Capaian | Artinya |
|---|---|
| A benar 8–10 **dan** B2, B4, B5 jalan tanpa mencontek | Siap ke Modul 03 |
| **B2 (FizzBuzz) masih harus mencontek** | Ulangi sampai bisa dari nol. Ini standar minimum industri |
| **C6 tidak ketemu sendiri** | Wajar — tapi pastikan sekarang kamu paham beda `:=` dan `=` |
| Bingung soal `(hasil, error)` | Baca ulang materi bagian 8. Ini pola yang akan kamu pakai setiap hari di Go |
| A benar < 5 | **Ulangi materi bagian 1–6.** Modul 03 mengandalkan pemahaman loop |

Untuk Tes Pemahaman: kalau ada **satu** nomor yang tidak bisa dijawab tanpa mencontek, baca ulang bagian materinya sebelum lanjut.

---

Sudah selesai? Bilang:

> **"Modul Go 02 selesai, koreksi jawaban saya"**

Saya akan memeriksa file-file di `latihan/` dan menyiapkan Modul 03 — slice, map, struct, dan pointer. Di situ kodemu mulai bisa menangani banyak data sekaligus, dan Go mulai terasa seperti bahasa untuk aplikasi sungguhan.
