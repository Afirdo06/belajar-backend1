# Soal Modul 02 — Kontrol Alur

**Aturan sama seperti Modul 01.** Setiap file diawali:

```php
<?php

declare(strict_types=1);
```

Beberapa soal di bagian B adalah **soal tes teknis nyata**. B3 (FizzBuzz) khususnya — soal ini dipakai banyak perusahaan sebagai penyaring awal, dan sebagian besar pelamar gagal mengerjakannya. Kerjakan sampai bisa tanpa mencontek.

---

## BAGIAN A — Prediksi Output

Tulis prediksi lalu jalankan. Simpan di `latihan/bagian-a.md`.

**A1.**
```php
$nilai = 95;

if ($nilai >= 60) {
    echo "D\n";
} elseif ($nilai >= 90) {
    echo "A\n";
}
```

**A2.**
```php
$hari = 1;

switch ($hari) {
    case 1:
        echo "Senin\n";
    case 2:
        echo "Selasa\n";
        break;
    case 3:
        echo "Rabu\n";
}
```

**A3.**
```php
for ($i = 0; $i <= 5; $i++) {
    echo $i;
}
echo "\n";
echo "Jumlah putaran: ";
```
(Berapa kali blok dijalankan? Dan berapa nilai `$i` setelah loop selesai — tambahkan `echo $i;` untuk membuktikan.)

**A4.**
```php
$i = 0;
while ($i < 3) {
    $i++;
    if ($i === 2) {
        continue;
    }
    echo "$i ";
}
```

**A5.**
```php
for ($i = 1; $i <= 3; $i++) {
    for ($j = 1; $j <= 3; $j++) {
        if ($j === 2) {
            break;
        }
        echo "$i$j ";
    }
}
```

**A6.**
```php
$x = 10;
if ($x = 20) {
    echo "Masuk if\n";
}
echo $x;
```
(Perhatikan baik-baik operator di dalam `if`.)

**A7.**
```php
$status = "0";

switch ($status) {
    case 0:
        echo "Angka nol\n";
        break;
    case "0":
        echo "String nol\n";
        break;
}
```

**A8.**
```php
$nilai = 85;

$grade = match (true) {
    $nilai >= 70 => "C",
    $nilai >= 80 => "B",
    $nilai >= 90 => "A",
    default      => "E",
};

echo $grade;
```
(Ini soal jebakan yang sama dengan A1, tapi dalam bentuk `match`. Apa pelajarannya?)

---

## BAGIAN B — Menulis Kode

### B1 — Kalkulator Grade (`latihan/soal-01.php`)

User memasukkan nilai 0–100. Tampilkan grade dan keterangannya.

| Nilai | Grade | Keterangan |
|---|---|---|
| 90–100 | A | Sangat Baik |
| 80–89 | B | Baik |
| 70–79 | C | Cukup |
| 60–69 | D | Kurang |
| 0–59 | E | Gagal |

Syarat:
- Tolak input di luar 0–100 dengan pesan yang jelas
- Kerjakan **dua versi** dalam satu file: satu memakai `if/elseif`, satu memakai `match(true)`
- Bandingkan panjang keduanya, tulis kesimpulanmu di komentar

---

### B2 — Menu ATM (`latihan/soal-02.php`)

Program berjalan terus sampai user memilih keluar.

```
=== ATM ===
Saldo: Rp 500.000

1. Cek Saldo
2. Setor Tunai
3. Tarik Tunai
4. Keluar
Pilih: 3
Jumlah tarik: 200000
Berhasil. Saldo sekarang: Rp 300.000

1. Cek Saldo
...
```

Syarat:
- Saldo awal `500000`
- Tarik tunai ditolak kalau saldo tidak cukup
- Tarik tunai harus kelipatan 50.000 (gunakan `%`)
- Setor tunai minimal 10.000
- Input menu selain 1–4 memberi pesan "Pilihan tidak valid"
- Pilihan 4 menghentikan program

Ini soal yang menggabungkan `while`, `match`/`switch`, dan validasi. Kerjakan pelan-pelan.

---

### B3 — FizzBuzz (`latihan/soal-03.php`)

Cetak angka 1 sampai 100 dengan aturan:

- Kelipatan 3 → cetak `Fizz`
- Kelipatan 5 → cetak `Buzz`
- Kelipatan 3 **dan** 5 → cetak `FizzBuzz`
- Selain itu → cetak angkanya

Output diawali:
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

Setelah berhasil, kerjakan **versi kedua** yang tidak memakai `if/elseif` sama sekali — bangun string secara bertahap dengan `.=`. Versi ini yang biasanya membuat pewawancara terkesan.

---

### B4 — Piramida Bintang (`latihan/soal-04.php`)

User memasukkan tinggi piramida. Untuk input `5`:

```
    *
   ***
  *****
 *******
*********
```

Petunjuk:
- Baris ke-`$i` punya `$i - 1`... hitung sendiri polanya. Buat tabel dulu di kertas: baris 1 berapa spasi berapa bintang, baris 2 berapa, dan seterusnya.
- `str_repeat("*", $n)` mengulang string sebanyak `$n` kali

Setelah selesai, buat juga **piramida terbalik**:

```
*********
 *******
  *****
   ***
    *
```

---

### B5 — Bilangan Prima (`latihan/soal-05.php`)

Tampilkan semua bilangan prima dari 1 sampai 100.

