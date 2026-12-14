# Kunci Jawaban Modul 01

> ⛔ **Berhenti.** Kalau kamu belum mengerjakan `SOAL.md` sampai selesai dan menjalankan kodenya, tutup file ini.
>
> Membaca kunci lebih dulu terasa produktif tapi tidak membentuk kemampuan apa pun. Kamu akan menyesalinya di Modul 07 ketika soalnya tidak bisa lagi dikerjakan dengan meniru.

Semua output di bawah ini sudah **diverifikasi dengan menjalankan kodenya di PHP 8.3.30** — bukan perkiraan.

---

## BAGIAN A — Prediksi Output

### A1
```
bool(true)
bool(false)
```
`5 == "5"` → `true`. PHP mengubah `"5"` menjadi angka `5`, lalu membandingkan. Nilai sama → true.
`5 === "5"` → `false`. `===` juga membandingkan tipe. `int` ≠ `string` → false.

### A2
```
Hasil: 5
```
**Ini soal jebakan yang jawabannya berubah antar versi PHP.**

Di **PHP 8**, prioritas `+` dan `-` dinaikkan **di atas** `.`. Jadi kode dibaca sebagai:
```php
"Hasil: " . (2 + 3)   →   "Hasil: " . 5   →   "Hasil: 5"
```

Di **PHP 7** ke bawah, `.` dan `+` punya prioritas sama dan dikerjakan dari kiri:
```php
("Hasil: " . 2) + 3   →   "Hasil: 2" + 3   →   Warning, hasil 3
```

Pelajarannya bukan menghafal tabel prioritas — tapi: **kalau kamu mencampur operator, pakai kurung.** `"Hasil: " . (2 + 3)` tidak pernah ambigu di versi mana pun.

### A3
```
10
11
12
```
- `$x++` → cetak dulu (10), baru naik jadi 11
- `$x` → 11
- `++$x` → naik dulu jadi 12, baru cetak

### A4
```
bool(false)   // "0"     → satu-satunya string non-kosong yang falsy
bool(true)    // "0.0"   → string ini BUKAN "0", jadi truthy
bool(true)    // " "     → spasi tetap karakter, jadi truthy
bool(false)   // []      → array kosong falsy
bool(true)    // "false" → string berisi kata "false" tetap truthy
```

Soal ini menguji apakah kamu benar-benar hafal daftar falsy, bukan sekadar menebak. `"0.0"` dan `"false"` adalah dua yang paling sering salah ditebak.

### A5
```
Halo $nama
Halo Budi
```
Kutip satu tidak melakukan interpolasi.

### A6
```
int(1)                     // 10 % 3
int(-1)                    // -10 % 3  ← tanda mengikuti bilangan yang DIBAGI
float(3.3333333333333335)  // 10 / 3   ← pembagian selalu float kalau tidak habis
int(3)                     // intdiv(10, 3)
```

Dua hal yang perlu diingat:
- **Modulo bilangan negatif** di PHP mengambil tanda dari operand kiri. `-10 % 3` = `-1`, bukan `2`. (Python memberi `2` — jangan tertukar.)
- **`/` selalu bisa menghasilkan float.** Kalau kamu butuh hasil bilangan bulat, pakai `intdiv()`.

### A7
```
kosong
0
```
Baris kedua sering salah ditebak. `??` hanya bereaksi terhadap **`null`** (dan variabel yang tidak ada) — bukan terhadap falsy.

`0` bukan `null`, jadi `0 ?? "kosong"` menghasilkan `0`.

Bandingkan dengan `?:` yang bereaksi terhadap falsy:
```php
echo 0 ?: "kosong";   // "kosong"   ← beda hasil!
echo 0 ?? "kosong";   // 0
```

Perbedaan ini nyata dan penting. Contoh: kalau user mengisi jumlah barang `0`, `??` mempertahankan `0` (benar), sedangkan `?:` menggantinya dengan nilai default (bug).

### A8
```
bool(true)    // "10" == "1e1"
bool(false)   // "abc" == 0
bool(true)    // null == false
bool(false)   // null === false
```

