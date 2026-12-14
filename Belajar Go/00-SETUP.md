# Modul 00 — Menyiapkan Go

**Estimasi:** 1 jam
**Yang kamu butuhkan:** koneksi internet

---

## Sebelum kita mulai

Modul ini cuma persiapan. Tidak ada konsep pemrograman yang perlu dipahami di sini — kita hanya memasang alat dan memastikan semuanya jalan.

Kerjakan pelan-pelan dan jangan lompati langkah verifikasinya. Setengah jam yang dihabiskan sekarang untuk memastikan setup benar akan menghemat berjam-jam kebingungan nanti, saat kamu tidak yakin apakah yang salah itu kodemu atau lingkungan kerjamu.

**Kalau ada yang error di modul ini, jangan dipaksakan sendiri lebih dari 20 menit.** Setup tidak mengajarkan apa-apa. Salin pesan errornya dan tanyakan ke saya.

---

## 1. Soal urutan belajar

Rencana awal di [README](../README.md) menaruh Go di minggu ke-6, setelah PHP. Alasannya lowongan PHP di Indonesia jauh lebih banyak dan lebih ramah pelamar tanpa pengalaman.

Saran itu masih berlaku. Tapi kalau kamu ingin memulai dari Go, materinya sudah siap dan tidak ada masalah teknis — **Go justru bahasa pertama yang bagus** karena compiler-nya sangat rewel: banyak kesalahan ditangkap sebelum programmu sempat jalan, jadi kamu dapat umpan balik yang cepat dan jelas.

Materi Go ditulis tanpa mengasumsikan kamu sudah belajar PHP. Kalau ternyata sudah, akan ada catatan tambahan bertanda **"Kalau kamu datang dari PHP"** yang menunjukkan bedanya. Kalau belum, lewati saja catatan itu.

Yang **tidak** saya sarankan: mengerjakan keduanya di hari yang sama. Kamu akan terus tertukar sintaksnya. Pilih satu, tuntaskan, baru pindah.

---

## 2. Apa yang membuat Go berbeda

Sebelum memasang, ada baiknya kamu tahu sedikit apa yang sedang kamu pasang.

Sebagian besar bahasa pemrograman populer bekerja seperti **penerjemah lisan**: program dibaca dan dijalankan baris demi baris saat itu juga. Kalau ada kesalahan di baris 50, kamu baru tahu setelah program berjalan sampai baris 50.

Go bekerja seperti **penerjemah dokumen**: seluruh kodemu dibaca dan diperiksa lebih dulu, diubah menjadi satu file program jadi, baru dijalankan. Proses ini namanya **kompilasi**.

Konsekuensinya ada dua, dan keduanya penting untuk kamu sebagai pemula:

**Yang pertama: banyak kesalahan ketahuan sebelum program jalan.** Salah ketik nama, salah tipe data, variabel yang tidak dipakai — semua ditolak di tahap kompilasi. Programmu tidak akan jalan sama sekali sampai kesalahan itu diperbaiki.

Awalnya ini terasa menyebalkan. Nanti kamu akan menyadari ini menyelamatkanmu: kesalahan yang ditangkap compiler adalah kesalahan yang tidak pernah sampai ke pengguna aplikasimu.

**Yang kedua: hasilnya satu file yang berdiri sendiri.** File `.exe` hasil kompilasi bisa kamu kirim ke komputer Windows lain dan langsung jalan di sana — tanpa perlu Go terpasang di komputer itu. Ini salah satu alasan Go populer untuk aplikasi server.

---

## 3. Memasang Go

### 3.1 Unduh

Buka **https://go.dev/dl/**

Cari file untuk **Windows** yang berekstensi **`.msi`**, dengan arsitektur **x86-64** (bukan ARM). Namanya kira-kira:

```
go1.xx.x.windows-amd64.msi
```

Ambil versi terbaru yang ditawarkan halaman itu. Go sangat menjaga kompatibilitas — kode yang ditulis bertahun-tahun lalu masih jalan di versi baru — jadi versi apa pun yang terbaru aman untuk belajar.

### 3.2 Pasang

Jalankan file `.msi` yang terunduh, klik Next sampai selesai. Installer akan mengatur semuanya sendiri, termasuk membuat Go bisa dipanggil dari terminal mana pun.

### 3.3 Tutup semua PowerShell, lalu buka baru

**Langkah ini wajib, jangan dilewati.**

Terminal membaca daftar program yang tersedia **satu kali saja**, yaitu saat ia dibuka. Terminal yang sudah terbuka sebelum kamu memasang Go tidak akan tahu Go sekarang ada.

Ini penyebab nomor satu orang mengira instalasinya gagal padahal berhasil.

### 3.4 Verifikasi

Di PowerShell yang baru:

```bash
go version
```

Yang diharapkan muncul, kira-kira:

```
go version go1.xx.x windows/amd64
```

