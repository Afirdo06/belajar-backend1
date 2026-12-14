# Soal Modul 01 — Dasar PHP

**Aturan:**

1. Kerjakan **berurutan**. Soal belakang bergantung pada pemahaman soal depan.
2. Simpan tiap jawaban sebagai file terpisah di folder `latihan/`.
3. **Jangan buka `KUNCI.md`** sebelum kodemu kamu jalankan dan kamu lihat hasilnya.
4. Setiap file diawali:

```php
<?php

declare(strict_types=1);
```

---

## BAGIAN A — Prediksi Output (tanpa menjalankan kode)

Ini bagian terpenting. Tujuannya melatih kamu **menjalankan kode di kepala**, keterampilan yang dipakai setiap hari saat mencari bug.

Buat file `latihan/bagian-a.md`. Untuk tiap soal, tulis prediksimu **lalu** jalankan kodenya dan tulis hasil sebenarnya. Kalau berbeda, tulis kenapa.

Format jawaban:

```
A1. Prediksi: ___
    Sebenarnya: ___
    Kenapa berbeda: ___
```

**A1.**
```php
$a = 5;
$b = "5";
var_dump($a == $b);
var_dump($a === $b);
```

**A2.**
```php
echo "Hasil: " . 2 + 3;
```
(Petunjuk: perhatikan urutan pengerjaan `.` dan `+`. Bagian mana yang dikerjakan lebih dulu? Jawaban soal ini **berbeda** antara PHP 7 dan PHP 8 — kamu memakai PHP 8.3.)

**A3.**
```php
$x = 10;
echo $x++;
echo "\n";
echo $x;
echo "\n";
echo ++$x;
```

**A4.**
```php
var_dump((bool) "0");
var_dump((bool) "0.0");
var_dump((bool) " ");
var_dump((bool) []);
var_dump((bool) "false");
```

**A5.**
```php
$nama = "Budi";
echo 'Halo $nama';
echo "\n";
echo "Halo $nama";
```

**A6.**
```php
var_dump(10 % 3);
var_dump(-10 % 3);
var_dump(10 / 3);
var_dump(intdiv(10, 3));
```

**A7.**
```php
$data = null;
echo $data ?? "kosong";
echo "\n";
$data2 = 0;
echo $data2 ?? "kosong";
```
(Petunjuk: A7 baris terakhir sering salah ditebak. Pikirkan: apakah `0` itu `null`?)

**A8.**
```php
var_dump("10" == "1e1");
var_dump("abc" == 0);
var_dump(null == false);
var_dump(null === false);
```

---

## BAGIAN B — Menulis Kode

### B1 — Perkenalan (`latihan/soal-01.php`)

Buat program yang menyimpan data dirimu dalam variabel lalu menampilkannya rapi.

Variabel yang harus ada: `$namaLengkap`, `$umur`, `$kota`, `$tinggiBadan` (float), `$sedangMencariKerja` (bool).

Output yang diharapkan:

```
=== BIODATA ===
Nama          : Afird
Umur          : 20 tahun
Kota          : Bandung
Tinggi Badan  : 170.5 cm
Mencari Kerja : Ya
```

Syarat:
- Baris "Mencari Kerja" harus mencetak `Ya` / `Tidak`, **bukan** `1` / kosong. Gunakan ternary.
- Gunakan interpolasi (`"$nama"`), bukan konkatenasi.

---

### B2 — Kalkulator Belanja (`latihan/soal-02.php`)

```php
$namaBarang  = "Keyboard Mekanik";
$hargaSatuan = 450000;
$jumlah      = 3;
$diskonPersen = 10;
$ppnPersen    = 11;
```

Hitung dan tampilkan:

```
Barang    : Keyboard Mekanik
Subtotal  : Rp 1.350.000
Diskon 10%: Rp 135.000
Setelah diskon: Rp 1.215.000
PPN 11%   : Rp 133.650
TOTAL     : Rp 1.348.650
```

Petunjuk:
- Format ribuan pakai `number_format($angka, 0, ',', '.')`
- Semua nilai uang harus bertipe `int` — ingat pembahasan float dan uang di materi. Gunakan `(int) round(...)` saat hasil perhitungan menjadi float.

---

### B3 — Konversi Suhu (`latihan/soal-03.php`)

Minta user memasukkan suhu Celsius lewat `readline()` atau `fgets(STDIN)`, lalu tampilkan konversinya:

```
Masukkan suhu Celsius: 30
30°C = 86°F
30°C = 303.15K
```

Rumus: `F = (C × 9/5) + 32`, `K = C + 273.15`

Syarat: input harus dikonversi ke `float` secara eksplisit. Jelaskan dalam komentar kenapa `trim()` diperlukan.

---

### B4 — Tukar Nilai (`latihan/soal-04.php`)

```php
$a = 10;
$b = 25;
```

Tukar isi keduanya sehingga `$a` menjadi 25 dan `$b` menjadi 10.

Kerjakan **dua cara**:
1. Dengan variabel bantu (`$temp`)
2. Tanpa variabel bantu sama sekali (petunjuk: gunakan operasi aritmatika, atau lihat sintaks `[$a, $b] = [$b, $a]`)