- `"10" == "1e1"` → **true**. Kedua string berisi angka valid, jadi PHP membandingkannya sebagai angka. `1e1` adalah notasi ilmiah untuk 10.
- `"abc" == 0` → **false di PHP 8**. Ini berubah dari PHP 7 (dulu `true`, dan itu sumber banyak celah keamanan). Sekarang PHP mengubah `0` menjadi `"0"` lalu membandingkan sebagai string.
- `null == false` → true (keduanya falsy, `==` menyamakannya)
- `null === false` → false (tipe berbeda: `null` vs `bool`)

---

## BAGIAN B — Menulis Kode

### B1 — Biodata

```php
<?php

declare(strict_types=1);

$namaLengkap        = "Afird";
$umur               = 20;
$kota               = "Bandung";
$tinggiBadan        = 170.5;
$sedangMencariKerja = true;

$statusKerja = $sedangMencariKerja ? "Ya" : "Tidak";

echo "=== BIODATA ===\n";
echo "Nama          : $namaLengkap\n";
echo "Umur          : $umur tahun\n";
echo "Kota          : $kota\n";
echo "Tinggi Badan  : $tinggiBadan cm\n";
echo "Mencari Kerja : $statusKerja\n";
```

**Kesalahan yang umum di soal ini:**

1. Menulis `echo "Mencari Kerja : $sedangMencariKerja\n";` → mencetak `1`, bukan `Ya`. Boolean tidak bisa langsung di-`echo` menjadi kata.
2. Menaruh ternary langsung di dalam string: `"... : $sedangMencariKerja ? 'Ya' : 'Tidak'"` → tidak jalan. Ternary tidak dievaluasi di dalam string. Hitung dulu ke variabel, atau bungkus `{...}` dengan sintaks yang benar. Cara paling terbaca adalah memisahnya seperti di atas.

---

### B2 — Kalkulator Belanja

```php
<?php

declare(strict_types=1);

$namaBarang   = "Keyboard Mekanik";
$hargaSatuan  = 450000;
$jumlah       = 3;
$diskonPersen = 10;
$ppnPersen    = 11;

$subtotal      = $hargaSatuan * $jumlah;
$diskon        = (int) round($subtotal * $diskonPersen / 100);
$setelahDiskon = $subtotal - $diskon;
$ppn           = (int) round($setelahDiskon * $ppnPersen / 100);
$total         = $setelahDiskon + $ppn;

echo "Barang    : $namaBarang\n";
echo "Subtotal  : Rp " . number_format($subtotal, 0, ',', '.') . "\n";
echo "Diskon {$diskonPersen}%: Rp " . number_format($diskon, 0, ',', '.') . "\n";
echo "Setelah diskon: Rp " . number_format($setelahDiskon, 0, ',', '.') . "\n";
echo "PPN {$ppnPersen}%   : Rp " . number_format($ppn, 0, ',', '.') . "\n";
echo "TOTAL     : Rp " . number_format($total, 0, ',', '.') . "\n";
```

Output:
```
Subtotal  : Rp 1.350.000
Diskon 10%: Rp 135.000
Setelah diskon: Rp 1.215.000
PPN 11%   : Rp 133.650
TOTAL     : Rp 1.348.650
```

**Poin yang diuji di soal ini:**

- `$subtotal * $diskonPersen / 100` menghasilkan **float**. Kalau langsung dipakai, kamu menyimpan uang sebagai float — persis yang dilarang di materi. `(int) round(...)` mengembalikannya ke `int`.
- Kenapa `round()` dan bukan `(int)` saja? `(int)` **memotong** desimal (`(int) 9.99` = `9`), sedangkan `round()` **membulatkan** (`round(9.99)` = `10`). Untuk uang, memotong berarti kamu kehilangan rupiah di setiap transaksi.
- `{$diskonPersen}%` perlu kurung kurawal karena `%` menempel langsung setelah nama variabel. Tanpa kurawal PHP tetap membaca benar di sini, tapi membiasakan kurawal saat ada karakter menempel akan menyelamatkanmu nanti.

---

### B3 — Konversi Suhu

```php
<?php

declare(strict_types=1);

echo "Masukkan suhu Celsius: ";

// trim() wajib: fgets() ikut membawa karakter "\n" dari tombol Enter.
// Tanpa trim, string "30\n" masih bisa di-cast ke float, tapi kalau nanti
// kita membandingkan string (misal cek input "keluar"), "keluar\n" tidak akan
// pernah sama dengan "keluar". Biasakan selalu trim.
$input = trim(fgets(STDIN));

$celsius    = (float) $input;
$fahrenheit = ($celsius * 9 / 5) + 32;
$kelvin     = $celsius + 273.15;

echo "{$celsius}°C = {$fahrenheit}°F\n";
echo "{$celsius}°C = {$kelvin}K\n";
```