Kalau muncul `go : The term 'go' is not recognized`:

1. Pastikan kamu benar-benar menutup **semua** jendela PowerShell dan membuka yang baru
2. Kalau masih gagal, restart komputer (ini sering menyelesaikannya)
3. Kalau tetap gagal, kirim pesan ke saya

---

## 4. Menyiapkan VS Code

### 4.1 Pasang extension Go

Buka VS Code → tekan `Ctrl+Shift+X` → ketik **"Go"** di kotak pencarian.

Pilih yang penerbitnya **Go Team at Google** (bukan yang lain — ada beberapa extension bernama mirip). Klik Install.

### 4.2 Pasang alat bantunya

Setelah extension terpasang, buka file berekstensi `.go` apa pun. VS Code akan menampilkan notifikasi di pojok kanan bawah bertuliskan kira-kira *"Some Go tools are missing"*, dengan tombol **Install All**.

Klik tombol itu dan tunggu sampai selesai. Butuh internet dan beberapa menit.

Yang sedang dipasang:

| Alat | Gunanya |
|---|---|
| `gopls` | Otak dari bantuan editor: autocomplete, deteksi error saat mengetik, navigasi kode |
| `dlv` | Debugger, untuk menjalankan program langkah demi langkah |
| `staticcheck` | Mendeteksi kode yang bermasalah meski berhasil dikompilasi |

`gopls` yang paling penting. Tanpa itu, VS Code hanya jadi editor teks biasa untukmu.

### 4.3 Buka folder belajar

```bash
code "C:\path\ke\belajar-backend"
```

Selalu buka **folder** ini, bukan file satuan. Alat bantu Go butuh melihat struktur foldernya untuk bekerja dengan benar.

---

## 5. Program Go pertama

Ada satu langkah yang tidak ada di bahasa lain: sebuah folder harus **didaftarkan sebagai module** sebelum kodenya bisa dijalankan dengan benar.

### 5.1 Daftarkan foldernya

```bash
cd "C:\path\ke\belajar-backend\Belajar Go\01-dasar-go\latihan"
```

```bash
go mod init latihan
```

Kamu akan melihat:

```
go: creating new go.mod: module latihan
```

Buka file `go.mod` yang baru terbentuk. Isinya cuma dua baris:

```
module latihan

go 1.xx
```

**Apa gunanya?** File ini adalah kartu identitas proyekmu. Ia mencatat nama proyek dan — nanti, saat kamu mulai memakai kode buatan orang lain — daftar semua library yang dipakai beserta versinya.

Untuk sekarang isinya masih sepi. Cukup tahu bahwa file ini harus ada.

Kamu hanya perlu menjalankan `go mod init` **sekali per folder proyek**, bukan setiap membuat file baru.

### 5.2 Tulis file pertama

Buat file bernama `hello.go` di folder yang sama:

```go
package main

import "fmt"

func main() {
	fmt.Println("Go saya jalan!")
}
```

### 5.3 Jalankan

```bash
go run hello.go
```

```
Go saya jalan!
```

**Kalau ini muncul, setup kamu selesai.** Isi kode di atas akan kita bedah kata per kata di Modul 01 — untuk sekarang cukup pastikan ia jalan.

---

## 6. `go run` dan `go build`

Dua cara menjalankan kode Go, dan penting kamu tahu bedanya.

**`go run`** — kompilasi ke folder sementara, jalankan, lalu hapus hasilnya.

```bash
go run hello.go
```

Ini yang kamu pakai sehari-hari saat belajar dan mengembangkan. Cepat, tidak meninggalkan file berserakan.

**`go build`** — kompilasi menjadi file program yang disimpan.

```bash
go build hello.go
```

Sekarang lihat isi foldermu — ada file baru `hello.exe`. Jalankan:

```bash
./hello.exe
```

File itu **berdiri sendiri**. Kamu bisa menyalinnya ke flashdisk, memindahkannya ke komputer Windows lain yang belum pernah mendengar tentang Go, dan ia tetap jalan.

Coba lihat ukurannya — sekitar 2 MB untuk program yang cuma mencetak satu kalimat. Terlihat besar, tapi itu karena seluruh yang dibutuhkan program ikut dibungkus di dalamnya. Tidak ada yang perlu dipasang terpisah.

---

## 7. Perintah yang akan sering kamu pakai

Belum perlu dihafal. Kembali ke tabel ini saat butuh.

| Perintah | Gunanya |
|---|---|
| `go run file.go` | Jalankan langsung |
| `go build` | Kompilasi jadi `.exe` |
| `go mod init nama` | Daftarkan folder sebagai module (sekali saja) |
| `go mod tidy` | Rapikan daftar library |
| `go fmt ./...` | Rapikan format semua file |
| `go vet ./...` | Cari kode mencurigakan yang lolos kompilasi |
| `go test ./...` | Jalankan semua test |

Satu yang perlu penjelasan sekarang: **`go fmt`**.

