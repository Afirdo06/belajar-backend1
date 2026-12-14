# Modul 02 — Kontrol Alur & Fungsi

**Estimasi:** 10 jam (1,5 hari)
**Prasyarat:** Modul 01 selesai, Tes Pemahaman sudah dijawab

---

## Sebelum kita mulai

Di Modul 01, semua programmu berjalan lurus dari atas ke bawah dan hasilnya selalu sama. Sekarang kodemu akan bisa **memilih jalan**, **mengulang**, dan **dipecah jadi bagian-bagian yang bisa dipakai ulang**.

Ini modul di mana Go mulai terasa seperti bahasa yang utuh.

Cara belajarnya sama: buka VS Code di sebelah materi ini, ketik ulang setiap contoh, jalankan, lihat hasilnya.

Dua hal khusus untuk modul ini:

**Kamu akan membuat program yang tidak mau berhenti.** Itu bagian dari latihannya. Cara menghentikannya: tekan **`Ctrl + C`** di terminal. Ingat sekarang.

**Setengah modul ini tentang fungsi, dan fungsi adalah konsep besar.** Kalau bagian itu terasa lebih lambat dari bagian perulangan, itu wajar — memang lebih berat.

Kabar baiknya: Go menyederhanakan banyak hal di sini. Bahasa lain punya `for`, `while`, `do-while`, dan `foreach`. **Go hanya punya `for`.** Satu kata kunci untuk semua jenis perulangan.

---

## 1. `if` — membuat program bisa memilih

```go
package main

import "fmt"

func main() {
	umur := 20

	if umur >= 17 {
		fmt.Println("Boleh membuat KTP")
	}
}
```

Cara membacanya persis seperti bahasa Indonesia: *"kalau umur lebih besar atau sama dengan 17, tampilkan pesan itu."*

**Perhatikan dua hal yang berbeda dari kebanyakan bahasa lain:**

**Tidak ada kurung di sekeliling kondisi.** Bukan `if (umur >= 17)`, tapi `if umur >= 17`. Kalau kamu menambahkan kurung, Go tidak error — tapi `gofmt` akan menghapusnya saat kamu menyimpan.

**Kurung kurawal wajib**, bahkan untuk satu baris. Tidak ada bentuk singkat tanpa kurawal. Dan `{` harus berada di **baris yang sama** dengan `if`:

```go
	// DITOLAK — kurawal pindah baris
	if umur >= 17
	{
		fmt.Println("Boleh")
	}
```

Ini menghasilkan `syntax error`. Alasannya berkaitan dengan cara Go menyisipkan titik koma otomatis di akhir baris — kalau `{` pindah ke baris berikutnya, Go mengira perintah `if`-mu sudah selesai.

Kamu tidak perlu menghafal aturannya. Cukup: **`{` selalu di baris yang sama.**

> **Kenapa Go begitu kaku soal ini?** Karena di bahasa lain, gaya penulisan kurawal jadi bahan perdebatan tak berujung antar programmer. Go memutuskannya sekali untuk semua orang, dan `gofmt` menegakkannya. Hasilnya: semua kode Go di dunia terlihat sama, dan kamu bisa membaca kode siapa pun tanpa penyesuaian.

### Kondisi harus benar-benar `bool`

```go
	angka := 1

	if angka {                  // DITOLAK
		fmt.Println("halo")
	}
```

```
non-boolean condition in if statement
```

Di banyak bahasa, `1` dianggap "benar" dan `0` dianggap "salah". Go menolak konsep itu. Kondisi harus menghasilkan `bool`, tanpa tafsir:

```go
	if angka == 1 {
		fmt.Println("halo")
	}
```

Kelihatannya cuma menambah ketikan. Tapi ini menghilangkan seluruh kelas bug yang di bahasa lain muncul dari nilai yang "dianggap benar" padahal maksudmu bukan itu.

### `else` dan `else if`

```go
package main

import "fmt"

func main() {
	nilai := 82

	if nilai >= 90 {
		fmt.Println("Grade A")
	} else if nilai >= 80 {
		fmt.Println("Grade B")
	} else if nilai >= 70 {
		fmt.Println("Grade C")
	} else {
		fmt.Println("Grade D")
	}
}
```

**Perhatikan `} else {` ditulis dalam satu baris** dengan kurawal penutup sebelumnya. Ini juga bukan pilihan gaya — kalau `else` ditaruh di baris baru, Go menolaknya. Alasannya sama seperti tadi.

### Aturan urutan yang wajib kamu pahami

> **Go memeriksa kondisi berurutan dari atas, dan berhenti di kondisi pertama yang benar. Sisanya tidak diperiksa sama sekali.**

Bayangkan satpam dengan daftar pertanyaan. Dia bertanya dari atas ke bawah. Begitu ada satu jawaban yang cocok, dia langsung menyuruhmu masuk lewat pintu itu — pertanyaan sisanya tidak ditanyakan lagi.

Mari lihat kenapa itu berbahaya:

```go
	nilai := 95

	if nilai >= 60 {
		fmt.Println("D")
	} else if nilai >= 90 {
		fmt.Println("A")
	}
```

Jalankan. Hasilnya **`D`**.

Nilai 95 mendapat D, karena pertanyaan pertama ("apakah 95 ≥ 60?") sudah dijawab ya. Cabang `>= 90` tidak pernah tercapai.

Kondisi `>= 60` terlalu longgar untuk ditaruh di atas — semua nilai di atas 90 juga di atas 60, jadi mereka tertangkap lebih dulu.

> **Aturannya: susun kondisi dari yang paling ketat ke yang paling longgar.**

Kesalahan ini akan muncul lagi dalam bentuk berbeda di modul ini. Itu disengaja.

---

## 2. `if` dengan statement awal — bentuk khas Go

Ini bentuk yang tidak ada di kebanyakan bahasa lain, dan kamu akan melihatnya **di mana-mana** dalam kode Go nyata. Lebih baik dikenalkan sekarang.

```go
	if nilai := hitungSesuatu(); nilai > 100 {
		fmt.Println("Besar:", nilai)
	}
```

Ada dua bagian dipisah titik koma: **jalankan sesuatu dulu**, lalu **periksa hasilnya**.