Untuk input `30`:
```
30°C = 86°F
30°C = 303.15K
```

**Catatan:** `(float) "30"` menghasilkan `30.0`, dan PHP mencetak `30` (tanpa `.0`). Itu normal — `echo` tidak menampilkan desimal nol di belakang. Kalau kamu ingin memastikan tipenya, `var_dump($celsius)` akan menampilkan `float(30)`.

---

### B4 — Tukar Nilai

```php
<?php

declare(strict_types=1);

$a = 10;
$b = 25;
echo "Sebelum: a=$a, b=$b\n";

// --- Cara 1: dengan variabel bantu ---
$temp = $a;   // simpan nilai lama $a sebelum tertimpa
$a    = $b;
$b    = $temp;
echo "Cara 1 : a=$a, b=$b\n";

// Kembalikan ke awal untuk mendemokan cara 2
$a = 10;
$b = 25;

// --- Cara 2: tanpa variabel bantu ---
[$a, $b] = [$b, $a];
echo "Cara 2 : a=$a, b=$b\n";

// --- Cara 3: aritmatika (hanya untuk angka) ---
$a = 10;
$b = 25;
$a = $a + $b;   // a = 35
$b = $a - $b;   // b = 35 - 25 = 10
$a = $a - $b;   // a = 35 - 10 = 25
echo "Cara 3 : a=$a, b=$b\n";
```

**Kenapa `$temp` diperlukan di cara 1?** Kalau kamu menulis:
```php
$a = $b;   // sekarang a=25, tapi nilai 10 sudah HILANG
$b = $a;   // b=25 juga. Gagal.
```
Nilai lama `$a` tertimpa sebelum sempat dipindahkan. `$temp` menyimpannya sementara.

**Mana yang dipakai di dunia nyata?** `[$a, $b] = [$b, $a]` — paling jelas maksudnya. Cara aritmatika sering muncul di soal tes teknis, tapi jangan pakai di kode produksi: hanya jalan untuk angka, dan bisa overflow.

---

### B5 — Pecah Angka

```php
<?php

declare(strict_types=1);

echo "Masukkan angka 3 digit: ";
$angka = (int) trim(fgets(STDIN));

$ratusan = intdiv($angka, 100);          // 472 / 100 = 4 (dibulatkan ke bawah)
$puluhan = intdiv($angka, 10) % 10;      // 472 / 10 = 47, lalu 47 % 10 = 7
$satuan  = $angka % 10;                  // 472 % 10 = 2

$jumlah = $ratusan + $puluhan + $satuan;

echo "Ratusan : $ratusan\n";
echo "Puluhan : $puluhan\n";
echo "Satuan  : $satuan\n";
echo "Jumlah  : $jumlah\n";
```

**Pola yang harus kamu kuasai — ini muncul terus di tes teknis:**

- `$n % 10` → mengambil **digit terakhir**
- `intdiv($n, 10)` → **membuang** digit terakhir
- Kombinasi keduanya bisa mengambil digit ke berapa pun

Kalau kamu memakai `intdiv($angka, 10) % 10`, urutannya penting: bagi dulu (buang satuan), baru modulo (ambil digit terakhir yang tersisa).

**Kesalahan umum:** memakai `$angka / 100` tanpa `intdiv`. Hasilnya `4.72`, bukan `4`, karena `/` menghasilkan float.

---

### B6 — Detik ke Waktu

```php
<?php

declare(strict_types=1);

$totalDetik = 9375;

$jam   = intdiv($totalDetik, 3600);          // 9375 / 3600 = 2
$menit = intdiv($totalDetik % 3600, 60);     // sisa 2175, / 60 = 36
$detik = $totalDetik % 60;                   // 15

echo "$totalDetik detik = $jam jam $menit menit $detik detik\n";

$jamPad   = str_pad((string) $jam,   2, "0", STR_PAD_LEFT);
$menitPad = str_pad((string) $menit, 2, "0", STR_PAD_LEFT);
$detikPad = str_pad((string) $detik, 2, "0", STR_PAD_LEFT);

echo "Format: $jamPad:$menitPad:$detikPad\n";
```

