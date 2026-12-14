# Kunci Jawaban Modul 02

> ⛔ Jangan dibuka sebelum semua soal dicoba dan dijalankan.

Semua output di bawah **diverifikasi dengan menjalankan kodenya di PHP 8.3.30**.

---

## BAGIAN A — Prediksi Output

### A1
```
D
```
Nilai 95 memenuhi `>= 60` di cabang **pertama**, jadi PHP berhenti di situ. Cabang `>= 90` tidak pernah diperiksa.

Ini kesalahan urutan `elseif` — pelajaran utama modul ini. **Susun dari kondisi paling ketat ke paling longgar.**

### A2
```
Senin
Selasa
```
`case 1` tidak punya `break`, jadi eksekusi **jatuh** ke `case 2` dan mencetak "Selasa" juga. `case 3` tidak ikut tercetak karena `case 2` punya `break`.

### A3
```
012345
setelah loop i = 6
```
Blok dijalankan **6 kali** (i = 0,1,2,3,4,5), bukan 5. Setelah loop berhenti, `$i` bernilai **6** — nilai yang membuat kondisi gagal.

Fakta bahwa `$i` masih bisa diakses setelah loop kadang berguna, tapi lebih sering menjadi sumber kebingungan. Di Modul 03 kamu akan lebih banyak memakai `foreach`, yang tidak punya masalah ini.

### A4
```
1 3
```
Jejaknya:

| Cek `$i < 3` | `$i++` jadi | `=== 2`? | Hasil |
|---|---|---|---|
| 0 < 3 ✓ | 1 | tidak | cetak `1` |
| 1 < 3 ✓ | 2 | **ya** | `continue`, tidak dicetak |
| 2 < 3 ✓ | 3 | tidak | cetak `3` |
| 3 < 3 ✗ | — | — | loop berhenti |

### A5
```
11 21 31
```
Loop dalam selalu `break` saat `$j === 2`, jadi hanya `$j = 1` yang sempat dicetak setiap putaran. `break` hanya keluar dari loop **dalam**, sehingga loop luar tetap berjalan 3 kali.

### A6
```
Masuk if
20
```
`$x = 20` adalah **penugasan**, bukan perbandingan. Ekspresi penugasan menghasilkan nilai yang ditugaskan (20), dan 20 adalah truthy → blok `if` jalan.

Efek sampingnya lebih parah: nilai `$x` **berubah** dari 10 menjadi 20. Kondisi ini juga akan selalu `true` untuk nilai apa pun kecuali yang falsy.

Kalau maksudnya membandingkan, harus `if ($x === 20)`.

### A7
```
Angka nol
```
`switch` memakai perbandingan longgar `==`. `"0" == 0` → true, jadi `case 0` yang cocok lebih dulu.

Kalau ini ditulis dengan `match`, hasilnya berbeda:
```php
match ($status) {
    0   => "Angka nol",
    "0" => "String nol",   // ← ini yang jalan, karena match pakai ===
};
```

### A8
```
C
```
Sama persis dengan jebakan A1, hanya berganti bentuk. `match(true)` juga memeriksa **berurutan dari atas** dan berhenti di cabang pertama yang `true`. Nilai 85 memenuhi `>= 70` lebih dulu.

**Pelajarannya:** mengganti `if/elseif` dengan `match(true)` membuat kode lebih ringkas, tapi **tidak** menyelamatkanmu dari kesalahan urutan. Urutan tetap harus dari ketat ke longgar.

---

## BAGIAN B — Menulis Kode

### B1 — Kalkulator Grade