Bandingkan dengan cara biasa:

```go
	nilai := hitungSesuatu()
	if nilai > 100 {
		fmt.Println("Besar:", nilai)
	}
```

Hasilnya sama. Bedanya satu hal penting: **di bentuk pertama, `nilai` hanya hidup di dalam blok `if`.** Setelah kurawal ditutup, variabel itu lenyap.

```go
	if nilai := 150; nilai > 100 {
		fmt.Println(nilai)     // boleh
	}

	fmt.Println(nilai)         // DITOLAK: undefined: nilai
```

**Kenapa itu bagus?** Karena variabel yang hanya dibutuhkan untuk satu pemeriksaan tidak berkeliaran mengotori sisa fungsimu. Semakin sedikit variabel yang hidup di suatu tempat, semakin sedikit yang bisa salah.

Variabelnya juga bisa dipakai di bagian `else`:

```go
	if nilai := 50; nilai > 100 {
		fmt.Println("besar:", nilai)
	} else {
		fmt.Println("kecil:", nilai)     // masih terlihat di sini
	}
```

Bentuk ini akan jadi napas sehari-harimu nanti, terutama untuk memeriksa error:

```go
	if err := simpanData(); err != nil {
		fmt.Println("gagal:", err)
	}
```

Kita sampai ke sana di bagian 12.

---

## 3. Membuat kondisi rumit tetap terbaca

Bagian ini bukan sintaks baru. Ini cara menulis yang membedakan kode pemula dan kode yang layak masuk proyek nyata.

Misalnya ada empat syarat yang harus dipenuhi sebelum pesanan diproses. Cara yang paling langsung terpikir:

```go
	if user != nil {
		if user.Aktif {
			if stok >= jumlah {
				if saldo >= total {
					fmt.Println("Pesanan diproses")
				} else {
					fmt.Println("Saldo kurang")
				}
			} else {
				fmt.Println("Stok habis")
			}
		} else {
			fmt.Println("Akun tidak aktif")
		}
	} else {
		fmt.Println("User tidak ditemukan")
	}
```

Kode ini **benar**. Tapi untuk tahu apa yang terjadi kalau stok habis, matamu harus melacak `else` mana pasangan `if` mana, melewati tumpukan kurawal.

Sekarang bandingkan:

```go
	if user == nil {
		fmt.Println("User tidak ditemukan")
		return
	}

	if !user.Aktif {
		fmt.Println("Akun tidak aktif")
		return
	}

	if stok < jumlah {
		fmt.Println("Stok habis")
		return
	}

	if saldo < total {
		fmt.Println("Saldo kurang")
		return
	}

	fmt.Println("Pesanan diproses")
```

Isinya identik. Tapi setiap syarat sekarang berdiri sendiri, bisa dibaca satu per satu, dan jalur suksesnya ada di paling bawah tanpa indentasi sama sekali.

Cara ini namanya **guard clause** — "penjaga". Idenya: periksa dulu semua alasan untuk **gagal**, keluar segera kalau ketemu, dan apa pun yang lolos sampai bawah pasti valid.

Seperti satpam di lobi gedung: dia tidak menuntunmu ke lift lalu memeriksamu di dalam. Dia menghentikanmu di pintu kalau ada yang tidak beres.

> **Ini bukan sekadar selera. Gaya guard clause adalah cara idiomatik menulis Go**, dan kamu akan melihatnya di hampir semua kode Go profesional. Membiasakannya sekarang berarti tidak perlu mengubah kebiasaan nanti.

Kata `return` artinya "keluar dari fungsi ini sekarang". Kita bahas lengkap di bagian 10.

---

## 4. `switch` — dan kejutan menyenangkan dari Go

```go
package main

import "fmt"

func main() {
	hari := 3

	switch hari {
	case 1:
		fmt.Println("Senin")
	case 2:
		fmt.Println("Selasa")
	case 3:
		fmt.Println("Rabu")
	default:
		fmt.Println("Hari tidak dikenal")
	}
}
```

Kalau kamu pernah melihat `switch` di bahasa lain, ada satu hal yang hilang di sini.

**Tidak ada `break`.**

Di bahasa seperti C, Java, JavaScript, dan PHP, setiap `case` harus diakhiri `break`. Kalau lupa, eksekusi "jatuh" ke case berikutnya dan ikut dijalankan — bug klasik yang sudah menjebak programmer selama puluhan tahun.

**Go membalik aturannya.** Setiap `case` otomatis berhenti setelah selesai. Tidak ada yang jatuh ke bawah, tidak ada yang perlu diingat.

Ini salah satu contoh terbaik dari filosofi Go: kalau sebuah bawaan bahasa lebih sering menyebabkan bug daripada menolong, ganti bawaannya.

### Beberapa nilai dalam satu `case`

```go
	hari := 6

	switch hari {
	case 6, 7:
		fmt.Println("Akhir pekan")
	default:
		fmt.Println("Hari kerja")
	}
```

Cukup pisahkan dengan koma. Tidak perlu trik apa pun.

### `switch` juga menerima statement awal

Sama seperti `if`:

```go
	switch hari := waktuSekarang(); hari {
	case 6, 7:
		fmt.Println("Akhir pekan")
	default:
		fmt.Println("Hari kerja")
	}
```

### `switch` tanpa kondisi — pengganti `if/else if` berantai

Ini bentuk yang sangat berguna dan sering dipakai:

```go
package main

import "fmt"

func main() {
	nilai := 82

	switch {
	case nilai >= 90:
		fmt.Println("Grade A")
	case nilai >= 80:
		fmt.Println("Grade B")
	case nilai >= 70:
		fmt.Println("Grade C")
	default:
		fmt.Println("Grade D")
	}
}
```

Perhatikan: **tidak ada apa pun setelah kata `switch`.**

Artinya "cari `case` pertama yang kondisinya benar". Setiap `case` sekarang berisi perbandingan lengkap, bukan sekadar nilai.

Bandingkan dengan versi `if/else if` di bagian 1 — isinya sama persis, tapi versi `switch` lebih rapi karena tidak ada `} else if` yang berulang.

**Kapan pakai yang mana:**