Bilangan prima = bilangan lebih dari 1 yang hanya habis dibagi 1 dan dirinya sendiri.

```
Bilangan prima 1-100:
2 3 5 7 11 13 17 19 23 29 31 37 41 43 47 53 59 61 67 71 73 79 83 89 97
Total: 25 bilangan
```

Syarat: gunakan `break` untuk berhenti memeriksa begitu ketahuan tidak prima.

**Bonus (kerjakan setelah versi dasar jalan):** loop pemeriksaan tidak perlu sampai `$n`, cukup sampai `sqrt($n)`. Cari tahu kenapa, dan buat versi optimalnya. Ini pertanyaan yang sering muncul saat interview membahas efisiensi.

---

### B6 — Tebak Angka (`latihan/soal-06.php`)

Komputer memilih angka acak 1–100 (`rand(1, 100)`). User menebak sampai benar.

```
Tebak angka 1-100: 50
Terlalu kecil!
Tebak angka 1-100: 75
Terlalu besar!
Tebak angka 1-100: 62
Benar! Kamu menebak dalam 3 percobaan.
```

Syarat:
- Batasi maksimal 7 percobaan. Kalau habis, tampilkan jawabannya.
- Tolak input di luar 1–100 **tanpa** menghitungnya sebagai percobaan

**Pertanyaan untuk dijawab di komentar:** kenapa 7 percobaan cukup untuk selalu menang kalau kamu menebak dengan strategi yang tepat? Strategi apa itu?

---

### B7 — Tabel Perkalian (`latihan/soal-07.php`)

Tampilkan tabel perkalian 1–9 yang rapi:

```
     1   2   3   4   5   6   7   8   9
 1   1   2   3   4   5   6   7   8   9
 2   2   4   6   8  10  12  14  16  18
 3   3   6   9  12  15  18  21  24  27
...
```

Petunjuk: `str_pad((string) $angka, 4, " ", STR_PAD_LEFT)` untuk merapikan kolom.

---

### B8 — Deret Fibonacci (`latihan/soal-08.php`)

Tampilkan 15 bilangan Fibonacci pertama. Setiap bilangan adalah jumlah dua bilangan sebelumnya:

```
0 1 1 2 3 5 8 13 21 34 55 89 144 233 377
```

Syarat: **tanpa array**. Cukup dengan tiga variabel dan sebuah loop. Ini menguji apakah kamu paham cara nilai berpindah antar variabel.

---

## BAGIAN C — Perbaiki Kode Rusak

### C1 (`latihan/soal-c1.php`)

```php
<?php
$i = 1;
while ($i <= 5) {
    echo "$i ";
}
```
(Jalankan, lalu **tekan `Ctrl+C`**. Apa yang terjadi dan kenapa?)

### C2 (`latihan/soal-c2.php`)

```php
<?php
$umur = 15;

if ($umur >= 17)
    echo "Boleh punya SIM\n";
    echo "Boleh menyetir\n";
```

### C3 (`latihan/soal-c3.php`)

```php
<?php
// Ingin mencetak 5 bintang
for ($i = 0; $i <= 5; $i++) {
    echo "*";
}
echo "\n";
```

### C4 (`latihan/soal-c4.php`)

```php
<?php
$role = "admin";

switch ($role) {
    case "admin":
        echo "Akses penuh\n";
    case "editor":
        echo "Bisa edit konten\n";
        break;
    case "viewer":
        echo "Hanya bisa lihat\n";
        break;
}
```
(Kode ini jalan tanpa error, tapi seorang admin mendapat pesan yang salah. Perbaiki — lalu jawab: bagaimana kalau memang **disengaja** bahwa admin punya semua akses editor? Tulis versi yang benar untuk kedua maksud itu.)

### C5 (`latihan/soal-c5.php`)

```php
<?php
$saldo = 100000;
$tarik = 150000;

if ($saldo - $tarik >= 0);
{
    $saldo -= $tarik;
    echo "Berhasil tarik tunai\n";
}

echo "Saldo: $saldo\n";
```
(Perhatikan sangat teliti karakter di akhir baris `if`. Kesalahan ini tidak menghasilkan error dan sangat sulit dilihat.)

---

## BAGIAN D — Tes Pemahaman

Tanpa membuka materi. Tulis di `latihan/tes-pemahaman.md`.

1. Kenapa urutan kondisi di `if/elseif` penting? Beri contoh urutan yang salah dan akibatnya.

2. Apa yang terjadi kalau `break` lupa ditulis di `switch`? Kapan itu justru disengaja?

3. Sebutkan **tiga** keunggulan `match` dibanding `switch`.

4. Apa itu `match(true)` dan kapan kamu memakainya?

5. Kapan pakai `for`, kapan pakai `while`? Beri satu contoh nyata masing-masing.

6. Apa itu infinite loop, apa dua penyebab paling umumnya, dan bagaimana cara menghentikan programnya?

7. Apa beda `break` dan `continue`?

8. Kenapa `for ($i = 0; $i <= 5; $i++)` berjalan 6 kali, bukan 5?

9. Apa itu guard clause dan kenapa lebih baik daripada `if` bersarang?

10. Kenapa query database di dalam loop berbahaya? Apa nama masalahnya?

---

## Cara mengumpulkan

> **"Modul PHP 02 selesai, koreksi jawaban saya"**

Kalau mentok lebih dari 30 menit di satu soal, tanya sekarang. B2 dan B5 biasanya yang paling memakan waktu.
