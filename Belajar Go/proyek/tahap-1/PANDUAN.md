# Tahap 1 — Dompet versi terminal

**Estimasi:** 4–6 jam
**Prasyarat:** Modul 01 dan 02 selesai, Tes Pemahaman sudah dijawab

---

## Yang akan kamu buat

Program terminal yang bisa mencatat pemasukan dan pengeluaran, lalu menampilkan ringkasannya.

```
=== DOMPET ===
Saldo: Rp 500.000

1. Catat Pemasukan
2. Catat Pengeluaran
3. Lihat Ringkasan
4. Keluar
Pilih: 2
Jumlah pengeluaran: 75000
Untuk apa: Makan siang
[OK] Tercatat: Rp 75.000 (Makan siang). Saldo sekarang: Rp 425.000

=== DOMPET ===
Saldo: Rp 425.000

1. Catat Pemasukan
2. Catat Pengeluaran
3. Lihat Ringkasan
4. Keluar
Pilih: 3

--- RINGKASAN ---
Total pemasukan   : Rp 500.000  (1 transaksi)
Total pengeluaran : Rp 75.000  (1 transaksi)
Saldo             : Rp 425.000
Rata-rata keluar  : Rp 75000.00
Rasio pengeluaran : 15.0% dari pemasukan
```

**Catatan penting:** di tahap ini program **belum menyimpan riwayat transaksi**. Ia hanya menyimpan totalnya.

Itu bukan kekurangan — itu memang batas yang bisa dicapai dengan konsep dari Modul 01–02. Untuk menyimpan daftar transaksi kamu butuh *slice*, dan itu Modul 03.

Kamu akan merasakan sendiri keterbatasan ini saat mengerjakan, dan saat Tahap 2 nanti menambahkannya, kamu akan tahu persis masalah apa yang sedang dipecahkan. Itu jauh lebih menempel daripada saya menjelaskan "slice itu berguna untuk menyimpan banyak data".

---

## Cara mulai

### 1. Salin kerangkanya

Buat folder kerjamu sendiri — **jangan mengetik langsung di folder `starter`**, supaya kerangka aslinya tetap utuh kalau kamu ingin mengulang.

```bash
cd "C:\path\ke\belajar-backend\Belajar Go\proyek\tahap-1"
```

```bash
mkdir punyaku
```

```bash
cp starter/main.go punyaku/main.go
```

### 2. Daftarkan sebagai module

```bash
cd punyaku
```

```bash
go mod init dompet
```

### 3. Pastikan jalan

```bash
go run main.go
```

Menunya harus muncul, dan pilihan 1–3 menampilkan `[belum dibuat]`. Pilihan 4 keluar dari program.

**Kalau ini sudah jalan, kerangkamu siap.** Sekarang tugasmu mengisi bagian yang kosong.

---

## Tentang kode yang sudah saya sediakan

Di bagian atas `main.go` ada dua fungsi yang **sudah jadi** dan tidak perlu kamu ubah:

```go
func bacaBaris(pertanyaan string) string
func bacaAngka(pertanyaan string) (int, error)
```

Keduanya mengurus pembacaan ketikan user. Isinya memakai `bufio`, `strconv`, dan `strings` — tiga hal yang belum kamu pelajari.

**Kenapa saya berikan jadi?**

Karena membaca input dari terminal dengan benar ternyata lebih rumit daripada kelihatannya, dan itu bukan pelajaran yang berharga untuk sekarang. Yang berharga adalah logika aplikasimu.

**Dan ini juga latihan yang sesungguhnya:** di pekerjaan nyata, kamu akan terus memakai kode buatan orang lain yang belum kamu pahami seluruhnya. Yang penting kamu tahu **apa** yang dilakukannya dan **bagaimana memakainya**, bukan setiap baris di dalamnya.

Yang perlu kamu tahu tentang keduanya:

| Fungsi | Cara pakai | Yang dikembalikan |
|---|---|---|
| `bacaBaris("Untuk apa: ")` | Menampilkan pertanyaan, menunggu ketikan | teks yang diketik, sudah dibersihkan |
| `bacaAngka("Jumlah: ")` | Sama, tapi mengubahnya jadi angka | `(int, error)` — error kalau yang diketik bukan angka |

Perhatikan `bacaAngka` mengembalikan **dua nilai**. Kamu wajib memeriksa errornya — persis pola `(hasil, error)` dari Modul 02.

---

## Milestone

Kerjakan **berurutan**. Setelah setiap milestone, jalankan programnya dan pastikan bagian itu bekerja sebelum lanjut.

