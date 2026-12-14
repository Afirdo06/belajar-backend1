# Referensi Tahap 1

> ⛔ **Berhenti kalau versimu belum jalan.**
>
> Buka file ini setelah programmu lolos 12 kriteria di `PANDUAN.md` — bahkan kalau kodemu berantakan. Terutama kalau kodemu berantakan.
>
> Ini bukan "jawaban yang benar". Versimu sudah benar kalau lolos kriterianya. Yang dicari di sini: **di mana rancangannya berbeda, dan kenapa.**

> ### ⚠️ Catatan
>
> Kode ini belum saya jalankan — Go belum terpasang saat file ini ditulis. Saya menurunkannya dengan hati-hati dari aturan bahasa Go, tapi kalau ada yang berbeda di komputermu, **hasil komputermu yang benar.** Laporkan ke saya.

---

## Kode lengkap

```go
package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ============================================================
//  Pembacaan input
// ============================================================

var pembaca = bufio.NewScanner(os.Stdin)

func bacaBaris(pertanyaan string) string {
	fmt.Print(pertanyaan)
	pembaca.Scan()
	return strings.TrimSpace(pembaca.Text())
}

func bacaAngka(pertanyaan string) (int, error) {
	teks := bacaBaris(pertanyaan)

	angka, err := strconv.Atoi(teks)
	if err != nil {
		return 0, fmt.Errorf("%q bukan angka yang valid", teks)
	}

	return angka, nil
}

// ============================================================
//  Tampilan
// ============================================================

func formatRupiah(jumlah int) string {
	if jumlah == 0 {
		return "Rp 0"
	}

	negatif := jumlah < 0
	if negatif {
		jumlah = -jumlah
	}

	hasil := ""

	for jumlah > 0 {
		tigaDigit := jumlah % 1000
		jumlah = jumlah / 1000

		if jumlah > 0 {
			// masih ada kelompok di depannya -> wajib 3 digit penuh
			hasil = "." + fmt.Sprintf("%03d", tigaDigit) + hasil
		} else {
			// kelompok paling depan -> jangan ditambali nol
			hasil = fmt.Sprintf("%d", tigaDigit) + hasil
		}
	}

	if negatif {
		return "-Rp " + hasil
	}

	return "Rp " + hasil
}

// ============================================================
//  Aturan bisnis
// ============================================================

func validasiJumlah(jumlah int) error {
	if jumlah <= 0 {
		return errors.New("jumlah harus lebih dari nol")
	}
	return nil
}

func rataRata(total int, jumlahTransaksi int) (float64, error) {
	if jumlahTransaksi == 0 {
		return 0, errors.New("belum ada transaksi")
	}
	return float64(total) / float64(jumlahTransaksi), nil
}

func persentase(bagian int, keseluruhan int) (float64, error) {
	if keseluruhan == 0 {
		return 0, errors.New("pembagi tidak boleh nol")
	}
	return float64(bagian) / float64(keseluruhan) * 100, nil
}

// ============================================================
//  Tampilan layar
// ============================================================

func tampilkanMenu(saldo int) {
	fmt.Println()
	fmt.Println("=== DOMPET ===")
	fmt.Println("Saldo:", formatRupiah(saldo))
	fmt.Println()
	fmt.Println("1. Catat Pemasukan")
	fmt.Println("2. Catat Pengeluaran")
	fmt.Println("3. Lihat Ringkasan")
	fmt.Println("4. Keluar")
}

func tampilkanRingkasan(saldo, totalMasuk, totalKeluar, nMasuk, nKeluar int) {
	fmt.Println()
	fmt.Println("--- RINGKASAN ---")

	if nMasuk == 0 && nKeluar == 0 {
		fmt.Println("Belum ada transaksi apa pun.")
		fmt.Println("Catat pemasukan dulu lewat menu 1.")
		return
	}

	fmt.Printf("Total pemasukan   : %s  (%d transaksi)\n", formatRupiah(totalMasuk), nMasuk)
	fmt.Printf("Total pengeluaran : %s  (%d transaksi)\n", formatRupiah(totalKeluar), nKeluar)
	fmt.Printf("Saldo             : %s\n", formatRupiah(saldo))

	if rata, err := rataRata(totalKeluar, nKeluar); err != nil {
		fmt.Println("Rata-rata keluar  : belum ada pengeluaran")
	} else {
		fmt.Printf("Rata-rata keluar  : Rp %.2f\n", rata)
	}

	if rasio, err := persentase(totalKeluar, totalMasuk); err != nil {
		fmt.Println("Rasio pengeluaran : belum ada pemasukan")
	} else {
		fmt.Printf("Rasio pengeluaran : %.1f%% dari pemasukan\n", rasio)
	}
}

// ============================================================
//  Program utama
// ============================================================

func main() {
	saldo := 0
	totalMasuk := 0
	totalKeluar := 0
	nMasuk := 0
	nKeluar := 0

	fmt.Println("Selamat datang di Dompet!")

	for {
		tampilkanMenu(saldo)

		pilihan := bacaBaris("Pilih: ")

		switch pilihan {

		case "1":
			jumlah, err := bacaAngka("Jumlah pemasukan: ")
			if err != nil {
				fmt.Println("[!]", err)
				continue
			}

			if err := validasiJumlah(jumlah); err != nil {
				fmt.Println("[!]", err)
				continue
			}

			keterangan := bacaBaris("Dari mana: ")

			saldo += jumlah
			totalMasuk += jumlah
			nMasuk++

			fmt.Printf("[OK] Tercatat: %s (%s). Saldo sekarang: %s\n",
				formatRupiah(jumlah), keterangan, formatRupiah(saldo))

		case "2":
			jumlah, err := bacaAngka("Jumlah pengeluaran: ")
			if err != nil {
				fmt.Println("[!]", err)
				continue
			}

			if err := validasiJumlah(jumlah); err != nil {
				fmt.Println("[!]", err)
				continue
			}

			if jumlah > saldo {
				fmt.Printf("[!] Saldo tidak cukup. Tersedia: %s\n", formatRupiah(saldo))
				continue
			}

			keterangan := bacaBaris("Untuk apa: ")

			saldo -= jumlah
			totalKeluar += jumlah
			nKeluar++

			fmt.Printf("[OK] Tercatat: %s (%s). Saldo sekarang: %s\n",
				formatRupiah(jumlah), keterangan, formatRupiah(saldo))

		case "3":
			tampilkanRingkasan(saldo, totalMasuk, totalKeluar, nMasuk, nKeluar)

		case "4":
			fmt.Println("Terima kasih.")
			return

		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}
```