```php
<?php

declare(strict_types=1);

echo "Masukkan nilai (0-100): ";
$nilai = (int) trim(fgets(STDIN));

if ($nilai < 0 || $nilai > 100) {
    echo "Nilai harus antara 0 dan 100.\n";
    exit(1);   // hentikan program dengan kode error
}

// ---------- Versi 1: if / elseif ----------
if ($nilai >= 90) {
    $grade = "A";
    $ket   = "Sangat Baik";
} elseif ($nilai >= 80) {
    $grade = "B";
    $ket   = "Baik";
} elseif ($nilai >= 70) {
    $grade = "C";
    $ket   = "Cukup";
} elseif ($nilai >= 60) {
    $grade = "D";
    $ket   = "Kurang";
} else {
    $grade = "E";
    $ket   = "Gagal";
}

echo "[if]    Nilai $nilai = $grade ($ket)\n";

// ---------- Versi 2: match(true) ----------
$grade2 = match (true) {
    $nilai >= 90 => "A",
    $nilai >= 80 => "B",
    $nilai >= 70 => "C",
    $nilai >= 60 => "D",
    default      => "E",
};

$ket2 = match ($grade2) {
    "A" => "Sangat Baik",
    "B" => "Baik",
    "C" => "Cukup",
    "D" => "Kurang",
    "E" => "Gagal",
};

echo "[match] Nilai $nilai = $grade2 ($ket2)\n";

// Kesimpulan:
// Versi match lebih pendek dan tidak mengulang kata "elseif" berkali-kali.
// Tapi match hanya bisa MENGHASILKAN NILAI. Kalau tiap cabang perlu
// menjalankan beberapa baris perintah (misal menulis log, kirim email),
// if/elseif tetap lebih tepat.
```

**Catatan `exit(1)`:** `exit` menghentikan program. Angka di dalamnya adalah *exit code* — `0` berarti sukses, selain nol berarti gagal. Sistem otomatis (CI, cron) membaca angka ini untuk tahu apakah program berjalan normal. Biasakan memakai `exit(1)` untuk kondisi error.

---

### B2 — Menu ATM

```php
<?php

declare(strict_types=1);

$saldo = 500000;

while (true) {
    echo "\n=== ATM ===\n";
    echo "Saldo: Rp " . number_format($saldo, 0, ',', '.') . "\n\n";
    echo "1. Cek Saldo\n";
    echo "2. Setor Tunai\n";
    echo "3. Tarik Tunai\n";
    echo "4. Keluar\n";
    echo "Pilih: ";

    $pilihan = trim(fgets(STDIN));

    if ($pilihan === "4") {
        echo "Terima kasih.\n";
        break;                      // satu-satunya jalan keluar dari loop
    }

    if ($pilihan === "1") {
        echo "Saldo Anda: Rp " . number_format($saldo, 0, ',', '.') . "\n";
        continue;
    }

    if ($pilihan === "2") {
        echo "Jumlah setor: ";
        $jumlah = (int) trim(fgets(STDIN));

        if ($jumlah < 10000) {
            echo "Setoran minimal Rp 10.000.\n";
            continue;
        }

        $saldo += $jumlah;
        echo "Berhasil. Saldo sekarang: Rp " . number_format($saldo, 0, ',', '.') . "\n";
        continue;
    }

    if ($pilihan === "3") {
        echo "Jumlah tarik: ";
        $jumlah = (int) trim(fgets(STDIN));

        if ($jumlah <= 0) {
            echo "Jumlah harus lebih dari nol.\n";
            continue;
        }

        if ($jumlah % 50000 !== 0) {
            echo "Penarikan harus kelipatan Rp 50.000.\n";
            continue;
        }

        if ($jumlah > $saldo) {
            echo "Saldo tidak cukup.\n";
            continue;
        }

        $saldo -= $jumlah;
        echo "Berhasil. Saldo sekarang: Rp " . number_format($saldo, 0, ',', '.') . "\n";
        continue;
    }

    echo "Pilihan tidak valid.\n";
}
```

**Tiga hal yang diuji soal ini:**

1. **`while (true)` dengan `break`** — pola standar untuk menu yang berjalan sampai user memilih keluar. Ini infinite loop yang **disengaja**, dan aman karena ada jalan keluar yang jelas.