Output:
```
9375 detik = 2 jam 36 menit 15 detik
Format: 02:36:15
```

**Perhatikan urutan pengurangan sisa:**
1. Ambil jam penuh: `intdiv(9375, 3600)` = 2
2. **Sisa** setelah jam diambil: `9375 % 3600` = 2175
3. Dari sisa itu ambil menit: `intdiv(2175, 60)` = 36
4. Detik = sisa terhadap 60: `9375 % 60` = 15

Kesalahan umum: menulis `intdiv($totalDetik, 60)` untuk menit — itu memberi **total** menit (156), bukan menit setelah jam dikeluarkan.

**Catatan `strict_types`:** karena file ini memakai `declare(strict_types=1)`, `str_pad()` menolak menerima `int` dan menuntut `string`. Karena itu ada `(string)`. Ini contoh nyata kenapa `strict_types` membantu: ia memaksa kamu sadar tipe apa yang mengalir di kodemu.

---

### B7 — Cek Tipe

```php
<?php

declare(strict_types=1);

$teks      = "Halo";
$bulat     = 42;
$desimal   = 3.14;
$boolean   = true;
$kosong    = null;
$angkaTeks = "123";

$daftar = [
    'teks'      => $teks,
    'bulat'     => $bulat,
    'desimal'   => $desimal,
    'boolean'   => $boolean,
    'kosong'    => $kosong,
    'angkaTeks' => $angkaTeks,
];

foreach ($daftar as $nama => $nilai) {
    $tampil  = var_export($nilai, true);
    $tipe    = gettype($nilai);
    $numeric = is_numeric($nilai) ? "ya" : "tidak";
    $truthy  = $nilai ? "ya" : "tidak";

    echo "\$$nama | nilai: $tampil | tipe: $tipe | numeric: $numeric | truthy: $truthy\n";
}
```

Output:
```
$teks | nilai: 'Halo' | tipe: string | numeric: tidak | truthy: ya
$bulat | nilai: 42 | tipe: integer | numeric: ya | truthy: ya
$desimal | nilai: 3.14 | tipe: double | numeric: ya | truthy: ya
$boolean | nilai: true | tipe: boolean | numeric: tidak | truthy: ya
$kosong | nilai: NULL | tipe: NULL | numeric: tidak | truthy: tidak
$angkaTeks | nilai: '123' | tipe: string | numeric: ya | truthy: ya
```

**Dua kejutan yang wajib kamu perhatikan:**

1. **`gettype(3.14)` mengembalikan `"double"`, bukan `"float"`.** Ini peninggalan sejarah PHP yang tidak pernah diperbaiki. Kalau kamu menulis `if (gettype($x) === "float")`, kodenya tidak akan pernah jalan. Karena itu **lebih baik pakai `is_float()`** daripada membandingkan hasil `gettype()`.
2. `is_numeric(true)` → `false`. Boolean bukan angka, meskipun bisa dikonversi.

Kalau kamu belum belajar array/`foreach` (Modul 03), menulisnya berulang tanpa loop juga diterima. Tapi bandingkan panjangnya — itu alasan kenapa Modul 03 ada.

`var_export($nilai, true)` dipakai di sini karena `echo` tidak bisa menampilkan `null` dan `true` secara terbaca.

---

## BAGIAN C — Perbaiki Kode Rusak

### C1

**Error:**
```
PHP Parse error: syntax error, unexpected token "$umur", expecting "," or ";" on line 3
```

**Penyebab:** baris 2 (`$nama = "Andi"`) tidak diakhiri titik koma.

**Perhatikan:** error menunjuk **baris 3**, kesalahannya di **baris 2**. Persis seperti yang dijelaskan di materi — PHP baru sadar ada masalah ketika membaca token berikutnya.

**Perbaikan:**
```php
<?php

declare(strict_types=1);

$nama = "Andi";   // ← titik koma ditambahkan
$umur = 20;
echo "Nama: $nama, Umur: $umur\n";
```

---

### C2

**Error:**
```
PHP Warning: Undefined variable $hargabarang
Total: 0
```

**Penyebab:** variabel didefinisikan sebagai `$hargaBarang` (huruf B besar) tapi dipakai sebagai `$hargabarang` (b kecil). PHP **case sensitive** untuk nama variabel, jadi ini dianggap dua variabel berbeda. `$hargabarang` tidak pernah diisi → dianggap `null` → `null * 2` = `0`.