| Situasi | Pakai |
|---|---|
| Membandingkan satu nilai dengan daftar nilai tetap | `switch nilai { case ... }` |
| Kondisi berupa rentang atau logika rumit | `switch { case ... }` |
| Hanya satu atau dua kemungkinan | `if` biasa |

**Peringatan:** `switch` tanpa kondisi juga memeriksa **berurutan dari atas**. Jebakan urutan yang sama persis berlaku di sini:

```go
	switch {
	case nilai >= 60:        // terlalu longgar, ditaruh di atas
		fmt.Println("D")
	case nilai >= 90:        // tidak akan pernah tercapai
		fmt.Println("A")
	}
```

Mengganti `if/else if` dengan `switch` membuat kodemu lebih rapi, bukan lebih kebal terhadap kesalahan urutan.

### `fallthrough` — kalau kamu memang mau jatuh ke bawah

Karena Go tidak jatuh otomatis, ada kata kunci khusus untuk memaksanya:

```go
	switch peran {
	case "admin":
		fmt.Println("Akses penuh")
		fallthrough
	case "editor":
		fmt.Println("Bisa edit konten")
	case "viewer":
		fmt.Println("Hanya bisa lihat")
	}
```

Untuk `peran := "admin"`, hasilnya:

```
Akses penuh
Bisa edit konten
```

Perhatikan bahwa `fallthrough` **tidak memeriksa kondisi case berikutnya** — ia langsung menjalankan isinya. Dan ia hanya jatuh **satu tingkat**, tidak terus ke bawah.

**Seberapa sering ini dipakai?** Hampir tidak pernah. Kamu mungkin menulis puluhan ribu baris Go tanpa sekali pun membutuhkannya.

Nilai sebenarnya dari `fallthrough` adalah ia harus **ditulis eksplisit**. Kalau kamu melihatnya di kode, kamu tahu itu disengaja — bukan `break` yang lupa ditulis. Perbedaan antara "sengaja" dan "lupa" itu yang selama ini hilang di bahasa lain.

---

## 5. `for` — satu-satunya perulangan di Go

Bahasa lain punya `for`, `while`, `do-while`, dan `foreach`. Go hanya punya `for`, tapi dengan empat bentuk penulisan yang berbeda.

Ini penyederhanaan yang nyata: kamu belajar satu kata kunci, bukan empat.

### Bentuk 1: klasik, dengan penghitung

```go
package main

import "fmt"

func main() {
	for i := 1; i <= 5; i++ {
		fmt.Println("Perulangan ke-", i)
	}
}
```

Bagian dalam kurung — eh, tidak ada kurung di Go. Bagian setelah `for` terdiri dari tiga hal dipisah titik koma:

```
for  i := 1  ;  i <= 5  ;  i++  {
     ┬──────    ┬──────    ┬───
     │          │          └── dijalankan setiap selesai satu putaran
     │          └───────────── syarat untuk lanjut
     └──────────────────────── nilai awal, dijalankan sekali
```

Urutan kerjanya:

1. `i := 1` dijalankan **sekali saja**, di awal
2. Cek `i <= 5`. Kalau benar → jalankan isi `{ }`. Kalau salah → loop berhenti
3. Setelah isi selesai, jalankan `i++`
4. Kembali ke langkah 2

Mari telusuri supaya benar-benar jelas:

| `i` | `i <= 5`? | Yang terjadi |
|---|---|---|
| 1 | benar | cetak "ke- 1", lalu `i` jadi 2 |
| 2 | benar | cetak "ke- 2", lalu `i` jadi 3 |
| 3 | benar | cetak "ke- 3", lalu `i` jadi 4 |
| 4 | benar | cetak "ke- 4", lalu `i` jadi 5 |
| 5 | benar | cetak "ke- 5", lalu `i` jadi 6 |
| 6 | **salah** | loop berhenti |

Perhatikan: `i` sempat bernilai 6, tapi isinya tidak pernah dijalankan untuk nilai itu — pengecekan terjadi **sebelum** isi.

**Variabel `i` hanya hidup di dalam loop.** Setelah loop selesai, ia lenyap:

```go
	for i := 1; i <= 5; i++ {
		fmt.Println(i)
	}

	fmt.Println(i)     // DITOLAK: undefined: i
```

Ini berbeda dari beberapa bahasa lain di mana `i` masih bisa diakses setelah loop. Go membersihkannya, dan itu satu hal lagi yang tidak bisa salah.

### Kesalahan yang akan kamu buat: kelebihan satu putaran

Ini kesalahan paling umum dalam pemrograman, sampai punya nama sendiri: *off-by-one error*.

```go
	// Maksudnya 5 kali
	for i := 0; i <= 5; i++ {
		fmt.Print("*")
	}
```

Hitung bintangnya. **Enam**, bukan lima. Karena `i` mengambil nilai 0, 1, 2, 3, 4, 5 — itu enam nilai.

Dua pola aman yang sebaiknya kamu hafal:

```go
	for i := 0; i < n; i++      // mulai dari 0  → pakai <
	for i := 1; i <= n; i++     // mulai dari 1  → pakai <=
```

Keduanya menghasilkan tepat `n` putaran. Pola pertama yang paling sering dipakai, karena penomoran data di Go dimulai dari 0 (Modul 03).

### Bentuk 2: `for` sebagai `while`

Kalau kamu tidak tahu berapa kali harus mengulang, buang bagian pertama dan ketiga:

```go
package main

import "fmt"

func main() {
	saldo := 100000
	hari := 0

	for saldo > 0 {
		saldo -= 30000
		hari++
		fmt.Printf("Hari %d, sisa saldo: %d\n", hari, saldo)
	}

	fmt.Printf("Saldo habis dalam %d hari\n", hari)
}
```

```
Hari 1, sisa saldo: 70000
Hari 2, sisa saldo: 40000
Hari 3, sisa saldo: 10000
Hari 4, sisa saldo: -20000
Saldo habis dalam 4 hari
```

Yang tersisa hanya kondisinya. Cara membacanya: *"selama saldo masih di atas nol, terus lakukan ini."*

Di bahasa lain ini ditulis `while saldo > 0`. Di Go, kata `while` tidak ada — dan tidak perlu ada, karena `for` sudah menanganinya.