2. **Guard clause di dalam loop.** Setiap validasi diperiksa terpisah lalu `continue`. Bandingkan dengan versi bersarang:
   ```php
   if ($jumlah > 0) {
       if ($jumlah % 50000 === 0) {
           if ($jumlah <= $saldo) {
               $saldo -= $jumlah;
           } else { ... }
       } else { ... }
   } else { ... }
   ```
   Isinya sama, tapi jauh lebih sulit dibaca. Versi guard clause juga lebih mudah ditambah aturan baru.

3. **Urutan validasi.** Periksa jumlah valid → kelipatan → saldo cukup. Kalau urutan dibalik dan saldo diperiksa duluan, user yang memasukkan `-100000` akan lolos (karena `-100000 <= $saldo`).

**Kenapa `$pilihan` dibandingkan sebagai string `"4"`, bukan angka `4`?** Karena `fgets` mengembalikan string. Kalau kamu meng-cast ke `int` dan user mengetik `abc`, hasilnya `0` — bukan input valid, tapi juga tidak jelas salahnya. Membandingkan sebagai string lebih jujur terhadap apa yang benar-benar diketik user.

---

### B3 — FizzBuzz

**Versi 1 — if/elseif:**

```php
<?php

declare(strict_types=1);

for ($n = 1; $n <= 100; $n++) {
    if ($n % 15 === 0) {          // WAJIB diperiksa PERTAMA
        echo "FizzBuzz\n";
    } elseif ($n % 3 === 0) {
        echo "Fizz\n";
    } elseif ($n % 5 === 0) {
        echo "Buzz\n";
    } else {
        echo "$n\n";
    }
}
```

**Kenapa `% 15` harus diperiksa pertama?**

Angka 15 habis dibagi 3 **dan** 5. Kalau `% 3` diperiksa lebih dulu, 15 masuk ke cabang itu dan mencetak "Fizz", lalu `elseif` berikutnya tidak pernah dievaluasi.

Ini persis kesalahan urutan yang sama dengan A1 dan A8 — tiga soal berbeda, satu pelajaran yang sama. Itu disengaja.

Alternatif tanpa angka 15: `if ($n % 3 === 0 && $n % 5 === 0)`. Sama benarnya, dan lebih jelas menyatakan maksudnya.

**Versi 2 — bangun string bertahap:**

```php
<?php

declare(strict_types=1);

for ($n = 1; $n <= 100; $n++) {
    $keluaran = "";

    if ($n % 3 === 0) {
        $keluaran .= "Fizz";
    }

    if ($n % 5 === 0) {
        $keluaran .= "Buzz";
    }

    echo ($keluaran !== "" ? $keluaran : (string) $n) . "\n";
}
```

Versi ini lebih baik karena:

- **Tidak ada kasus khusus.** Angka 15 memenuhi kedua `if`, jadi otomatis menghasilkan `"Fizz" . "Buzz"` = `"FizzBuzz"`. Tidak perlu memikirkan urutan sama sekali.
- **Mudah diperluas.** Menambah aturan "kelipatan 7 → Bazz" cukup menambah satu blok `if`. Di versi pertama, kamu harus menangani kombinasi 3×7, 5×7, dan 3×5×7 — jumlah cabangnya meledak.

Perhatikan pengecekan `$keluaran !== ""`, bukan `if ($keluaran)`. Di sini keduanya kebetulan sama hasilnya, tapi membiasakan perbandingan eksplisit menyelamatkanmu dari jebakan `"0"` yang dibahas di Modul 01.

**Kenapa soal ini dipakai untuk menyaring pelamar?** Bukan karena sulit — tapi karena menguji apakah kamu paham modulo, urutan kondisi, dan bisa menerjemahkan aturan yang ditulis dalam bahasa manusia menjadi kode. Banyak pelamar gagal karena mengabaikan kasus kelipatan 15.

---

### B4 — Piramida Bintang

Cari polanya dulu dengan tabel, untuk tinggi 5:

| Baris `$i` | Spasi | Bintang |
|---|---|---|
| 1 | 4 | 1 |
| 2 | 3 | 3 |
| 3 | 2 | 5 |
| 4 | 1 | 7 |
| 5 | 0 | 9 |