---

## Penjelasan keputusan-keputusan penting

### 1. `formatRupiah` — kenapa kelompok pertama diperlakukan berbeda

Inti algoritmanya: ambil tiga digit dari belakang, buang, ulangi.

Untuk `1350000`:

| Putaran | `jumlah` masuk | `tigaDigit` | `jumlah` jadi | Masih ada sisa? | `hasil` |
|---|---|---|---|---|---|
| 1 | 1350000 | 0 | 1350 | ya | `.000` |
| 2 | 1350 | 350 | 1 | ya | `.350.000` |
| 3 | 1 | 1 | 0 | **tidak** | `1.350.000` |

Perhatikan kolom "masih ada sisa". Selama masih ada angka di depannya, kelompok itu **wajib tiga digit penuh** — karena `1.350.0` jelas salah.

Tapi kelompok **terakhir yang diproses** (yang paling depan) tidak boleh ditambali nol, kalau tidak hasilnya `001.350.000`.

Itulah kenapa ada `if jumlah > 0`. Pertanyaannya bukan "ini kelompok pertama?" melainkan **"apakah masih ada angka tersisa di depan?"** — dan setelah `jumlah = jumlah / 1000`, jawaban itu sudah tersedia gratis.

**`%03d` artinya:** tampilkan sebagai bilangan bulat, minimal 3 digit, tambali dengan nol di depan. Jadi `0` menjadi `000`, `35` menjadi `035`.

**Kalau versimu berbeda, tidak apa-apa** — banyak cara benar untuk soal ini. Yang penting kelima kasus ujinya lolos, termasuk `formatRupiah(50)` yang harus `"Rp 50"` bukan `"Rp 050"`.

**Soal penanganan negatif:** aturan aplikasi ini tidak mengizinkan saldo minus, jadi secara teori bagian itu tidak akan pernah jalan. Saya tetap menambahkannya karena `formatRupiah` adalah fungsi umum — nanti di Tahap 2 dan seterusnya ia akan dipakai di tempat yang belum terpikirkan sekarang.

**Ini kebiasaan yang layak dibentuk:** fungsi kecil serbaguna sebaiknya menangani masukan yang masuk akal secara umum, bukan hanya yang kebetulan muncul hari ini.

---

### 2. Urutan validasi pengeluaran

```go
	if err := validasiJumlah(jumlah); err != nil {   // 1. lebih dari nol?
		...
	}

	if jumlah > saldo {                              // 2. saldo cukup?
		...
	}
```