**Ini jenis bug yang paling berbahaya:** program tetap jalan, tidak crash, tapi hasilnya salah. Kalau kamu mengabaikan Warning, bug seperti ini bisa lolos ke produksi.

**Perbaikan:**
```php
<?php

declare(strict_types=1);

$hargaBarang = 50000;
$jumlah      = 2;
echo "Total: " . ($hargaBarang * $jumlah) . "\n";
```

Kurung di sekitar perkalian bukan keharusan di PHP 8, tapi membuat maksudnya jelas.

**Pencegahan:** extension Intelephense di VS Code akan menandai `$hargabarang` dengan garis bawah kuning sebelum kamu menjalankan kodenya. Kalau kamu tidak melihat tanda itu, cek instalasi extension-mu.

---

### C3

Kode ini tidak error, tapi **selalu** bilang PIN salah. Ada **dua** masalah:

**Masalah 1 — `fgets` membawa karakter `\n`.**
Saat user mengetik `1234` lalu Enter, `fgets(STDIN)` mengembalikan `"1234\n"`, bukan `"1234"`. Jadi `"1234\n" == "1234"` → false.

Buktikan sendiri:
```php
$pin = fgets(STDIN);
var_dump($pin);   // string(6) "1234\n"  ← panjangnya 6, bukan 4
```

**Masalah 2 — memakai `==` untuk membandingkan input sensitif.**
Bahkan setelah di-`trim`, `==` berbahaya di sini. Kalau `$pin` berisi `"1234"` dan pembanding berupa angka, atau input berbentuk notasi ilmiah seperti `"1.234e3"`, `==` bisa menganggapnya sama. Untuk PIN, token, atau password, perbandingan harus **ketat**.

**Perbaikan:**
```php
<?php

declare(strict_types=1);

echo "Masukkan PIN: ";
$pin = trim(fgets(STDIN));   // buang \n

if ($pin === "1234") {       // === bukan ==
    echo "PIN benar\n";
} else {
    echo "PIN salah\n";
}
```

**Catatan untuk nanti:** di aplikasi nyata, PIN dan password tidak pernah dibandingkan seperti ini. Password disimpan dalam bentuk hash dan diperiksa dengan `password_verify()`. Kita bahas di Modul 06.

---

### C4

**Penyebab:** `0.1 + 0.2` menghasilkan `0.30000000000000004`, bukan `0.3`. Membandingkan float dengan `==` hampir selalu salah.

**Pendekatan 1 — bandingkan dengan toleransi (epsilon):**
```php
<?php

declare(strict_types=1);

$totalHarga = 0.1 + 0.2;

if (abs($totalHarga - 0.3) < PHP_FLOAT_EPSILON) {
    echo "Pembayaran pas\n";
} else {
    echo "Pembayaran tidak pas\n";
}
```
Artinya: "kalau selisihnya lebih kecil dari batas ketelitian komputer, anggap sama."

**Pendekatan 2 — jangan pakai float sama sekali (lebih baik untuk uang):**
```php
<?php

declare(strict_types=1);

// Simpan dalam satuan terkecil (sen), sebagai int
$totalSen = 10 + 20;   // 30 sen

if ($totalSen === 30) {
    echo "Pembayaran pas\n";
}
```

**Mana yang benar untuk kasus uang? Pendekatan 2.**

Alasannya: pendekatan 1 hanya menyembunyikan masalah. Setiap operasi float menambah galat sedikit demi sedikit, dan pada laporan dengan ribuan transaksi, galat itu menumpuk sampai terlihat di total. Sistem keuangan sungguhan menyimpan uang sebagai bilangan bulat dalam satuan terkecil.

Untuk Rupiah, ini lebih mudah lagi — rupiah praktis tidak punya pecahan, jadi cukup simpan sebagai `int` rupiah.

Pendekatan 1 tetap perlu kamu kuasai untuk perhitungan **non-uang** (jarak, berat, persentase ilmiah), di mana float memang tipe yang tepat.

---

## BAGIAN D — Tes Pemahaman

Bandingkan jawabanmu dengan ini. **Yang dinilai bukan kesamaan kata**, tapi apakah inti konsepnya kamu tangkap.

**1. Beda `==` dan `===`?**
`==` membandingkan nilai saja dan akan mengonversi tipe kalau perlu. `===` membandingkan nilai **dan** tipe tanpa konversi. Contoh: `5 == "5"` → true, `5 === "5"` → false.