Spasi = `$tinggi - $i`. Bintang = `2 * $i - 1` (deret ganjil).

```php
<?php

declare(strict_types=1);

echo "Tinggi piramida: ";
$tinggi = (int) trim(fgets(STDIN));

if ($tinggi < 1) {
    echo "Tinggi minimal 1.\n";
    exit(1);
}

echo "\n";
for ($i = 1; $i <= $tinggi; $i++) {
    echo str_repeat(" ", $tinggi - $i) . str_repeat("*", 2 * $i - 1) . "\n";
}

echo "\n--- Terbalik ---\n";
for ($i = $tinggi; $i >= 1; $i--) {          // cukup balik arah loop
    echo str_repeat(" ", $tinggi - $i) . str_repeat("*", 2 * $i - 1) . "\n";
}
```

Output untuk 5:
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

**Piramida terbalik tidak butuh rumus baru** — cukup jalankan loop yang sama dari `$tinggi` mundur ke 1. Kalau kamu menulis rumus terpisah untuk versi terbalik, kamu bekerja lebih keras daripada perlu.

**Cara mengerjakan soal pola seperti ini:** jangan langsung menulis kode. Gambar dulu hasilnya di kertas, hitung spasi dan bintang tiap baris, buat tabel seperti di atas, baru cari rumusnya. Menebak-nebak rumus langsung di editor akan memakan waktu berkali lipat.

---

### B5 — Bilangan Prima

**Versi dasar:**

```php
<?php

declare(strict_types=1);

$total = 0;

echo "Bilangan prima 1-100:\n";

for ($n = 2; $n <= 100; $n++) {     // mulai dari 2, karena 1 bukan prima
    $prima = true;

    for ($d = 2; $d < $n; $d++) {
        if ($n % $d === 0) {
            $prima = false;
            break;                   // sudah pasti tidak prima, hentikan
        }
    }

    if ($prima) {
        echo "$n ";
        $total++;
    }
}

echo "\nTotal: $total bilangan\n";
```

Output:
```
2 3 5 7 11 13 17 19 23 29 31 37 41 43 47 53 59 61 67 71 73 79 83 89 97
Total: 25 bilangan
```

**Kenapa `break` penting di sini?** Untuk angka 100, tanpa `break` PHP memeriksa 98 pembagi meskipun sudah ketahuan tidak prima di pembagi pertama (2). Dengan `break`, ia berhenti langsung. Untuk rentang 1–100 bedanya tidak terasa, tapi polanya penting: **berhenti begitu jawabannya sudah pasti.**

**Versi optimal (bonus):**

```php
for ($d = 2; $d * $d <= $n; $d++) {
    if ($n % $d === 0) {
        $prima = false;
        break;
    }
}
```

**Kenapa cukup sampai akar `$n`?**

Kalau `$n` punya pembagi, pembagi itu selalu berpasangan: `$n = a × b`. Kalau `a` lebih besar dari √n, maka `b` pasti lebih kecil dari √n — jadi kita **sudah menemukannya** sebelum mencapai √n.

Contoh 36: pasangannya 1×36, 2×18, 3×12, 4×9, 6×6. Setelah 6 (= √36), pasangannya hanya mengulang yang sudah lewat dalam urutan terbalik (9×4, 12×3, ...). Memeriksa di atas √n adalah pekerjaan sia-sia.

**Kenapa `$d * $d <= $n` dan bukan `$d <= sqrt($n)`?** Karena `sqrt()` menghasilkan float, dan membandingkan float bisa meleset di kasus batas (ingat Modul 01). Perkalian bilangan bulat selalu tepat.

Dampaknya untuk `$n = 1.000.000`: dari 999.998 pemeriksaan menjadi 999. **Seribu kali lebih cepat.** Ini contoh konkret kenapa efisiensi algoritma ditanyakan saat interview.

---

### B6 — Tebak Angka