Go punya satu format penulisan resmi — berapa spasi indentasi, di mana kurung kurawal ditaruh, bagaimana menyusun baris. Bukan saran, tapi standar tunggal yang dipakai semua programmer Go di dunia.

VS Code menjalankan `gofmt` **otomatis setiap kali kamu menyimpan file**. Jadi kalau kodemu tiba-tiba berubah rapi sendiri saat menekan `Ctrl+S`, itu bukan bug — itu fiturnya.

Efeknya menyenangkan: kamu tidak perlu memikirkan kerapian sama sekali. Tulis asal, simpan, rapi.

---

## 8. Dua error yang pasti kamu temui hari pertama

Saya tunjukkan sekarang supaya kamu tidak panik saat menemuinya. Keduanya **normal** dan bukan tanda ada yang rusak.

### 8.1 "declared and not used"

Ketik ini dan jalankan:

```go
package main

import "fmt"

func main() {
	nama := "Afird"

	fmt.Println("Halo")
}
```

```
./hello.go:6:2: declared and not used: nama
```

(Kata-katanya bisa sedikit berbeda tergantung versi Go.)

Programmu **menolak jalan** karena kamu membuat variabel `nama` lalu tidak pernah memakainya.

Kedengarannya berlebihan. Bahasa lain cuek soal ini. Tapi pikirkan kapan situasi itu benar-benar terjadi:

- Kamu salah ketik nama variabel di tempat lain, jadi yang ini jadi menganggur
- Kamu belum selesai menulis kodenya
- Ini sisa kode lama yang seharusnya sudah dihapus

Ketiganya bug. Go memilih menghentikanmu sekarang, saat perbaikannya masih mudah.

Perbaikannya: pakai variabelnya, atau hapus.

```go
	nama := "Afird"

	fmt.Println("Halo", nama)
```

### 8.2 "imported and not used"

```go
import (
	"fmt"
	"os"
)
```

```
./hello.go:5:2: "os" imported and not used
```

Alasan yang sama: kalau kamu mengambil sesuatu tapi tidak memakainya, kemungkinan besar ada yang salah.

Error ini jarang bertahan lama, karena VS Code otomatis menghapus import yang tidak terpakai saat kamu menyimpan file.

---

## 9. Tes terakhir

Buat file `latihan/00-tes.go`:

```go
package main

import (
	"fmt"
	"runtime"
	"time"
)

func main() {
	fmt.Println("Go saya jalan!")
	fmt.Println("Versi Go :", runtime.Version())
	fmt.Println("Sistem   :", runtime.GOOS, runtime.GOARCH)
	fmt.Println("Hari ini :", time.Now().Format("02-01-2006"))
}
```

```bash
go run 00-tes.go
```

Output kira-kira:

```
Go saya jalan!
Versi Go : go1.xx.x
Sistem   : windows amd64
Hari ini : 04-09-2026
```

### Kenapa formatnya `"02-01-2006"`?

Ini keanehan Go yang paling sering membingungkan pendatang baru, jadi lebih baik kamu tahu sekarang.

Kebanyakan bahasa memakai kode huruf untuk format tanggal — `d` untuk hari, `m` untuk bulan, `Y` untuk tahun. Go tidak. Go memintamu **menuliskan contoh tanggal**, memakai satu tanggal acuan yang sudah ditetapkan:

```
Senin, 2 Januari 2006, pukul 15:04:05
        │  │       │         │  │  │
        │  │       │         │  │  └── detik  = 5
        │  │       │         │  └───── menit  = 4
        │  │       │         └──────── jam    = 3 (dalam format 24 jam: 15)
        │  │       └────────────────── tahun  = 6
        │  └────────────────────────── bulan  = 1
        └───────────────────────────── hari   = 2
```

Angkanya berurutan 1-2-3-4-5-6 — itu cara mengingatnya.

Jadi `"02-01-2006"` berarti "hari dua digit, bulan dua digit, tahun empat digit", dipisah tanda hubung. Kalau kamu mau `04/09/2026`, tulis `"02/01/2006"`.

Aneh? Ya. Tapi begitu terbiasa, ini justru lebih mudah dibaca daripada `%d-%m-%Y` — karena kamu langsung melihat bentuk hasilnya.

---

## ✅ Checklist

- [ ] `go version` menampilkan versi
- [ ] Extension Go (Go Team at Google) terpasang, semua tools ter-install
- [ ] `go mod init latihan` berhasil, file `go.mod` terbentuk
- [ ] `hello.go` jalan dengan `go run`
- [ ] `go build` menghasilkan `.exe` yang bisa dijalankan
- [ ] Sudah **sengaja** membuat error "declared and not used" dan paham kenapa Go marah
- [ ] `00-tes.go` mencetak 4 baris

Semua tercentang? Buka [`01-dasar-go/MATERI.md`](01-dasar-go/MATERI.md).