Tampilkan nilai sebelum dan sesudah untuk kedua cara.

---

### B5 — Pecah Angka (`latihan/soal-05.php`)

User memasukkan bilangan bulat 3 digit (misal `472`). Tampilkan tiap digitnya dan jumlahnya:

```
Masukkan angka 3 digit: 472
Ratusan : 4
Puluhan : 7
Satuan  : 2
Jumlah  : 13
```

Syarat: **hanya gunakan operator aritmatika** (`%`, `/`, `intdiv`). Dilarang mengubah angka menjadi string.

Ini soal klasik yang menguji pemahaman modulo. Sering muncul di tes teknis.

---

### B6 — Detik ke Waktu (`latihan/soal-06.php`)

Ubah total detik menjadi format jam:menit:detik.

```php
$totalDetik = 9375;
```

Output:

```
9375 detik = 2 jam 36 menit 15 detik
Format: 02:36:15
```

Petunjuk: `str_pad($angka, 2, "0", STR_PAD_LEFT)` untuk menambah nol di depan.

---

### B7 — Cek Tipe (`latihan/soal-07.php`)

Buat 6 variabel dengan tipe berbeda: string, int, float, bool, null, dan string berisi angka (`"123"`).

Untuk setiap variabel, tampilkan dalam satu baris:
- nama variabel
- nilainya
- tipenya (`gettype()`)
- apakah `is_numeric()`
- apakah dianggap truthy

Contoh baris output:

```
$angkaTeks | nilai: 123 | tipe: string | numeric: ya | truthy: ya
```

---

## BAGIAN C — Perbaiki Kode Rusak

Salin kode berikut ke file yang disebutkan, jalankan, baca errornya, lalu **perbaiki**. Tulis di komentar: apa errornya, kenapa terjadi, dan apa perbaikannya.

### C1 (`latihan/soal-c1.php`)

```php
<?php
$nama = "Andi"
$umur = 20;
echo "Nama: $nama, Umur: $umur";
```

### C2 (`latihan/soal-c2.php`)

```php
<?php
$hargaBarang = 50000;
$jumlah = 2;
echo "Total: " . $hargabarang * $jumlah;
```

### C3 (`latihan/soal-c3.php`)

```php
<?php
echo "Masukkan PIN: ";
$pin = fgets(STDIN);

if ($pin == "1234") {
    echo "PIN benar\n";
} else {
    echo "PIN salah\n";
}
```

(Kode ini **tidak error**, tapi tetap salah. Coba masukkan `1234` — ia akan bilang PIN salah. Cari **dua** masalah di sini: satu soal `trim`, satu soal `==` vs `===`.)

### C4 (`latihan/soal-c4.php`)

```php
<?php
$totalHarga = 0.1 + 0.2;

if ($totalHarga == 0.3) {
    echo "Pembayaran pas\n";
} else {
    echo "Pembayaran tidak pas\n";
}
```

(Perbaiki agar mendeteksi "pas" dengan benar. Ada dua pendekatan — pilih satu dan jelaskan kenapa.)

---

## BAGIAN D — Tes Pemahaman

**Kerjakan tanpa membuka materi, tanpa membuka Google, tanpa bertanya ke AI.**

Tulis jawabanmu di `latihan/tes-pemahaman.md` dengan bahasamu sendiri. Jawaban satu-dua kalimat sudah cukup — yang dinilai adalah apakah kamu benar-benar paham, bukan panjangnya.

1. Apa bedanya `==` dan `===`? Beri satu contoh di mana keduanya memberi hasil berbeda.

2. Kenapa kita disarankan **selalu** memakai `===`? Beri satu contoh risiko keamanan nyata.

3. Apa bedanya kutip satu `'` dan kutip dua `"`? Kapan kamu memilih masing-masing?

4. Sebutkan **delapan** nilai yang dianggap `false` di PHP.

5. Kenapa `0.1 + 0.2 == 0.3` menghasilkan `false`? Apa konsekuensinya untuk aplikasi yang menangani uang?

6. Apa bedanya `null`, `0`, dan `""`? Beri contoh situasi nyata untuk masing-masing.

7. Kenapa `trim()` diperlukan setelah `fgets(STDIN)`?

8. Kalau PHP bilang `Parse error ... on line 12`, di baris berapa kesalahannya kemungkinan besar berada, dan kenapa?

9. Apa gunanya `var_dump()` dibanding `echo`? Kapan kamu wajib memakai `var_dump`?

10. Apa yang dilakukan `declare(strict_types=1)` dan kenapa itu membantu kamu sebagai pemula?

---

## Cara mengumpulkan

Setelah semua selesai, bilang ke mentor:

> **"Modul PHP 01 selesai, koreksi jawaban saya"**

Saya akan membaca semua file di `latihan/`, mengoreksinya, menunjukkan bagian yang perlu diperbaiki, dan menyiapkan Modul 02 yang disesuaikan dengan kesalahan yang kamu buat.

Kalau ada satu soal yang membuatmu mentok lebih dari 30 menit — tanya sekarang, jangan tunggu selesai.