### Bentuk 3: `for` tanpa henti

Buang semuanya:

```go
	for {
		fmt.Println("Ini berjalan selamanya")
	}
```

Ini **infinite loop yang disengaja**. Kelihatannya tidak berguna, tapi justru ini bentuk yang dipakai untuk program yang harus terus berjalan: server yang menunggu permintaan, menu yang berulang sampai user memilih keluar.

Yang membuatnya berguna adalah cara keluarnya, yaitu `break` — bagian 6.

### Infinite loop yang TIDAK disengaja

Sekarang bagian yang saya janjikan. Ketik ini dan jalankan:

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

Layarmu akan dipenuhi angka `1` yang tidak berhenti.

**Tekan `Ctrl + C` sekarang.**

Apa yang terjadi? `i` tidak pernah berubah. Nilainya 1 terus, jadi `i <= 5` selamanya benar.

Perbaikannya:

```go
	for i <= 5 {
		fmt.Println(i)
		i++              // ← ini yang tadi hilang
	}
```

**Dua penyebab infinite loop, hampir selalu:**

1. Lupa mengubah variabel yang dipakai di kondisi
2. Mengubahnya ke arah yang salah — misalnya `i--` padahal kondisinya `i <= 5`

> **Kebiasaan yang menyelamatkan:** setiap kali menulis `for` bentuk kondisi, langsung tanyakan — *"apa yang akan membuat kondisi ini akhirnya menjadi salah?"*
>
> Kalau kamu tidak bisa menjawabnya dengan yakin, loop-mu bermasalah.

Perhatikan juga: kalau kamu memakai **bentuk 1** (`for i := 1; i <= 5; i++`), masalah ini tidak mungkin terjadi — karena `i++` sudah menjadi bagian dari strukturnya dan tidak bisa terlupa.

**Itu sebabnya: kalau jumlah putaran diketahui, pakai bentuk 1.** Bentuk 2 hanya untuk kondisi yang benar-benar tidak bisa dihitung di awal.

### Bentuk 4: `for range`

Bentuk keempat dipakai untuk menelusuri kumpulan data. Kita bahas lengkap di Modul 03 saat kumpulan datanya sudah kamu kenal, tapi ini cicipannya di atas teks:

```go
	for i, huruf := range "Halo" {
		fmt.Printf("posisi %d: %c\n", i, huruf)
	}
```

```
posisi 0: H
posisi 1: a
posisi 2: l
posisi 3: o
```

`range` memberi dua nilai setiap putaran: posisi dan isinya. Perhatikan posisi dimulai dari **0**, bukan 1 — ini akan jadi tema besar di Modul 03.

---

## 6. `break` dan `continue`

Dua perintah untuk mengendalikan loop dari dalam.

**`break` — hentikan loop sepenuhnya:**

```go
	for i := 1; i <= 10; i++ {
		if i == 5 {
			break
		}
		fmt.Print(i, " ")
	}
	fmt.Println()
	// 1 2 3 4
```

**`continue` — lewati putaran ini saja:**

```go
	for i := 1; i <= 10; i++ {
		if i%2 != 0 {
			continue
		}
		fmt.Print(i, " ")
	}
	fmt.Println()
	// 2 4 6 8 10
```

**Bedanya dalam satu kalimat:**

- `break` = "sudahi loop ini"
- `continue` = "lewati putaran ini, lanjut ke berikutnya"

Analoginya seperti memeriksa sekumpulan barang di ban berjalan. `continue` artinya "yang ini lewat, ambil berikutnya". `break` artinya "sudah cukup, matikan mesinnya".

### `break` yang membuat `for {}` berguna

Ingat bentuk 3 tadi? Inilah pasangannya:

```go
package main

import "fmt"

func main() {
	saldo := 500000

	for {
		fmt.Println("\n1. Cek Saldo")
		fmt.Println("2. Keluar")
		fmt.Print("Pilih: ")

		var pilihan int
		fmt.Scanln(&pilihan)

		if pilihan == 2 {
			fmt.Println("Terima kasih.")
			break                       // satu-satunya jalan keluar
		}

		if pilihan == 1 {
			fmt.Println("Saldo:", saldo)
			continue
		}

		fmt.Println("Pilihan tidak valid.")
	}
}
```

Ini pola standar untuk menu yang berjalan sampai user memilih keluar.

> **Soal `fmt.Scanln(&pilihan)`:** ini cara membaca ketikan user. Tanda `&` berarti "beri tahu Scanln di mana letak kotak `pilihan`, supaya ia bisa mengisinya". Penjelasan lengkap soal `&` ada di Modul 03 (pointer) — untuk sekarang cukup tiru bentuknya.

### `break` di loop bersarang

Loop bisa dimasukkan ke dalam loop lain:

```go
	for i := 1; i <= 3; i++ {
		for j := 1; j <= 3; j++ {
			fmt.Printf("%d x %d = %d\t", i, j, i*j)
		}
		fmt.Println()
	}
```

```
1 x 1 = 1	1 x 2 = 2	1 x 3 = 3
2 x 1 = 2	2 x 2 = 4	2 x 3 = 6
3 x 1 = 3	3 x 2 = 6	3 x 3 = 9
```

**Cara memahaminya:** loop dalam menyelesaikan **seluruh** putarannya untuk **setiap satu** putaran loop luar.

Seperti jarum jam: untuk setiap satu putaran jarum jam, jarum menit berputar penuh 60 kali. Jarum jam adalah loop luar, jarum menit loop dalam.

Jadi di atas: loop luar 3 kali, setiap kali loop dalam 3 kali → total 9 kali. Loop bersarang **mengalikan**, bukan menjumlahkan.

Sekarang, `break` di dalamnya:

```go
	for i := 1; i <= 3; i++ {
		for j := 1; j <= 3; j++ {
			if j == 2 {
				break
			}
			fmt.Printf("%d-%d ", i, j)
		}
	}
	// 1-1 2-1 3-1
```

`break` hanya keluar dari loop **terdekat** — loop dalam. Loop luar tetap berjalan tiga kali.

**Kalau kamu ingin keluar dari dua tingkat sekaligus**, Go punya label:

```go
Luar:
	for i := 1; i <= 3; i++ {
		for j := 1; j <= 3; j++ {
			if j == 2 {
				break Luar          // keluar dari loop berlabel "Luar"
			}
			fmt.Printf("%d-%d ", i, j)
		}
	}
	// 1-1
```

Label ditulis sebelum loop, diakhiri titik dua.

**Seberapa sering ini dipakai?** Jarang. Kalau kamu membutuhkannya, biasanya kodemu lebih baik dipecah menjadi fungsi terpisah dengan `return` — dan `return` keluar dari **semua** loop sekaligus. Kita sampai ke fungsi sebentar lagi.

### Peringatan untuk nanti

Loop bersarang mengalikan jumlah pekerjaan. Loop 1.000 × 1.000 = satu juta putaran.

Untuk perhitungan biasa itu masih cepat. Tapi kalau di dalam loop ada permintaan ke database, kamu baru saja membuat **satu juta permintaan database**, dan aplikasimu mati.

Masalah ini punya nama: **N+1 problem**, dan sering ditanyakan saat interview. Kamu belum belajar database, jadi belum bisa membuat kesalahan ini — saya menyebutkannya supaya nanti kamu sudah punya gambarannya.

Yang sudah bisa kamu pegang sekarang: **hati-hati menaruh operasi berat di dalam loop.**

---

## 7. Fungsi — memberi nama pada sepotong pekerjaan

Sekarang bagian besar kedua di modul ini.

### Masalah yang dipecahkan fungsi

Misalnya kamu menghitung luas tiga lingkaran:

```go
	luas1 := 3.14159 * 7 * 7
	luas2 := 3.14159 * 10 * 10
	luas3 := 3.14159 * 2.5 * 2.5
```

Rumus yang sama ditulis tiga kali. Tiga masalah muncul:

1. Kalau rumusnya salah, kamu harus memperbaikinya di tiga tempat — dan mungkin melewatkan satu
2. Kalau kamu ingin memakai `math.Pi` yang lebih teliti, ubah tiga tempat
3. Membaca `3.14159 * 7 * 7` tidak langsung memberi tahu bahwa ini "luas lingkaran"

Fungsi memecahkan ketiganya:

```go
package main

import (
	"fmt"
	"math"
)

func luasLingkaran(jariJari float64) float64 {
	return math.Pi * jariJari * jariJari
}

func main() {
	fmt.Printf("%.2f\n", luasLingkaran(7))
	fmt.Printf("%.2f\n", luasLingkaran(10))
	fmt.Printf("%.2f\n", luasLingkaran(2.5))
}
```

```
153.94
314.16
19.63
```

Rumusnya ada di **satu tempat**. Namanya menjelaskan maksudnya. Dan memakainya jadi sependek `luasLingkaran(7)`.

### Membedah sebuah fungsi

```go
func luasLingkaran(jariJari float64) float64 {
	return math.Pi * jariJari * jariJari
}
```

| Bagian | Apa itu |
|---|---|
| `func` | Kata kunci: "ini sebuah fungsi" |
| `luasLingkaran` | Nama fungsinya |
| `jariJari float64` | **Parameter** — nilai yang harus diberikan saat memanggilnya, beserta tipenya |
| `float64` (setelah kurung) | **Tipe nilai yang dikembalikan** |
| `return ...` | Nilai yang dikirim balik ke pemanggil |

Perhatikan **tipenya ditulis setelah nama**, bukan sebelum. Ini berlaku di seluruh Go: `jariJari float64`, bukan `float64 jariJari`. Awalnya terasa terbalik, tapi konsisten dengan `var nama string` yang sudah kamu pelajari.

### Beberapa parameter

```go
func luasPersegiPanjang(panjang float64, lebar float64) float64 {
	return panjang * lebar
}
```

Kalau tipenya sama dan berurutan, boleh disingkat:

```go
func luasPersegiPanjang(panjang, lebar float64) float64 {
	return panjang * lebar
}
```

Bentuk singkat ini yang lazim dipakai.

### Fungsi tanpa nilai kembali

Tidak semua fungsi menghasilkan nilai. Sebagian hanya "melakukan sesuatu":

```go
func sapa(nama string) {
	fmt.Printf("Halo, %s!\n", nama)
}
```

Tidak ada tipe setelah kurung, dan tidak ada `return`. Fungsi ini mencetak, tidak mengembalikan apa-apa.

### Urutan penulisan fungsi tidak penting

```go
package main

import "fmt"

func main() {
	fmt.Println(tambah(3, 4))    // dipanggil di sini
}

func tambah(a, b int) int {      // ditulis di bawah — tidak masalah
	return a + b
}
```

Go membaca seluruh file dulu sebelum menjalankannya, jadi ia sudah tahu semua fungsi yang ada. Kamu bebas menyusunnya sesuai yang paling enak dibaca.

**Kebiasaan yang umum:** `func main` ditaruh di atas, fungsi-fungsi pendukungnya di bawah. Pembaca melihat gambaran besarnya dulu, baru detailnya.

### `return` menghentikan fungsi seketika

```go
func cekUmur(umur int) string {
	if umur < 0 {
		return "Umur tidak valid"     // fungsi berhenti DI SINI
	}

	if umur < 17 {
		return "Anak-anak"
	}

	return "Dewasa"
}
```

Begitu `return` dijalankan, sisa fungsi tidak pernah dieksekusi. Inilah yang membuat pola guard clause di bagian 3 bekerja.

Ini juga jawaban untuk masalah `break` di loop bersarang tadi — `return` keluar dari **semua** loop sekaligus:

```go
func cariAngka(target int) bool {
	for i := 1; i <= 100; i++ {
		for j := 1; j <= 100; j++ {
			if i*j == target {
				return true          // langsung keluar dari kedua loop
			}
		}
	}
	return false
}
```

Jauh lebih bersih daripada memakai label.

---

## 8. Beberapa nilai kembali sekaligus

Ini salah satu ciri khas Go yang paling berguna, dan tidak ada di banyak bahasa lain.

**Sebuah fungsi Go bisa mengembalikan lebih dari satu nilai.**