```php
<?php

declare(strict_types=1);

$rahasia    = rand(1, 100);
$maksimal   = 7;
$percobaan  = 0;
$menang     = false;

echo "Saya memilih angka 1-100. Kamu punya $maksimal percobaan.\n";

while ($percobaan < $maksimal) {
    echo "Tebak angka 1-100: ";
    $tebakan = (int) trim(fgets(STDIN));

    if ($tebakan < 1 || $tebakan > 100) {
        echo "Angka harus 1-100. Ini tidak dihitung sebagai percobaan.\n";
        continue;                    // continue SEBELUM $percobaan++
    }

    $percobaan++;

    if ($tebakan === $rahasia) {
        echo "Benar! Kamu menebak dalam $percobaan percobaan.\n";
        $menang = true;
        break;
    }

    $sisa = $maksimal - $percobaan;

    if ($tebakan < $rahasia) {
        echo "Terlalu kecil! Sisa $sisa percobaan.\n";
    } else {
        echo "Terlalu besar! Sisa $sisa percobaan.\n";
    }
}

if (!$menang) {
    echo "Percobaan habis. Angkanya adalah $rahasia.\n";
}
```

**Detail yang menentukan benar-salahnya soal ini:** letak `continue` **sebelum** `$percobaan++`. Kalau `$percobaan++` ditaruh di atas validasi, input tidak valid ikut mengurangi jatah percobaan — melanggar syarat soal.

**Jawaban pertanyaan: kenapa 7 percobaan cukup?**

Strateginya **binary search** — selalu tebak nilai tengah dari rentang yang masih mungkin.

Setiap tebakan membuang **separuh** kemungkinan:

| Percobaan | Sisa kemungkinan |
|---|---|
| awal | 100 |
| 1 | 50 |
| 2 | 25 |
| 3 | 13 |
| 4 | 7 |
| 5 | 4 |
| 6 | 2 |
| 7 | 1 |

Karena 2⁷ = 128 > 100, tujuh kali pembagian dua selalu cukup untuk menyisakan satu kemungkinan.

Ini bukan sekadar trik permainan. Binary search adalah algoritma pencarian fundamental, dan alasan **indeks database** bisa mencari satu baris di antara jutaan baris dalam hitungan milidetik. Kamu akan bertemu lagi dengan konsep ini di Modul 07.

---

### B7 — Tabel Perkalian

```php
<?php

declare(strict_types=1);

$lebar = 4;

// Baris header
echo str_repeat(" ", $lebar);
for ($k = 1; $k <= 9; $k++) {
    echo str_pad((string) $k, $lebar, " ", STR_PAD_LEFT);
}
echo "\n";

// Isi tabel
for ($i = 1; $i <= 9; $i++) {
    echo str_pad((string) $i, $lebar, " ", STR_PAD_LEFT);       // label baris

    for ($j = 1; $j <= 9; $j++) {
        echo str_pad((string) ($i * $j), $lebar, " ", STR_PAD_LEFT);
    }

    echo "\n";
}
```

Output:
```
       1   2   3   4   5   6   7   8   9
   1   1   2   3   4   5   6   7   8   9
   2   2   4   6   8  10  12  14  16  18
   3   3   6   9  12  15  18  21  24  27
   4   4   8  12  16  20  24  28  32  36
   5   5  10  15  20  25  30  35  40  45
   6   6  12  18  24  30  36  42  48  54
   7   7  14  21  28  35  42  49  56  63
   8   8  16  24  32  40  48  56  64  72
   9   9  18  27  36  45  54  63  72  81
```

Spasi persis boleh berbeda dari contoh di soal — yang penting kolomnya lurus.

**Kenapa `$lebar` disimpan sebagai variabel?** Kalau nanti tabelnya sampai 20×20, angka bisa 3 digit dan lebarnya harus diubah. Dengan variabel, cukup ubah satu tempat. Menuliskan angka `4` di empat tempat berbeda adalah *magic number* — kalau kamu mengubahnya nanti, hampir pasti ada satu yang terlewat.