Jangan menulis semuanya sekaligus lalu menjalankannya di akhir. Kalau ada 6 bagian yang ditulis bersamaan dan hasilnya salah, kamu tidak tahu bagian mana yang bermasalah.

---

### Milestone 1 — `formatRupiah`

Ubah angka menjadi teks rupiah dengan pemisah ribuan.

```go
formatRupiah(1350000)  →  "Rp 1.350.000"
formatRupiah(500000)   →  "Rp 500.000"
formatRupiah(75000)    →  "Rp 75.000"
formatRupiah(50)       →  "Rp 50"
formatRupiah(0)        →  "Rp 0"
```

Ini milestone yang paling menantang di tahap ini, dan sengaja ditaruh pertama — karena hasilnya langsung terlihat di seluruh aplikasi.

**Petunjuk, kalau kamu buntu lebih dari 20 menit:**

Pisahkan angkanya per tiga digit dari belakang. Dua operator yang kamu butuhkan sudah kamu kenal dari Modul 01:

- `jumlah % 1000` → mengambil **tiga digit terakhir**
- `jumlah / 1000` → **membuang** tiga digit terakhir

Jalankan keduanya berulang dalam sebuah loop sampai angkanya habis, sambil menyusun teksnya dari belakang ke depan.

Satu jebakan: `1350000 % 1000` menghasilkan `0`, dan kalau ditulis apa adanya jadi `"0"` — bukan `"000"`. Bagian tengah dan belakang harus selalu tiga digit. `fmt.Sprintf("%03d", n)` menyelesaikan ini (`%03d` = "minimal 3 digit, tambali nol di depan").

Tapi bagian **paling depan** tidak boleh ditambali nol — `1.350.000`, bukan `001.350.000`. Jadi bagian depan diperlakukan berbeda dari sisanya.

**Uji dulu sebelum lanjut.** Panggil `formatRupiah` dengan kelima angka di atas dari `main`, pastikan semuanya benar.

---

### Milestone 2 — Validasi

```go
func validasiJumlah(jumlah int) error
```

Kembalikan error kalau `jumlah` **kurang dari atau sama dengan nol**. Kalau valid, kembalikan `nil`.

Pesan errornya harus memberi tahu user apa yang salah — bukan sekadar `"error"`.

**Kenapa ini perlu?** Karena tanpa validasi, user bisa mencatat pemasukan `-500000` dan saldonya justru berkurang. Program yang menerima masukan tidak masuk akal akan menghasilkan laporan yang tidak masuk akal.

---

### Milestone 3 — Catat pemasukan

Isi `case "1"` di dalam `switch`.

Alurnya:

1. Tanya jumlahnya dengan `bacaAngka`
2. Kalau ada error (bukan angka), tampilkan pesannya dan **kembali ke menu** — jangan lanjut
3. Jalankan `validasiJumlah`. Kalau tidak valid, tampilkan pesannya dan kembali ke menu
4. Tanya keterangannya dengan `bacaBaris`
5. Tambahkan ke `saldo` dan `totalPemasukan`, dan tambah `jumlahPemasukan` satu
6. Tampilkan konfirmasi berisi saldo terbaru

**Kamu perlu menambahkan variabel baru** di awal `main`. Kerangka hanya menyediakan `saldo` — sisanya kamu tentukan sendiri. Pikirkan: apa saja yang harus diingat program untuk bisa membuat ringkasan nanti?

**Perhatikan pola langkah 2 dan 3:** periksa kegagalan dulu, keluar segera kalau ada masalah. Itu **guard clause** dari Modul 02 bagian 3. Di dalam loop, "keluar segera" berarti `continue`.

---

### Milestone 4 — Catat pengeluaran

Isi `case "2"`. Mirip Milestone 3, dengan **satu aturan tambahan**:

> Pengeluaran tidak boleh melebihi saldo.

Kalau melebihi, tolak dengan pesan yang menyebutkan berapa saldo yang tersedia. Jangan hanya bilang "gagal" — user berhak tahu kenapa.

**Perhatikan urutan pemeriksaannya.** Kalau kamu memeriksa "apakah melebihi saldo" **sebelum** memeriksa "apakah lebih dari nol", pengeluaran `-100000` akan lolos — karena minus seratus ribu memang tidak melebihi saldo.

Ini persis pelajaran urutan kondisi dari Modul 02. Sekarang kamu melihatnya dalam bentuk bug yang nyata.

---

### Milestone 5 — Perhitungan ringkasan