```go
package main

import "fmt"

func bagi(a, b int) (int, int) {
	hasil := a / b
	sisa := a % b
	return hasil, sisa
}

func main() {
	h, s := bagi(17, 5)

	fmt.Println("Hasil:", h)   // 3
	fmt.Println("Sisa:", s)    // 2
}
```

Tipe kembaliannya ditulis dalam kurung: `(int, int)`. Saat memanggilnya, kamu menampung keduanya sekaligus: `h, s := bagi(17, 5)`.

### Pola terpenting di seluruh Go: `(hasil, error)`

Sekarang alasan sebenarnya fitur ini ada.

Masalahnya: apa yang harus dilakukan sebuah fungsi kalau gagal? Fungsi `bagi` di atas akan **crash** kalau `b` bernilai 0.

Go menjawabnya dengan mengembalikan **dua** nilai: hasilnya, dan penjelasan kalau ada yang salah.

```go
package main

import (
	"errors"
	"fmt"
)

func bagi(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("tidak bisa membagi dengan nol")
	}
	return a / b, nil
}

func main() {
	hasil, err := bagi(10, 2)
	if err != nil {
		fmt.Println("Gagal:", err)
	} else {
		fmt.Println("Hasil:", hasil)
	}

	hasil2, err2 := bagi(10, 0)
	if err2 != nil {
		fmt.Println("Gagal:", err2)
	} else {
		fmt.Println("Hasil:", hasil2)
	}
}
```

```
Hasil: 5
Gagal: tidak bisa membagi dengan nol
```

Perhatikan polanya:

- **Kalau berhasil:** kembalikan hasilnya dan `nil` sebagai error. `nil` artinya "tidak ada apa-apa".
- **Kalau gagal:** kembalikan nilai kosong (biasanya zero value) dan sebuah error yang menjelaskan apa yang terjadi.
- **Yang memanggil wajib memeriksa** `if err != nil` sebelum memakai hasilnya.

> **Ini akan jadi napas sehari-harimu di Go.**
>
> Kamu akan menulis `if err != nil` ribuan kali. Sebagian orang mengeluhkannya sebagai bertele-tele. Sebagian lain menyukainya karena **setiap kemungkinan gagal terlihat jelas di kodenya** — tidak ada kegagalan yang tersembunyi dan meledak entah di mana.
>
> Kita bahas error secara mendalam di Modul 05. Untuk sekarang, cukup kenali polanya dan biasakan memeriksanya.

Ingat bentuk `if` dengan statement awal dari bagian 2? Inilah kegunaan utamanya:

```go
	if hasil, err := bagi(10, 0); err != nil {
		fmt.Println("Gagal:", err)
	} else {
		fmt.Println("Hasil:", hasil)
	}
```

Satu baris lebih pendek, dan `hasil` serta `err` tidak berkeliaran setelah blok selesai.

### `_` — membuang nilai yang tidak kamu butuhkan

Go menolak variabel yang tidak dipakai. Jadi apa yang terjadi kalau kamu hanya butuh salah satu dari dua nilai kembalian?

```go
	hasil, err := bagi(10, 2)
	fmt.Println(hasil)
	// DITOLAK: declared and not used: err
```

Di sinilah `_` (garis bawah) berguna:

```go
	hasil, _ := bagi(10, 2)
	fmt.Println(hasil)
```

`_` artinya "saya tahu ada nilai di sini, dan saya sengaja membuangnya".

> **Peringatan penting:** membuang `err` dengan `_` hampir selalu ide buruk. Kamu baru saja mematikan satu-satunya cara mengetahui bahwa fungsi itu gagal.
>
> `_` untuk error hanya masuk akal kalau kamu **benar-benar yakin** kegagalannya tidak mungkin terjadi atau tidak penting — dan bahkan saat itu, sebaiknya beri komentar menjelaskan kenapa.
>
> Kalau kamu mendapati dirimu menulis `_` untuk error supaya compiler diam, berhenti dan pikirkan lagi.

---

## 9. Named return — dan kenapa sebaiknya hati-hati

Go mengizinkan kamu memberi nama pada nilai kembalian:

```go
func bagi(a, b int) (hasil int, err error) {
	if b == 0 {
		err = errors.New("tidak bisa membagi dengan nol")
		return
	}

	hasil = a / b
	return
}
```

`return` tanpa apa-apa di belakangnya — namanya *naked return* — otomatis mengembalikan nilai variabel `hasil` dan `err` yang sudah dinamai.

**Kenapa saya menunjukkan ini kalau tidak menyarankannya?** Karena kamu akan menemuinya di kode orang lain dan harus bisa membacanya.

**Kenapa hati-hati:** di fungsi yang panjang, `return` telanjang membuat pembaca harus melacak balik ke atas untuk tahu nilai apa yang sebenarnya dikembalikan. Kejelasan hilang demi menghemat beberapa karakter.

**Kapan bentuk ini bermanfaat:** memberi **nama** pada kembalian tetap berguna sebagai dokumentasi, bahkan kalau kamu tetap menulis `return`-nya lengkap:

```go
func bagiKoordinat(a, b int) (x int, y int) {
	// pembaca langsung tahu mana yang x dan mana yang y
	return a, b
}
```

Untuk fungsi yang mengembalikan dua `int`, ini benar-benar menolong.

---

## 10. Parameter dengan jumlah bebas (variadic)

Bagaimana kalau kamu tidak tahu berapa banyak nilai yang akan diberikan?

```go
package main

import "fmt"

func jumlahkan(angka ...int) int {
	total := 0
	for _, n := range angka {
		total += n
	}
	return total
}

func main() {
	fmt.Println(jumlahkan(1, 2, 3))            // 6
	fmt.Println(jumlahkan(10, 20, 30, 40))     // 100
	fmt.Println(jumlahkan())                   // 0
}
```

Tiga titik `...` sebelum tipe berarti "boleh berapa saja, termasuk nol".

Di dalam fungsi, `angka` menjadi kumpulan nilai yang bisa ditelusuri dengan `for range`. (Bentuknya adalah *slice*, yang kita bahas lengkap di Modul 03.)

**Perhatikan `for _, n := range angka`:** `range` memberi dua nilai — posisi dan isinya. Karena kita tidak butuh posisinya, kita buang dengan `_`.