**Catatan `(string)`:** `str_pad()` menuntut `string`. Karena file memakai `declare(strict_types=1)`, PHP menolak mengonversi `int` secara diam-diam. Tanpa `strict_types`, PHP akan mengonversi otomatis — dan kamu kehilangan kesempatan menyadari tipe apa yang sedang mengalir di kodemu.

---

### B8 — Fibonacci

```php
<?php

declare(strict_types=1);

$a = 0;
$b = 1;

for ($i = 1; $i <= 15; $i++) {
    echo "$a ";

    $berikutnya = $a + $b;   // hitung dulu, SEBELUM $a tertimpa
    $a = $b;
    $b = $berikutnya;
}

echo "\n";
```

Output:
```
0 1 1 2 3 5 8 13 21 34 55 89 144 233 377
```

Jejak tiga putaran pertama:

| Putaran | Cetak | `$berikutnya` | `$a` baru | `$b` baru |
|---|---|---|---|---|
| awal | — | — | 0 | 1 |
| 1 | 0 | 0+1=1 | 1 | 1 |
| 2 | 1 | 1+1=2 | 1 | 2 |
| 3 | 1 | 1+2=3 | 2 | 3 |

**Kenapa `$berikutnya` diperlukan?** Ini persis masalah yang sama dengan soal tukar nilai di Modul 01 (B4). Kalau kamu menulis:

```php
$a = $b;              // nilai lama $a HILANG
$b = $a + $b;         // salah: $a sudah bukan nilai lama
```

Nilai lama `$a` tertimpa sebelum sempat dipakai. Variabel sementara menyimpannya.

Alternatif ringkas dengan destructuring:
```php
[$a, $b] = [$b, $a + $b];
```
Sisi kanan dihitung **seluruhnya** dulu (memakai nilai lama), baru ditugaskan. Karena itu tidak butuh variabel bantu.

---

## BAGIAN C — Perbaiki Kode Rusak

### C1 — Infinite loop

Program mencetak `1 1 1 1 ...` selamanya. `$i` tidak pernah berubah, jadi `$i <= 5` selamanya `true`.

Hentikan dengan **`Ctrl + C`**.

**Perbaikan:**
```php
<?php

declare(strict_types=1);

$i = 1;
while ($i <= 5) {
    echo "$i ";
    $i++;              // ← tanpa baris ini, kondisi tidak pernah menjadi false
}
echo "\n";
```

Untuk perulangan berjumlah tetap seperti ini, `for` sebenarnya pilihan yang lebih tepat — karena bagian `$i++` menjadi bagian dari struktur dan tidak bisa terlupa:
```php
for ($i = 1; $i <= 5; $i++) {
    echo "$i ";
}
```

**Pelajarannya:** kalau jumlah putaran diketahui, pakai `for`. `while` lebih rawan lupa mengubah variabel kondisi.

---

### C2 — `if` tanpa kurung kurawal

Output untuk `$umur = 15`:
```
Boleh menyetir
```

Baris pertama benar tidak tercetak. Tapi baris kedua tercetak — padahal indentasinya membuatnya **terlihat** ada di dalam `if`.

`if` tanpa `{ }` hanya menguasai **satu perintah** setelahnya. Indentasi tidak berarti apa-apa bagi PHP; itu hanya untuk mata manusia.

**Perbaikan:**
```php
<?php

declare(strict_types=1);

$umur = 15;

if ($umur >= 17) {
    echo "Boleh punya SIM\n";
    echo "Boleh menyetir\n";
}
```

Kesalahan ini pernah menyebabkan celah keamanan serius di dunia nyata (bug "goto fail" di Apple, 2014), dari pola yang persis sama. **Selalu pakai kurung kurawal.**

---

### C3 — Off-by-one

`for ($i = 0; $i <= 5; $i++)` berjalan untuk i = 0,1,2,3,4,5 → **6 kali**, bukan 5.