Urutan ini **wajib**, dan inilah kriteria uji nomor 8.

Kalau dibalik, pengeluaran `-50000` akan lolos pemeriksaan saldo — karena minus lima puluh ribu memang tidak melebihi saldo — lalu `saldo -= -50000` justru **menambah** saldo. User bisa mencetak uang.

Aturan umumnya: **periksa apakah masukannya masuk akal, sebelum memeriksa apakah masukannya memungkinkan.**

Ini persis pelajaran urutan kondisi dari Modul 02, sekarang dalam bentuk bug yang punya akibat nyata.

---

### 3. `continue`, bukan `break`

Ini jebakan Go yang penting dan sering menggigit pendatang dari bahasa lain.

```go
	for {
		switch pilihan {
		case "1":
			if err != nil {
				fmt.Println("[!]", err)
				continue     // ← kembali ke awal LOOP
			}
		}
	}
```

Kalau kamu menulis `break` di situ, yang terjadi bukan yang kamu harapkan: **`break` di dalam `switch` menghentikan `switch`-nya, bukan loopnya.** Programnya akan tetap lanjut ke putaran berikutnya — kebetulan hasilnya mirip di sini, tapi maksudnya berbeda dan di kode lain bisa jadi bug.

`continue` tidak punya ambiguitas ini: ia selalu merujuk ke loop.

Perhatikan juga `case "4"` memakai **`return`**, bukan `break`. Karena yang kita mau bukan keluar dari `switch`, dan bukan cuma keluar dari loop — tapi mengakhiri programnya. `return` dari `main` melakukan tepat itu.

---

### 4. Kenapa perhitungan dipisah jadi fungsi sendiri

`rataRata` dan `persentase` isinya hanya dua-tiga baris. Kenapa tidak ditulis langsung di tempatnya?

**Tiga alasan:**

**Namanya menjelaskan maksudnya.** `persentase(totalKeluar, totalMasuk)` langsung terbaca. `float64(totalKeluar) / float64(totalMasuk) * 100` menuntut pembacanya menerjemahkan dulu.

**Penanganan pembagian nol ada di satu tempat.** Kalau perhitungannya ditulis inline di tiga tempat berbeda, kamu harus ingat memeriksa nol di ketiganya — dan cepat atau lambat satu terlewat.

**Bisa diuji.** Di Modul 05 kamu akan menulis unit test. Fungsi kecil yang menerima masukan dan mengembalikan hasil sangat mudah diuji; kode yang tercampur dengan `fmt.Println` dan input user hampir tidak bisa.

> **Ini prinsip yang akan terus muncul sepanjang kurikulum: pisahkan *menghitung* dari *menampilkan*.**
>
> Perhatikan bahwa `rataRata` tidak mencetak apa pun — ia hanya menghitung dan mengembalikan hasilnya. Yang mencetak adalah `tampilkanRingkasan`.
>
> Pemisahan ini terlihat berlebihan untuk program 200 baris. Ia menjadi penyelamat saat aplikasimu punya API, tampilan web, dan laporan PDF yang semuanya butuh perhitungan yang sama.

---

### 5. Kenapa `float64(total) / float64(jumlahTransaksi)`

```go
	// BENAR
	return float64(total) / float64(jumlahTransaksi), nil

	// SALAH — dan compiler tidak protes
	return float64(total / jumlahTransaksi), nil
```

Di versi salah, pembagian terjadi **dulu** antara dua `int` — jadi sisanya dipotong — baru hasilnya diubah ke `float64`.

`rataRata(75000, 2)` seharusnya `37500.00`. Versi salah kebetulan juga benar di sini karena habis dibagi. Tapi `rataRata(100000, 3)`:

- Benar: `33333.33`
- Salah: `33333.00`

Selisihnya kecil, tidak ada error, dan tidak ada yang memberitahumu. Ini persis bug di soal A9 Modul 01 dan C6 Modul 02, sekarang muncul di kode yang kamu tulis sendiri.

**Pelajarannya, lagi: compiler menangkap kesalahan tipe, bukan kesalahan berpikir.**

---

### 6. `if rata, err := rataRata(...); err != nil`

Bentuk `if` dengan statement awal dari Modul 02 bagian 2.

`rata` dan `err` hanya hidup di dalam blok `if`/`else`. Karena `tampilkanRingkasan` memanggil dua perhitungan berbeda yang sama-sama menghasilkan `(float64, error)`, tanpa bentuk ini kamu harus mencari nama berbeda untuk pasangan kedua (`rata2`, `err2`) — dan variabel bernama `err2` adalah tanda pertama kode yang mulai berantakan.