Kamu sudah memakai fungsi variadic sejak Modul 01 tanpa menyadarinya: `fmt.Println("a", "b", "c")` menerima berapa pun nilai yang kamu berikan.

**Aturan:** parameter variadic harus jadi **yang terakhir**, dan hanya boleh ada satu.

```go
func laporan(judul string, angka ...int) { }    // benar
func laporan(angka ...int, judul string) { }    // ditolak
```

---

## 11. `defer` — menjadwalkan sesuatu untuk nanti

Ini kata kunci khas Go yang tidak ada padanannya di kebanyakan bahasa.

```go
package main

import "fmt"

func main() {
	defer fmt.Println("Ini dijalankan terakhir")

	fmt.Println("Ini dijalankan pertama")
	fmt.Println("Ini dijalankan kedua")
}
```

```
Ini dijalankan pertama
Ini dijalankan kedua
Ini dijalankan terakhir
```

`defer` berarti: **"jalankan baris ini nanti, tepat sebelum fungsi ini selesai."**

Kalau ada beberapa `defer`, urutannya **terbalik** — yang terakhir dijadwalkan, dijalankan duluan:

```go
	defer fmt.Println("satu")
	defer fmt.Println("dua")
	defer fmt.Println("tiga")

	fmt.Println("mulai")
```

```
mulai
tiga
dua
satu
```

Bayangkan tumpukan piring: yang terakhir ditaruh, yang pertama diambil.

### Untuk apa ini berguna?

Ini bukan trik untuk main-main dengan urutan. Kegunaannya sangat praktis: **memastikan pembersihan selalu terjadi.**

Bayangkan fungsi yang membuka file:

```go
func bacaFile(nama string) error {
	file, err := os.Open(nama)
	if err != nil {
		return err
	}
	defer file.Close()          // dijadwalkan sekarang, dijalankan saat fungsi selesai

	// ... 50 baris kode yang mengolah file ...
	// ... dengan beberapa titik return di tengahnya ...

	return nil
}
```

File **harus** ditutup, apa pun yang terjadi — baik fungsinya selesai normal, keluar lewat `return` di tengah, atau mengalami masalah.

Tanpa `defer`, kamu harus menulis `file.Close()` sebelum **setiap** `return`. Kalau ada lima titik keluar, kamu menulisnya lima kali — dan cepat atau lambat, satu terlewat. File yang tidak pernah ditutup akan menumpuk sampai aplikasimu kehabisan jatah file yang boleh dibuka.

Dengan `defer`, kamu menulisnya **sekali**, tepat di sebelah baris yang membukanya. Go yang mengurus sisanya.

> **Pola yang harus kamu bentuk sebagai refleks:** setiap kali kamu membuka sesuatu yang harus ditutup, tulis `defer tutup()` **di baris berikutnya**. Jangan ditunda ke bawah, jangan dipikirkan nanti.
>
> Menaruh keduanya berdampingan membuat pembaca kodemu bisa melihat sekali pandang bahwa pembersihannya sudah diurus.

Kita akan sering memakai `defer` mulai modul file dan database.

---

## 12. Fungsi juga bisa disimpan di variabel

Di Go, fungsi adalah nilai biasa — bisa disimpan di variabel, dikirim sebagai parameter, dan dikembalikan dari fungsi lain.

```go
package main

import "fmt"

func main() {
	tambah := func(a, b int) int {
		return a + b
	}

	fmt.Println(tambah(3, 4))   // 7
}
```

Fungsi tanpa nama seperti ini disebut *anonymous function*.

Yang lebih berguna: fungsi bisa **menerima fungsi lain** sebagai parameter.

```go
package main

import "fmt"

func terapkan(angka []int, operasi func(int) int) []int {
	hasil := []int{}
	for _, n := range angka {
		hasil = append(hasil, operasi(n))
	}
	return hasil
}

func main() {
	angka := []int{1, 2, 3, 4}

	kuadrat := terapkan(angka, func(n int) int {
		return n * n
	})

	fmt.Println(kuadrat)   // [1 4 9 16]
}
```

(Tanda `[]int` adalah *slice* — kumpulan angka. Kita bahas di Modul 03. Untuk sekarang fokus ke bagian fungsinya.)

**Kenapa ini berguna?** Karena kamu bisa menulis satu fungsi `terapkan` yang bekerja untuk operasi apa pun — kuadrat, kali dua, tambah sepuluh — tanpa menulis ulang loopnya.

### Closure — fungsi yang mengingat

```go
package main

import "fmt"

func buatPenghitung() func() int {
	hitungan := 0

	return func() int {
		hitungan++
		return hitungan
	}
}

func main() {
	hitung := buatPenghitung()

	fmt.Println(hitung())   // 1
	fmt.Println(hitung())   // 2
	fmt.Println(hitung())   // 3
}
```

Perhatikan: `hitungan` adalah variabel di dalam `buatPenghitung`. Secara logika, ia seharusnya lenyap begitu fungsi itu selesai.

Tapi tidak — karena fungsi yang dikembalikan masih memakainya. Fungsi itu **membawa serta** variabelnya. Ini disebut **closure**.

Analoginya seperti seseorang yang keluar dari ruangan sambil membawa buku catatan dari ruangan itu. Ruangannya sudah ditutup, tapi catatannya masih ada padanya, dan hanya dia yang bisa membacanya.

**Kapan ini dipakai?** Cukup sering di kode nyata — untuk membuat penghitung, penyimpan konfigurasi, atau middleware di aplikasi web (Modul 07).

Untuk sekarang cukup kenali bentuknya. Kalau belum sepenuhnya masuk, itu wajar — closure memang salah satu konsep yang butuh beberapa kali bertemu sebelum klik.

---

## 13. Ruang hidup variabel (scope)

Konsep yang sudah beberapa kali muncul, sekarang kita rapikan.

**Variabel hanya hidup di dalam kurung kurawal tempat ia dibuat.**