**Perbaikan (dua cara, keduanya benar):**
```php
for ($i = 0; $i < 5; $i++) { echo "*"; }    // mulai 0 → pakai <
for ($i = 1; $i <= 5; $i++) { echo "*"; }   // mulai 1 → pakai <=
```

Hafalkan pasangan ini. Off-by-one adalah kesalahan paling umum dalam pemrograman, dan pola ini menghilangkan sebagian besarnya.

---

### C4 — Fall-through di `switch`

Output saat ini:
```
Akses penuh
Bisa edit konten
```

`case "admin"` tidak punya `break`, jadi jatuh ke `case "editor"`.

**Kalau ini tidak disengaja — perbaikannya:**
```php
<?php

declare(strict_types=1);

$role = "admin";

switch ($role) {
    case "admin":
        echo "Akses penuh\n";
        break;                      // ← ditambahkan
    case "editor":
        echo "Bisa edit konten\n";
        break;
    case "viewer":
        echo "Hanya bisa lihat\n";
        break;
    default:
        echo "Role tidak dikenal\n";
        break;
}
```

`default` juga ditambahkan — tanpa itu, role yang tidak dikenal tidak menghasilkan pesan apa pun, dan kamu tidak akan tahu ada yang salah.

**Kalau fall-through memang disengaja (admin mewarisi semua akses editor):**
```php
switch ($role) {
    case "admin":
        echo "Akses penuh\n";
        // fall-through disengaja: admin punya semua hak editor
    case "editor":
        echo "Bisa edit konten\n";
        // fall-through disengaja: editor punya semua hak viewer
    case "viewer":
        echo "Hanya bisa lihat\n";
        break;
    default:
        echo "Role tidak dikenal\n";
}
```

**Komentar `// fall-through disengaja` itu wajib.** Tanpa komentar, orang berikutnya (termasuk kamu tiga bulan lagi) akan mengira itu bug dan "memperbaikinya" dengan menambah `break` — merusak logika yang benar.

Versi `match` yang lebih jelas untuk maksud ini:
```php
$izin = match ($role) {
    "admin"  => ["Akses penuh", "Bisa edit konten", "Hanya bisa lihat"],
    "editor" => ["Bisa edit konten", "Hanya bisa lihat"],
    "viewer" => ["Hanya bisa lihat"],
};
```
(Sintaks array dibahas di Modul 03.)

---

### C5 — Titik koma setelah `if`

Output:
```
Berhasil tarik tunai
Saldo: -50000
```

**Saldo menjadi negatif.** Ini bug yang di aplikasi nyata berarti uang hilang.

Penyebabnya satu karakter: **titik koma di akhir baris `if`**.

```php
if ($saldo - $tarik >= 0);      // ← titik koma ini mengakhiri if
{                                // ← blok ini BUKAN milik if,
    $saldo -= $tarik;            //    ini blok kode biasa yang selalu jalan
}
```

Bagi PHP, `if (kondisi);` berarti "kalau kondisi benar, tidak lakukan apa-apa". Blok `{ }` di bawahnya berdiri sendiri dan **selalu** dijalankan.

**Perbaikan:**
```php
<?php

declare(strict_types=1);

$saldo = 100000;
$tarik = 150000;

if ($saldo - $tarik >= 0) {      // tanpa titik koma, kurawal langsung menempel
    $saldo -= $tarik;
    echo "Berhasil tarik tunai\n";
} else {
    echo "Saldo tidak cukup\n";
}

echo "Saldo: $saldo\n";
```

**Kenapa bug ini berbahaya:** tidak ada error, tidak ada warning, dan kodenya *terlihat* benar sekilas. Cara menghindarinya: selalu tulis `{` langsung menempel di baris yang sama dengan `if`, dan aktifkan Error Lens di VS Code — extension itu menandai `if` dengan badan kosong.

---

## BAGIAN D — Tes Pemahaman