---

### 7. Kenapa error, bukan langsung mencetak pesan

`rataRata` bisa saja ditulis begini:

```go
func rataRata(total, n int) float64 {
	if n == 0 {
		fmt.Println("belum ada transaksi")
		return 0
	}
	return float64(total) / float64(n)
}
```

Kelihatan lebih sederhana. Tapi ada dua masalah:

**Fungsi ini memutuskan sesuatu yang bukan urusannya.** Ia memaksa pesan tertentu, dalam bahasa tertentu, ke layar terminal. Kalau nanti di Tahap 6 fungsi yang sama dipakai oleh REST API, pesan itu akan tercetak ke log server, bukan terkirim ke pengguna.

**Pemanggilnya kehilangan pilihan.** Dengan `error`, pemanggil bisa memutuskan sendiri: tampilkan pesan, pakai nilai default, atau hentikan program. Dengan `fmt.Println` di dalam, tidak ada pilihan.

> **Aturan yang layak kamu pegang mulai sekarang: fungsi yang menghitung sebaiknya tidak mencetak.** Ia melaporkan masalah lewat `error`, dan pemanggilnya yang memutuskan apa yang harus dilakukan.

Ini alasan sebenarnya di balik pola `(hasil, error)` yang ada di mana-mana di Go.

---

## Keterbatasan yang disengaja

Program ini punya kekurangan yang **belum bisa diperbaiki** dengan konsep Modul 01–02:

| Kekurangan | Diperbaiki di |
|---|---|
| Tidak menyimpan riwayat transaksi, hanya totalnya | Tahap 2 (slice) |
| Tidak ada kategori pengeluaran | Tahap 2 (map) |
| `main` mulai kepanjangan, `case` isinya menumpuk | Tahap 2–3 (struct & method) |
| Data hilang saat program ditutup | Tahap 4 (file) |
| Rata-rata tampil `Rp 37500.00`, bukan `Rp 37.500` | lihat tantangan di bawah |
| Tidak ada satu pun test | Tahap 4 (`go test`) |

**Perhatikan baris ketiga.** Kalau saat mengerjakan kamu merasa `main` mulai terasa sesak dan berulang — itu bukan kesalahanmu. Itu memang batas dari alat yang kamu punya sekarang.

Rasa sesak itu justru berharga: itu yang membuat struct dan method di Tahap 2–3 terasa seperti kelegaan, bukan aturan hafalan.

---

## Tantangan tambahan

Kalau versimu sudah lolos semua kriteria dan kamu masih punya tenaga:

**1. Rata-rata dalam format rupiah.**
`Rp 37500.00` jelek. Buat agar tampil `Rp 37.500`. Petunjuk: kamu sudah punya `formatRupiah`, tapi ia menerima `int` sementara rata-rata bertipe `float64`. Pikirkan cara mengubahnya — dan pikirkan apakah sebaiknya dipotong atau dibulatkan. (Untuk uang, jawabannya ada di Modul 01.)

**2. Batas maksimal transaksi.**
Tolak transaksi di atas Rp 100.000.000 dengan pesan yang jelas. Di mana pemeriksaan ini paling tepat ditaruh — di `validasiJumlah`, atau di tempat lain? Pertimbangkan: apakah batas itu aturan universal, atau aturan khusus aplikasi ini?

**3. Menu 5: reset.**
Kembalikan semua ke nol, tapi minta konfirmasi dulu (`"Yakin? (y/n)"`). Ini melatih membaca input teks dan membandingkan string — dan mengingatkan kembali soal huruf besar-kecil: apakah `Y` juga diterima?

**4. Peringatan saldo menipis.**
Kalau setelah pengeluaran saldo tersisa di bawah 10% dari total pemasukan, tampilkan peringatan. Perhatikan: ini butuh persentase, jadi hati-hati dengan pembagian bilangan bulat lagi.

Kerjakan yang menarik buatmu saja. Keempatnya menambah sesuatu yang nyata, bukan sekadar latihan mengetik.

---

## Selanjutnya

Bilang ke saya:

> **"Proyek tahap 1 selesai, koreksi kode saya"**

Saya baca `punyaku/main.go`, tunjukkan yang bisa diperbaiki, dan siapkan **Tahap 2** — di mana Dompet mulai benar-benar menyimpan riwayat transaksi, dan kamu akan melihat sendiri kenapa slice dan struct itu ada.