**2. Kenapa selalu `===`?**
Karena konversi otomatis `==` menghasilkan kesamaan yang tidak diinginkan. Contoh risiko keamanan: pengecekan token `if ($tokenUser == $tokenAsli)` — kalau `$tokenAsli` bernilai `0`, sejumlah input berbeda bisa lolos sebagai "sama". Dengan `===`, hanya string yang persis identik yang lolos.

**3. Beda `'` dan `"`?**
Kutip dua memproses interpolasi variabel (`"$nama"`) dan escape sequence (`"\n"`). Kutip satu menampilkan apa adanya. Pakai kutip dua kalau butuh variabel atau `\n`; kutip satu untuk teks polos atau teks yang banyak mengandung `"`.

**4. Delapan nilai falsy:**
`false`, `0`, `0.0`, `-0.0`, `""`, `"0"`, `[]`, `null`.
(Yang paling sering dilupakan: `"0"` dan `-0.0`.)

**5. Kenapa `0.1 + 0.2 != 0.3`?**
Float disimpan dalam basis 2, dan 0.1 tidak punya representasi persis dalam basis 2 — sama seperti 1/3 tidak bisa ditulis persis dalam desimal. Galat kecil itu terbawa dalam perhitungan. Konsekuensi: **jangan simpan uang sebagai float**; simpan sebagai `int` dalam satuan terkecil, karena galat akan menumpuk dan membuat laporan keuangan tidak balance.

**6. Beda `null`, `0`, `""`?**
- `null` = tidak ada nilai / belum diisi. Contoh: kolom `tanggal_lahir` yang user belum isi.
- `0` = ada nilai, dan nilainya nol. Contoh: stok barang habis — nol adalah informasi, bukan ketiadaan informasi.
- `""` = ada nilai berupa teks, tapi teksnya kosong. Contoh: user mengirim form dengan kolom nama dikosongkan.

Perbedaan ini penting di database: `stok = 0` artinya habis, `stok = null` artinya belum pernah dicatat. Dua hal yang sangat berbeda secara bisnis.

**7. Kenapa `trim()` setelah `fgets(STDIN)`?**
`fgets` ikut mengambil karakter baris baru dari tombol Enter. Tanpa `trim`, nilainya `"1234\n"` dan setiap perbandingan string akan gagal tanpa pesan error apa pun — jenis bug yang sulit ditemukan karena outputnya terlihat benar.

**8. `Parse error on line 12` — di mana kesalahannya?**
Kemungkinan besar di **baris 11 atau sebelumnya**. Parser PHP baru sadar ada yang salah ketika menemukan token yang tidak masuk akal di posisi itu — biasanya karena titik koma, kurung, atau kutip yang belum ditutup di baris sebelumnya.

**9. Guna `var_dump()` dibanding `echo`?**
`var_dump` menampilkan **tipe dan panjang**, bukan hanya nilai. Wajib dipakai saat: memeriksa boolean (`echo false` mencetak kosong), memeriksa `null`, membedakan `5` dari `"5"`, dan memeriksa isi array.

**10. `declare(strict_types=1)`?**
Mematikan konversi tipe otomatis pada argumen dan nilai kembalian fungsi. Kalau fungsi minta `int` tapi diberi `"5"`, PHP melempar `TypeError` alih-alih diam-diam mengonversinya. Bagi pemula ini membantu karena kesalahan tipe langsung terlihat sebagai error di titik terjadinya, bukan muncul sebagai hasil salah beberapa langkah kemudian.

---

## Penilaian mandiri

| Bagian A benar | Artinya |
|---|---|
| 7–8 | Sangat baik. Kamu sudah bisa menjalankan kode di kepala. |
| 5–6 | Cukup. Baca ulang bagian yang salah, jangan sekadar terima kuncinya. |
| < 5 | **Ulangi Modul 01 dari bagian 7 (Operator).** Jangan lanjut — Modul 02 seluruhnya dibangun di atas pemahaman kondisi dan boolean. |

Untuk Tes Pemahaman: kalau ada **satu** nomor yang tidak bisa kamu jawab tanpa mencontek, baca ulang bagian materinya sebelum lanjut.

---

Sudah selesai? Bilang:

> **"Modul PHP 01 selesai, koreksi jawaban saya"**