**1. Kenapa urutan `if/elseif` penting?**
PHP memeriksa dari atas dan berhenti di kondisi pertama yang `true`. Contoh salah: `if ($n >= 60) "D" elseif ($n >= 90) "A"` — nilai 95 mendapat "D" karena memenuhi syarat pertama, dan cabang "A" tidak pernah dievaluasi. Susun dari paling ketat ke paling longgar.

**2. Lupa `break` di `switch`?**
Eksekusi jatuh ke case berikutnya dan ikut dijalankan (*fall-through*). Disengaja ketika beberapa nilai berbagi perlakuan yang sama, misal `case 6: case 7: echo "Akhir pekan";`. Kalau disengaja, wajib diberi komentar.

**3. Tiga keunggulan `match`:**
- Memakai `===` (ketat), bukan `==`
- Tidak perlu `break`, jadi tidak bisa fall-through tak sengaja
- Menghasilkan nilai yang bisa langsung ditugaskan ke variabel
- (Bonus) Melempar `UnhandledMatchError` kalau tidak ada cabang yang cocok, sehingga kondisi yang terlewat langsung ketahuan

**4. `match(true)`?**
Bentuk `match` yang mencari cabang pertama yang **ekspresinya bernilai `true`**, bukan yang nilainya sama. Dipakai untuk kondisi rentang (`$n >= 90`) atau logika kompleks, sebagai pengganti `if/elseif` berantai yang lebih ringkas.

**5. `for` vs `while`?**
`for` kalau jumlah perulangan diketahui di awal — misal mencetak 100 baris, atau memproses 10 item. `while` kalau tidak diketahui dan bergantung pada kondisi yang berubah — misal membaca input sampai user mengetik "keluar", atau mengurangi saldo sampai habis.

**6. Infinite loop?**
Perulangan yang kondisinya tidak pernah menjadi `false`. Dua penyebab umum: (a) lupa mengubah variabel kondisi di dalam loop, (b) mengubahnya ke arah yang salah. Hentikan dengan **`Ctrl + C`**.

**7. `break` vs `continue`?**
`break` menghentikan seluruh loop. `continue` melewati sisa blok pada putaran itu saja dan lanjut ke putaran berikutnya.

**8. Kenapa `$i = 0; $i <= 5` berjalan 6 kali?**
Karena `$i` mengambil nilai 0, 1, 2, 3, 4, 5 — enam nilai. Menghitung dari nol, `<= 5` berarti "sampai dengan yang ke-6". Pakai `< 5` kalau mulai dari 0.

**9. Guard clause?**
Memeriksa kondisi gagal lebih dulu lalu langsung `return`/`continue`, alih-alih membungkus jalur sukses dalam `if` bersarang. Lebih baik karena setiap syarat berdiri sendiri dan mudah dibaca, jalur sukses rata di kiri tanpa indentasi bertumpuk, dan menambah aturan baru tidak menambah tingkat kedalaman.

**10. Query database di dalam loop?**
Setiap putaran membuat koneksi/query terpisah, sehingga 1.000 data berarti 1.000 query — aplikasi menjadi sangat lambat. Namanya **N+1 problem**. Solusinya: ambil semua data yang dibutuhkan dalam satu query di luar loop.

---

## Penilaian mandiri

| Capaian | Artinya |
|---|---|
| A benar 7–8 **dan** B3, B5, B8 jalan tanpa mencontek | Siap ke Modul 03 |
| B3 (FizzBuzz) masih harus mencontek | **Ulangi sampai bisa dari nol.** Ini standar minimum industri. |
| Bingung membedakan `break` dan `continue` | Baca ulang bagian 8, kerjakan ulang A4 dan A5 |
| C5 tidak ketemu sendiri | Wajar — tapi baca ulang penjelasannya sampai paham |

---

Sudah selesai? Bilang:

> **"Modul PHP 02 selesai, koreksi jawaban saya"**

Saya akan memeriksa file-file di `latihan/` dan menyiapkan Modul 03 (Array & Fungsi) — modul di mana kode mulai terasa seperti kode aplikasi nyata.