Dua fungsi, keduanya mengembalikan `(float64, error)`:

```go
func rataRata(total int, jumlahTransaksi int) (float64, error)
func persentase(bagian int, keseluruhan int) (float64, error)
```

Keduanya harus mengembalikan error kalau pembaginya nol — karena user yang belum mencatat apa pun akan membuat program menghitung "rata-rata dari nol transaksi".

**Ini bagian paling mudah salah di seluruh tahap 1.**

Kedua parameternya `int`, tapi hasilnya `float64`. Kalau kamu menulis:

```go
return float64(total / jumlahTransaksi), nil
```

hasilnya **salah**, dan compiler tidak akan protes.

Pikirkan baik-baik: pembagiannya terjadi **sebelum** atau **sesudah** konversi? Kalau kamu ragu, buka lagi Modul 01 bagian 8 dan soal A9 di Modul 01.

---

### Milestone 6 — Tampilkan ringkasan

Isi `case "3"`. Tampilkan:

- Total pemasukan dan berapa kali transaksi
- Total pengeluaran dan berapa kali transaksi
- Saldo sekarang
- Rata-rata pengeluaran per transaksi
- Persentase pengeluaran terhadap pemasukan

**Tangani kasus "belum ada transaksi".** Kalau user memilih menu 3 sebelum mencatat apa pun, program tidak boleh crash dan tidak boleh menampilkan angka aneh. Tampilkan pesan yang jelas.

Ini yang dites pewawancara: bukan apakah programmu jalan saat dipakai dengan benar, tapi apakah ia tetap masuk akal saat dipakai dengan cara yang tidak kamu duga.

---

## Kriteria selesai

Uji satu per satu. Semua harus benar sebelum kamu buka `REFERENSI.md`.

| # | Skenario | Yang harus terjadi |
|---|---|---|
| 1 | Menu 3 sebelum mencatat apa pun | Pesan jelas, tidak crash, tidak ada angka aneh |
| 2 | Pemasukan `500000` | Saldo jadi Rp 500.000 |
| 3 | Pemasukan `-100` | Ditolak dengan pesan, saldo tidak berubah |
| 4 | Pemasukan `0` | Ditolak dengan pesan |
| 5 | Ketik `abc` saat diminta jumlah | Pesan "bukan angka", kembali ke menu, tidak crash |
| 6 | Pengeluaran `75000` dari saldo 500.000 | Saldo jadi Rp 425.000 |
| 7 | Pengeluaran `999999999` | Ditolak, pesan menyebutkan saldo tersedia |
| 8 | Pengeluaran `-50000` | Ditolak (**bukan** karena melebihi saldo) |
| 9 | Menu 3 setelah 1 masuk + 1 keluar | Rasio 15.0%, bukan 0% atau 0.0% |
| 10 | Ketik `9` di menu | "Pilihan tidak valid", program lanjut |
| 11 | Ketik `abc` di menu | "Pilihan tidak valid", program lanjut |
| 12 | Menu 4 | Program berhenti dengan rapi |

**Nomor 9 adalah yang paling sering gagal.** Kalau rasiomu keluar `0%`, kamu terkena jebakan pembagian bilangan bulat. Baca ulang Milestone 5.

**Nomor 8 juga sering gagal.** Kalau pesannya bilang "melebihi saldo", urutan pemeriksaanmu terbalik.

---

## Setelah selesai

**1. Commit ke git.**

```bash
git init
```

```bash
git add .
```

```bash
git commit -m "Dompet tahap 1: pencatatan dasar via terminal"
```

**2. Baca `REFERENSI.md`** dan bandingkan dengan punyamu.

Jangan cari "siapa yang benar" — punyamu sudah benar kalau lolos 12 kriteria di atas. Yang dicari: **di mana rancangannya berbeda, dan kenapa.**

**3. Minta koreksi.** Bilang ke saya:

> **"Proyek tahap 1 selesai, koreksi kode saya"**

Saya baca file di `punyaku/`, tunjukkan yang bisa diperbaiki, dan siapkan Tahap 2.

---

## Kalau buntu

Tanya, jangan habiskan tiga jam mentok. Format yang paling cepat saya tolong:

> *"Milestone 4, kode saya begini [tempel kode], harapan saya X, yang terjadi Y."*

Milestone 1 (`formatRupiah`) dan Milestone 5 (pembagian bilangan bulat) yang paling sering butuh bantuan. Kalau kamu mentok di salah satunya, itu wajar — bukan tanda kamu tidak berbakat.