```go
package main

import "fmt"

var namaApp = "Jasaq"        // hidup di seluruh file

func main() {
	umur := 20               // hidup di seluruh func main

	if umur >= 17 {
		status := "dewasa"   // hidup HANYA di dalam if
		fmt.Println(status)
	}

	// fmt.Println(status)   // DITOLAK: undefined: status

	for i := 0; i < 3; i++ {
		fmt.Println(i)       // i hidup hanya di dalam for
	}

	// fmt.Println(i)        // DITOLAK: undefined: i

	fmt.Println(namaApp, umur)
}
```

Aturannya sederhana: **begitu kurawal ditutup, semua variabel yang lahir di dalamnya lenyap.**

**Kenapa ini bagus?** Karena semakin sempit ruang hidup sebuah variabel, semakin sedikit tempat yang bisa mengubahnya secara tidak sengaja. Variabel yang hidup di seluruh program bisa diubah dari mana saja — dan saat nilainya salah, kamu harus memeriksa seluruh program untuk mencari pelakunya.

### Jebakan: variabel yang menutupi variabel lain

```go
	umur := 20

	if true {
		umur := 30              // ← ini variabel BARU, bukan yang di atas
		fmt.Println(umur)       // 30
	}

	fmt.Println(umur)           // 20 — yang luar tidak berubah
```

Karena `:=` berarti "buat baru", baris di dalam `if` membuat variabel `umur` **kedua** yang kebetulan bernama sama. Yang luar tidak tersentuh.

Ini namanya *shadowing*, dan bisa jadi sumber bug yang membingungkan — kamu mengubah nilai, tapi perubahannya "hilang" begitu keluar blok.

Kalau maksudmu mengubah yang di luar, pakai `=` biasa:

```go
	umur := 20

	if true {
		umur = 30               // = bukan := → mengubah yang sudah ada
	}

	fmt.Println(umur)           // 30
```

`go vet` bisa membantu mendeteksi shadowing yang mencurigakan. Untuk sekarang, cukup ingat bedanya: **`:=` membuat, `=` mengubah.**

---

## 14. Rangkuman

| Yang kamu pelajari | Intinya |
|---|---|
| `if kondisi { }` | Tanpa kurung, kurawal wajib dan di baris yang sama |
| Kondisi harus `bool` | `if angka` ditolak; harus `if angka == 1` |
| `if x := f(); x > 0` | Statement awal — `x` hidup hanya di dalam blok |
| Urutan `else if` | Dari paling ketat ke paling longgar |
| Guard clause | Periksa kegagalan dulu lalu `return`; hindari bersarang |
| `switch` | **Tidak perlu `break`** — otomatis berhenti |
| `case 6, 7:` | Beberapa nilai sekaligus |
| `switch { case ... }` | Tanpa kondisi — pengganti `else if` berantai |
| `fallthrough` | Memaksa jatuh ke case berikutnya. Jarang dipakai |
| `for` | **Satu-satunya perulangan.** Empat bentuk penulisan |
| `for kondisi { }` | Bentuk `while` |
| `for { }` | Tanpa henti — keluar dengan `break` |
| `break` / `continue` | Hentikan loop / lewati satu putaran |
| `func nama(p tipe) tipe` | Tipe ditulis **setelah** nama |
| `return a, b` | Beberapa nilai kembali sekaligus |
| `(hasil, error)` | **Pola terpenting di Go.** Periksa `if err != nil` |
| `_` | Buang nilai yang sengaja tidak dipakai |
| `angka ...int` | Parameter jumlah bebas, harus yang terakhir |
| `defer` | Jalankan saat fungsi selesai. Urutan terbalik |
| Closure | Fungsi yang membawa serta variabel dari luarnya |
| Scope | Variabel lenyap saat kurawalnya ditutup |

---

## 15. Kesalahan yang paling sering terjadi

| Gejala | Kemungkinan penyebab |
|---|---|
| `syntax error` di baris `if` | `{` ditaruh di baris berikutnya. Harus sebaris |
| `non-boolean condition` | Kondisimu bukan `bool`. Tambahkan perbandingan eksplisit |
| Semua nilai dapat hasil yang sama | Urutan `else if` dari longgar ke ketat — balik urutannya |
| Program tidak berhenti | Lupa mengubah variabel kondisi. Tekan `Ctrl + C` |
| Loop jalan kelebihan satu kali | Mulai dari 0 tapi pakai `<=`. Ganti ke `<` |
| `undefined: i` setelah loop | Variabel loop lenyap setelah loop selesai. Itu normal |
| `declared and not used: err` | Kamu tidak memeriksa error. Periksa, jangan buang dengan `_` |
| Perubahan nilai "hilang" keluar blok | Shadowing — kamu memakai `:=` padahal maksudnya `=` |
| Menambahkan `break` di `switch` | Tidak perlu. Go sudah berhenti sendiri |
| File/koneksi menumpuk tidak tertutup | Lupa `defer tutup()` di sebelah baris pembukanya |

Satu yang layak dilihat langsung, karena sering membingungkan:

```go
	// Kenapa ini tidak error, padahal `break` tidak ada?
	switch hari {
	case 1:
		fmt.Println("Senin")
	case 2:
		fmt.Println("Selasa")
	}
```

Kalau kamu datang dari bahasa lain, ketiadaan `break` terasa seperti bug yang menunggu meledak. Di Go, ini benar. Setiap `case` berhenti sendiri.

Menuliskan `break` di sana **tidak error** — tapi tidak ada gunanya, dan pembaca kodemu akan bertanya-tanya apakah kamu paham cara kerja `switch` di Go.

---

## Langkah berikutnya

Buka `SOAL.md`.

Soal modul ini lebih menantang daripada Modul 01. Beberapa di antaranya soal tes teknis nyata — terutama **FizzBuzz**, yang dipakai banyak perusahaan sebagai penyaring awal pelamar. Bukan karena sulit, tapi karena menguji apakah kamu bisa menerjemahkan aturan berbahasa manusia menjadi kode dengan urutan yang benar.

Kerjakan sampai bisa dari nol tanpa mencontek.

Dua pengingat:

**Kerjakan dulu, baru buka kunci.** Minimal 20 menit mencoba, dan kodemu sudah dijalankan.

**Kalau mentok lebih dari 30 menit, tanya saya.** Mentok itu wajar; mentok berjam-jam tanpa kemajuan itu pemborosan.
