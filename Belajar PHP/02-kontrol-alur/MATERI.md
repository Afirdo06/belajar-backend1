# Modul 02 — Kontrol Alur

**Estimasi:** 12 jam (2 hari)
**Prasyarat:** Modul 01 selesai, Tes Pemahaman sudah dijawab

---

## Sebelum kita mulai

Di Modul 01, semua programmu berjalan lurus: baris 1, baris 2, baris 3, selesai. Setiap kali dijalankan, hasilnya sama persis.

Program seperti itu tidak banyak gunanya. Aplikasi nyata harus bisa **memilih** ("kalau saldonya cukup, proses; kalau tidak, tolak") dan bisa **mengulang** ("tampilkan semua 500 produk").

Dua kemampuan itu isi modul ini. Setelah ini, kodemu mulai terasa seperti aplikasi sungguhan.

Cara belajarnya sama seperti kemarin: buka VS Code di sebelah materi ini, ketik ulang tiap contoh, jalankan, lihat hasilnya. Jangan hanya membaca.

Satu hal tambahan untuk modul ini: **kamu akan membuat program yang macet dan tidak mau berhenti.** Itu memang bagian dari latihannya. Cara menghentikannya adalah menekan **`Ctrl + C`** di terminal. Ingat sekarang, karena kamu akan membutuhkannya sebelum modul ini selesai.

---

## 1. `if` — membuat program bisa memilih

Ini bentuk paling dasar dari pengambilan keputusan.

```php
<?php

declare(strict_types=1);

$umur = 20;

if ($umur >= 17) {
    echo "Boleh membuat KTP\n";
}
```

Cara membacanya persis seperti bahasa Indonesia: *"kalau umur lebih besar atau sama dengan 17, tampilkan pesan itu."*

Kode di dalam `{ }` hanya dijalankan kalau kondisinya benar. Kalau salah, PHP melompatinya begitu saja dan lanjut ke baris setelah `}`.

Coba sendiri: ubah `$umur` menjadi `15`, jalankan lagi. Tidak ada yang tercetak. Program tetap berjalan normal sampai selesai — hanya bagian itu yang dilewati.

### Kondisi itu selalu menghasilkan `true` atau `false`

Ini menghubungkan ke Modul 01. Ingat bahwa `$umur >= 17` menghasilkan boolean?

```php
<?php

$umur = 20;
var_dump($umur >= 17);   // bool(true)
```

`if` sebenarnya sangat sederhana: **ia melihat satu nilai boolean, lalu memutuskan menjalankan blok atau tidak.** Semua yang kamu tulis di dalam kurung hanyalah cara menghasilkan boolean itu.

Kalau kamu paham ini, `if` tidak akan pernah terasa misterius.

### `else` — kalau tidak, lakukan yang lain

```php
<?php

declare(strict_types=1);

$saldo = 50000;
$harga = 100000;

if ($saldo >= $harga) {
    echo "Transaksi berhasil\n";
} else {
    echo "Saldo tidak cukup\n";
}
```

`else` artinya "selain itu". Salah satu dari dua blok itu **pasti** dijalankan — tidak mungkin keduanya, tidak mungkin tidak sama sekali.

### `elseif` — kalau ada lebih dari dua kemungkinan

```php
<?php

declare(strict_types=1);

$nilai = 82;

if ($nilai >= 90) {
    $grade = "A";
} elseif ($nilai >= 80) {
    $grade = "B";
} elseif ($nilai >= 70) {
    $grade = "C";
} elseif ($nilai >= 60) {
    $grade = "D";
} else {
    $grade = "E";
}

echo "Nilai $nilai mendapat grade $grade\n";
```

Sekarang bagian yang **wajib** kamu pahami dengan benar, karena ini penyebab bug yang sangat sering terjadi:

> **PHP memeriksa kondisi berurutan dari atas, dan berhenti di kondisi pertama yang benar. Sisanya tidak diperiksa sama sekali.**

Bayangkan seorang satpam di pintu masuk dengan daftar pertanyaan. Dia bertanya dari atas ke bawah. Begitu ada satu jawaban yang cocok, dia langsung menyuruhmu masuk lewat pintu itu — pertanyaan sisanya tidak ditanyakan lagi.

Mari lihat kenapa itu berbahaya.

### Kesalahan urutan — bug paling umum di modul ini

```php
<?php

$nilai = 95;

if ($nilai >= 60) {
    echo "D\n";
} elseif ($nilai >= 90) {
    echo "A\n";
}
```

Jalankan ini. Hasilnya:

```
D
```

Nilai 95 mendapat **D**. Kenapa?

Karena PHP memeriksa dari atas. Pertanyaan pertama: "apakah 95 ≥ 60?" Ya. Selesai — PHP menjalankan blok itu dan **tidak pernah sampai** ke pertanyaan tentang 90.

Kondisi `>= 60` terlalu longgar untuk ditaruh di atas. Semua nilai di atas 90 juga di atas 60, jadi mereka tertangkap lebih dulu.

> **Aturannya: susun kondisi dari yang paling ketat ke yang paling longgar.**
>
> `>= 90` dulu (paling sedikit yang lolos), baru `>= 80`, baru `>= 70`, dan seterusnya.

Kesalahan ini akan muncul lagi tiga kali dalam bentuk berbeda di modul ini. Itu disengaja — supaya benar-benar menempel.

### Kenapa `elseif`, bukan `if` berulang?

Pertanyaan yang wajar. Bukankah ini sama saja?

```php
<?php

$nilai = 95;

if ($nilai >= 90) { $grade = "A"; }
if ($nilai >= 80) { $grade = "B"; }
if ($nilai >= 70) { $grade = "C"; }

echo $grade;
```

Jalankan. Hasilnya `C`.

Karena ini **tiga `if` yang terpisah**, ketiganya diperiksa. Nilai 95 memenuhi semuanya, jadi `$grade` diisi "A", lalu ditimpa "B", lalu ditimpa "C". Yang tersisa yang terakhir.

Dengan `elseif`, ketiganya menjadi **satu kesatuan keputusan**: pilih salah satu, lalu berhenti.

Perbedaan ini penting dipahami, bukan dihafal. `if` terpisah artinya "ini beberapa pertanyaan berbeda". `elseif` artinya "ini satu pertanyaan dengan beberapa kemungkinan jawaban".

### Selalu pakai kurung kurawal

PHP sebenarnya mengizinkan `if` tanpa `{ }` kalau isinya cuma satu baris:

```php
if ($umur >= 17)
    echo "Dewasa\n";
```

**Jangan pernah lakukan ini.** Ini alasannya:

```php
<?php

$umur = 15;

if ($umur >= 17)
    echo "Boleh punya SIM\n";
    echo "Boleh menyetir\n";
```

Jalankan. Hasilnya:

```
Boleh menyetir
```

Anak umur 15 boleh menyetir. Bagaimana bisa?

Karena `if` tanpa kurawal hanya menguasai **satu perintah** setelahnya. Baris kedua sudah di luar `if`, jadi selalu dijalankan.

Indentasi menipu matamu — bagimu kedua baris itu terlihat "di dalam". Bagi PHP, indentasi tidak berarti apa-apa. PHP hanya melihat: satu perintah setelah `if`, sisanya kode biasa.

Bug persis seperti ini pernah menyebabkan celah keamanan serius di sistem Apple pada 2014, yang membuat koneksi terenkripsi bisa disadap. Namanya "goto fail". Satu baris yang terlihat berada di dalam `if`, padahal tidak.

> **Selalu tulis `{ }`, bahkan untuk satu baris.** Mengetik dua karakter lebih banyak jauh lebih murah daripada mencari bug seperti ini.

---

## 2. Membuat kondisi rumit tetap terbaca

Bagian ini bukan tentang sintaks baru. Ini tentang cara menulis yang membedakan kode pemula dan kode yang layak masuk proyek nyata.

Misalnya kamu memproses pesanan, dan ada empat syarat yang harus dipenuhi. Cara yang paling langsung terpikir:

```php
if ($user !== null) {
    if ($user->aktif) {
        if ($produk->stok >= $jumlah) {
            if ($user->saldo >= $totalHarga) {
                return "Pesanan diproses";
            } else {
                return "Saldo kurang";
            }
        } else {
            return "Stok habis";
        }
    } else {
        return "Akun tidak aktif";
    }
} else {
    return "User tidak ditemukan";
}
```

Kode ini **benar**. Tapi coba baca. Untuk tahu apa yang terjadi kalau stok habis, matamu harus melacak `else` yang mana pasangan `if` yang mana, melewati tumpukan kurung kurawal.

Sekarang bandingkan dengan versi ini:

```php
if ($user === null) {
    return "User tidak ditemukan";
}

if (!$user->aktif) {
    return "Akun tidak aktif";
}

if ($produk->stok < $jumlah) {
    return "Stok habis";
}

if ($user->saldo < $totalHarga) {
    return "Saldo kurang";
}

return "Pesanan diproses";
```

Isinya identik. Tapi sekarang setiap syarat berdiri sendiri, bisa dibaca satu per satu, dan jalur suksesnya ada di paling bawah tanpa indentasi sama sekali.

Cara ini namanya **guard clause** — "penjaga". Idenya: periksa dulu semua alasan untuk **gagal**, keluar segera kalau ketemu, dan apa pun yang lolos sampai bawah pasti valid.

Seperti satpam di lobi gedung: dia tidak menuntunmu ke lift lalu memeriksamu di dalam. Dia menghentikanmu di pintu kalau ada yang tidak beres. Yang sampai ke lift sudah pasti aman.

> **Aturan praktis: kalau kodemu bersarang lebih dari 3 tingkat, hampir selalu ada cara menuliskannya lebih datar.**

Kata `return` di sini artinya "keluar dari fungsi ini sekarang". Kita bahas fungsi lengkap di Modul 03 — untuk sekarang cukup pahami polanya, karena kamu akan memakainya terus.

---

## 3. `switch` — membandingkan satu nilai dengan banyak pilihan

Kadang kamu punya satu variabel dan ingin membandingkannya dengan banyak nilai tetap. Dengan `if` jadinya berulang-ulang:

```php
if ($hari === 1) { echo "Senin"; }
elseif ($hari === 2) { echo "Selasa"; }
elseif ($hari === 3) { echo "Rabu"; }
```

`$hari ===` diulang terus. `switch` menghilangkan pengulangan itu:

```php
<?php

declare(strict_types=1);

$hari = 3;

switch ($hari) {
    case 1:
        echo "Senin\n";
        break;
    case 2:
        echo "Selasa\n";
        break;
    case 3:
        echo "Rabu\n";
        break;
    default:
        echo "Hari tidak dikenal\n";
        break;
}
```

`switch ($hari)` artinya "lihat nilai `$hari`". Setiap `case` adalah satu kemungkinan. `default` adalah "kalau tidak ada yang cocok".

### `break` — dan apa yang terjadi kalau lupa

`break` artinya "sudah, keluar dari `switch`". Kalau lupa, terjadi hal yang aneh:

```php
<?php

$hari = 1;

switch ($hari) {
    case 1:
        echo "Senin\n";
    case 2:
        echo "Selasa\n";
        break;
}
```

Jalankan:

```
Senin
Selasa
```

Padahal `$hari` bernilai 1.

Kenapa? Karena `switch` bekerja berbeda dari yang mungkin kamu bayangkan. Ia **tidak** memilih satu blok lalu menjalankannya. Ia **melompat** ke `case` yang cocok, lalu terus menjalankan semua baris di bawahnya sampai bertemu `break`.

Bayangkan `case` bukan sebagai kotak-kotak terpisah, tapi sebagai **penanda posisi** di sepanjang satu jalur. `switch` melompat ke penanda yang cocok, lalu berjalan terus. `break` adalah pintu keluarnya.

Perilaku ini namanya *fall-through*, dan lupa `break` adalah kesalahan klasik `switch`.

Tapi kadang fall-through justru **berguna**:

```php
<?php

$hari = 6;

switch ($hari) {
    case 6:
    case 7:
        echo "Akhir pekan\n";
        break;
    default:
        echo "Hari kerja\n";
}
```

`case 6` kosong, jadi eksekusi jatuh ke `case 7`. Ini cara rapi menyatakan "6 atau 7 diperlakukan sama".

Kalau kamu sengaja memakai fall-through, **wajib beri komentar**:

```php
case "admin":
    echo "Akses penuh\n";
    // fall-through disengaja: admin juga punya semua hak editor
case "editor":
    echo "Bisa edit konten\n";
    break;
```

Tanpa komentar itu, orang berikutnya yang membaca kodemu akan mengira itu bug dan "memperbaikinya" dengan menambah `break` — merusak logika yang sebenarnya benar. Orang berikutnya itu bisa jadi kamu sendiri, tiga bulan lagi.

### Masalah besar `switch`

Ingat aturan dari Modul 01, "selalu pakai `===`"? Sayangnya:

```php
<?php

$input = "0";

switch ($input) {
    case 0:
        echo "Angka nol\n";
        break;
    case "0":
        echo "String nol\n";
        break;
}
```

Hasilnya `Angka nol` — padahal `$input` jelas sebuah string.

**`switch` membandingkan dengan `==`, bukan `===`.** Kamu tidak bisa mengubahnya, dan semua jebakan `==` dari Modul 01 berlaku di sini.

Untungnya PHP 8 punya penggantinya.

---

## 4. `match` — versi modern yang lebih aman

```php
<?php

declare(strict_types=1);

$hari = 3;

$namaHari = match ($hari) {
    1 => "Senin",
    2 => "Selasa",
    3 => "Rabu",
    4 => "Kamis",
    5 => "Jumat",
    6, 7 => "Akhir pekan",
    default => "Tidak dikenal",
};

echo $namaHari . "\n";
```

Perhatikan bentuknya: lebih pendek, tidak ada `break`, dan hasilnya langsung **ditugaskan ke variabel**.

Empat perbedaan dari `switch`:

| | `switch` | `match` |
|---|---|---|
| Cara membandingkan | `==` (longgar, berbahaya) | **`===` (ketat)** |
| `break` | wajib, mudah lupa | tidak ada |
| Menghasilkan nilai | tidak | **ya** |
| Kalau tidak ada yang cocok | diam saja | **melempar error** |

Poin terakhir terdengar seperti kerugian, tapi justru sangat berguna:

```php
<?php

$status = "cancelled";

$label = match ($status) {
    "paid"    => "Lunas",
    "pending" => "Menunggu",
};
```

```
PHP Fatal error: Uncaught UnhandledMatchError: Unhandled match case 'cancelled'
```

Bandingkan dengan `switch`: kalau tidak ada `case` yang cocok dan tidak ada `default`, `switch` **diam saja** dan `$label` tidak pernah terisi. Bugnya baru muncul beberapa langkah kemudian, jauh dari penyebabnya.

`match` memberi tahumu **di tempat kejadian** bahwa ada kondisi yang belum kamu pikirkan. Itu error yang menolongmu.

### `match(true)` — untuk kondisi berupa rentang

`match` biasa hanya membandingkan kesamaan persis. Jadi bagaimana kalau kondisimu berupa rentang, seperti perhitungan grade tadi?

Ada trik yang awalnya terlihat aneh tapi sangat sering dipakai:

```php
<?php

declare(strict_types=1);

$nilai = 82;

$grade = match (true) {
    $nilai >= 90 => "A",
    $nilai >= 80 => "B",
    $nilai >= 70 => "C",
    $nilai >= 60 => "D",
    default      => "E",
};

echo "Grade: $grade\n";
```

Cara memahaminya: `match (true)` berarti "cari cabang pertama yang hasilnya `true`".

Setiap baris di kiri (`$nilai >= 90`) menghasilkan boolean. `match` mencari yang menghasilkan `true`, lalu mengambil nilai di kanannya.

Bentuk ini jauh lebih ringkas daripada `if/elseif` berantai, dan kamu akan sering menemuinya di kode Laravel.

**Tapi hati-hati:** `match(true)` juga memeriksa **berurutan dari atas**. Jebakan urutan yang sama persis berlaku di sini. Mengganti `if/elseif` dengan `match(true)` membuat kodemu lebih pendek, bukan lebih kebal terhadap kesalahan urutan.

### Kapan pakai yang mana

| Situasi | Pakai |
|---|---|
| Membandingkan satu nilai dengan daftar nilai tetap | `match` |
| Kondisi berupa rentang atau logika rumit | `match(true)` atau `if/elseif` |
| Tiap cabang perlu menjalankan banyak baris perintah | `if` atau `switch` |
| Kode lama yang sudah pakai `switch` dan jalan | biarkan saja |

Baris ketiga penting: `match` hanya bisa **menghasilkan satu nilai**. Kalau tiap cabang perlu mengerjakan lima hal (menulis log, mengirim email, menyimpan ke database), `match` bukan alatnya. Pakai `if`.

---

## 5. `for` — mengulang sejumlah kali

Sekarang kemampuan kedua: mengulang.

Misalnya kamu ingin mencetak angka 1 sampai 5. Tanpa perulangan:

```php
echo "1\n";
echo "2\n";
echo "3\n";
echo "4\n";
echo "5\n";
```

Bisa. Tapi bagaimana kalau sampai 1000? Atau kalau jumlahnya baru diketahui saat program berjalan?

```php
<?php

declare(strict_types=1);

for ($i = 1; $i <= 5; $i++) {
    echo "Perulangan ke-$i\n";
}
```

```
Perulangan ke-1
Perulangan ke-2
Perulangan ke-3
Perulangan ke-4
Perulangan ke-5
```

Lima baris kode diganti tiga, dan mengubah 5 menjadi 1000 cukup mengganti satu angka.

### Membedah `for`

Bagian dalam kurung terlihat padat. Sebenarnya itu tiga hal terpisah, dipisahkan titik koma:

```
for ( $i = 1 ;  $i <= 5 ;  $i++ )
      ┬────     ┬──────    ┬───
      │         │          └── apa yang terjadi setiap selesai satu putaran
      │         └── syarat untuk lanjut
      └── nilai awal
```

Urutan kerjanya:

1. `$i = 1` dijalankan **sekali saja**, di awal
2. Cek `$i <= 5`. Kalau benar → jalankan isi `{ }`. Kalau salah → loop berhenti
3. Setelah isi selesai, jalankan `$i++`
4. Kembali ke langkah 2

Mari kita telusuri satu per satu supaya benar-benar jelas:

| Langkah | `$i` | `$i <= 5`? | Yang terjadi |
|---|---|---|---|
| awal | 1 | benar | cetak "ke-1", lalu `$i` jadi 2 |
| | 2 | benar | cetak "ke-2", lalu `$i` jadi 3 |
| | 3 | benar | cetak "ke-3", lalu `$i` jadi 4 |
| | 4 | benar | cetak "ke-4", lalu `$i` jadi 5 |
| | 5 | benar | cetak "ke-5", lalu `$i` jadi 6 |
| | 6 | **salah** | loop berhenti |

Perhatikan: `$i` sempat bernilai 6, tapi isinya tidak pernah dijalankan untuk nilai itu — karena pengecekan terjadi **sebelum** isi.

**Kenapa namanya `$i`?** Kependekan dari *index* atau *iterator*. Ini kebiasaan lama yang dipakai di hampir semua bahasa. Untuk loop bersarang, lanjutannya `$j`, lalu `$k`. Untuk hal yang lebih bermakna, tetap pakai nama yang jelas.

### Variasi

```php
<?php

// Menghitung mundur
for ($i = 10; $i >= 1; $i--) {
    echo "$i ";
}
echo "\n";
// 10 9 8 7 6 5 4 3 2 1

// Melompat dua-dua
for ($i = 0; $i <= 10; $i += 2) {
    echo "$i ";
}
echo "\n";
// 0 2 4 6 8 10
```

Ketiga bagian `for` bebas kamu atur. Yang penting: **kondisinya harus bisa menjadi salah suatu saat**, kalau tidak loop-nya tidak akan pernah berhenti.

### Kesalahan yang akan kamu buat: kelebihan satu putaran

Ini kesalahan paling umum dalam pemrograman, sampai punya nama sendiri: *off-by-one error*.

```php
<?php

// Maksudnya 5 kali
for ($i = 0; $i <= 5; $i++) {
    echo "*";
}
echo "\n";
```

Hitung bintangnya. **Enam**, bukan lima.

Karena `$i` mengambil nilai 0, 1, 2, 3, 4, 5 — itu enam nilai. Kalau kamu mulai dari nol, `<= 5` berarti "sampai yang keenam".

Dua pola aman yang sebaiknya kamu hafal:

```php
for ($i = 0; $i < $n; $i++)    // mulai dari 0  → pakai <
for ($i = 1; $i <= $n; $i++)   // mulai dari 1  → pakai <=
```

Keduanya menghasilkan tepat `$n` putaran.

Pola pertama yang paling sering kamu pakai nanti, karena penomoran data di PHP dimulai dari 0 (kita bahas di Modul 03).

---

## 6. `while` — mengulang selama syarat masih terpenuhi

`for` cocok kalau kamu tahu jumlah putarannya. Tapi kadang kamu tidak tahu.

"Terus kurangi saldo Rp 30.000 per hari sampai habis — berapa hari?" Kamu tidak tahu jawabannya sebelum menghitung.

```php
<?php

declare(strict_types=1);

$saldo = 100000;
$hari  = 0;

while ($saldo > 0) {
    $saldo -= 30000;
    $hari++;
    echo "Hari $hari, sisa saldo: $saldo\n";
}

echo "Saldo habis dalam $hari hari\n";
```

```
Hari 1, sisa saldo: 70000
Hari 2, sisa saldo: 40000
Hari 3, sisa saldo: 10000
Hari 4, sisa saldo: -20000
Saldo habis dalam 4 hari
```

`while` jauh lebih sederhana dari `for` — hanya ada satu kondisi. Cara membacanya: *"selama saldo masih di atas nol, terus lakukan ini."*

### Program yang tidak mau berhenti

Sekarang bagian yang saya janjikan di awal. Ketik ini dan jalankan:

```php
<?php

$i = 1;

while ($i <= 5) {
    echo "$i\n";
}
```

Layarmu akan dipenuhi angka `1` yang tidak berhenti-berhenti.

**Tekan `Ctrl + C` sekarang untuk menghentikannya.**

Apa yang terjadi? `$i` tidak pernah berubah. Nilainya 1 terus, jadi `$i <= 5` selamanya benar, jadi loop tidak pernah punya alasan berhenti.

Ini namanya **infinite loop**. Setiap programmer pernah membuatnya, termasuk yang sudah bekerja bertahun-tahun.

Perbaikannya:

```php
<?php

$i = 1;

while ($i <= 5) {
    echo "$i\n";
    $i++;              // ← ini yang tadi hilang
}
```

**Dua penyebab infinite loop, hampir selalu:**

1. Lupa mengubah variabel yang dipakai di kondisi
2. Mengubahnya ke arah yang salah — misalnya `$i--` padahal kondisinya `$i <= 5`

> **Kebiasaan yang menyelamatkan:** setiap kali menulis `while`, langsung tanyakan pada dirimu sendiri — *"apa yang akan membuat kondisi ini akhirnya menjadi salah?"*
>
> Kalau kamu tidak bisa menjawabnya dengan yakin, loop-mu bermasalah.

Perhatikan juga bahwa contoh saldo tadi aman: `$saldo` pasti berkurang 30.000 setiap putaran, jadi cepat atau lambat akan sampai ke nol.

### `for` atau `while`?

| Situasi | Pakai |
|---|---|
| Jumlah putaran diketahui di awal | `for` |
| Jumlah putaran bergantung pada sesuatu yang berubah | `while` |

Kalau jumlahnya diketahui, **`for` lebih aman** — karena bagian `$i++` menjadi bagian dari strukturnya dan tidak bisa terlupa. Di `while`, kamu harus ingat sendiri.

---

## 7. `do-while` — jalan dulu, tanya belakangan

Ada satu variasi `while` yang mengecek kondisinya **setelah** menjalankan isinya:

```php
<?php

declare(strict_types=1);

$angka = 0;

do {
    echo "Ini pasti jalan minimal sekali\n";
    $angka++;
} while ($angka < 0);
```

Kondisi `$angka < 0` jelas salah dari awal. Tapi pesannya tetap tercetak sekali, karena pengecekan baru terjadi setelah isi dijalankan.

Kapan ini berguna? Saat kamu **harus** melakukan sesuatu dulu sebelum bisa memeriksanya. Contoh paling jelas: meminta input sampai valid.

```php
<?php

declare(strict_types=1);

do {
    echo "Masukkan angka 1-10: ";
    $angka = (int) trim(fgets(STDIN));

    if ($angka < 1 || $angka > 10) {
        echo "Angka tidak valid, coba lagi.\n";
    }
} while ($angka < 1 || $angka > 10);

echo "Kamu memasukkan: $angka\n";
```

Kamu tidak bisa memeriksa `$angka` sebelum user mengetiknya. Jadi: minta dulu, periksa belakangan, ulangi kalau salah.

Selain kasus seperti ini, `do-while` jarang dipakai. Kenali bentuknya, tapi jangan cari-cari alasan untuk memakainya.

---

## 8. `break` dan `continue` — keluar dan melompat

Dua perintah untuk mengendalikan loop dari dalam.

**`break` — hentikan loop sepenuhnya:**

```php
<?php

for ($i = 1; $i <= 10; $i++) {
    if ($i === 5) {
        break;
    }
    echo "$i ";
}
echo "\n";
// 1 2 3 4
```

Saat `$i` mencapai 5, loop langsung berhenti. Angka 5 sampai 10 tidak pernah tercetak.

**`continue` — lewati putaran ini saja:**

```php
<?php

for ($i = 1; $i <= 10; $i++) {
    if ($i % 2 !== 0) {
        continue;
    }
    echo "$i ";
}
echo "\n";
// 2 4 6 8 10
```

Kalau `$i` ganjil, `continue` melompati sisa blok dan langsung lanjut ke putaran berikutnya. Jadi hanya yang genap yang tercetak.

**Bedanya dalam satu kalimat:**

- `break` = "sudahi loop ini"
- `continue` = "lewati putaran ini, lanjut ke berikutnya"

Analoginya seperti sedang antre memeriksa sekumpulan barang. `continue` artinya "yang ini lewat, ambil berikutnya". `break` artinya "sudah cukup, tutup tokonya".

### Kapan `break` benar-benar berguna

Saat kamu **mencari** sesuatu. Begitu ketemu, tidak ada gunanya melanjutkan:

```php
<?php

$target = 7;
$ketemu = false;

for ($i = 1; $i <= 100; $i++) {
    if ($i === $target) {
        $ketemu = true;
        break;              // untuk apa memeriksa 93 angka sisanya?
    }
}

var_dump($ketemu);
```

Untuk 100 angka bedanya tidak terasa. Tapi kalau kamu mencari satu data di antara sejuta, `break` adalah perbedaan antara instan dan lambat.

---

## 9. Loop di dalam loop

Loop bisa dimasukkan ke dalam loop lain. Ini terdengar rumit, tapi polanya sederhana kalau kamu memahaminya dengan benar.

```php
<?php

declare(strict_types=1);

for ($i = 1; $i <= 3; $i++) {
    for ($j = 1; $j <= 3; $j++) {
        echo "$i x $j = " . ($i * $j) . "\t";
    }
    echo "\n";
}
```

```
1 x 1 = 1	1 x 2 = 2	1 x 3 = 3
2 x 1 = 2	2 x 2 = 4	2 x 3 = 6
3 x 1 = 3	3 x 2 = 6	3 x 3 = 9
```

(`\t` adalah karakter tab, berguna untuk merapikan kolom.)

**Cara memahaminya:** loop dalam menyelesaikan **seluruh** putarannya untuk **setiap satu** putaran loop luar.

Seperti jarum jam. Untuk setiap satu putaran jarum jam, jarum menit berputar penuh 60 kali. Jarum jam adalah loop luar, jarum menit loop dalam.

Jadi di contoh di atas: loop luar jalan 3 kali, dan setiap kali itu loop dalam jalan 3 kali. Total 9 kali.

Bandingkan dengan ini, yang sering tertukar:

```php
for ($i = 1; $i <= 3; $i++) {
    echo "$i ";
}
for ($j = 1; $j <= 3; $j++) {
    echo "$j ";
}
```

Ini **dua loop terpisah**, totalnya 3 + 3 = 6 putaran. Bukan 9. Loop bersarang mengalikan, loop berurutan menjumlahkan.

Perhatikan juga letak `echo "\n"` di contoh tabel: ia berada di dalam loop luar tapi di luar loop dalam. Artinya "setelah selesai satu baris penuh, pindah baris". Kalau ditaruh di dalam loop dalam, setiap angka akan pindah baris sendiri.

### `break` di loop bersarang

```php
<?php

for ($i = 1; $i <= 3; $i++) {
    for ($j = 1; $j <= 3; $j++) {
        if ($j === 2) {
            break;
        }
        echo "$i-$j ";
    }
}
echo "\n";
// 1-1 2-1 3-1
```

`break` hanya keluar dari loop **terdekat** — yaitu loop dalam. Loop luar tetap berjalan tiga kali.

Kalau kamu benar-benar ingin keluar dari dua tingkat sekaligus, ada `break 2;`. Tapi jarang dipakai, dan biasanya menandakan kodemu lebih baik dipecah menjadi fungsi terpisah (Modul 03).

### Satu peringatan penting untuk nanti

Loop bersarang **mengalikan** jumlah pekerjaan. Loop 1.000 × 1.000 = satu juta putaran.

Untuk perhitungan biasa, satu juta putaran masih cepat — komputer sanggup. Tapi kalau di dalam loop itu ada permintaan ke database, kamu baru saja membuat **satu juta permintaan database**, dan aplikasimu akan mati.

Masalah ini sangat umum sampai punya nama: **N+1 problem**. Ini masalah performa nomor satu di aplikasi Laravel buatan pemula, dan sering ditanyakan saat interview.

Kamu belum belajar database, jadi belum bisa membuat kesalahan ini. Saya menyebutkannya sekarang supaya nanti di Modul 09, saat kita membahas solusinya, kamu sudah punya gambarannya.

**Aturan sederhana yang sudah bisa kamu pegang sekarang: hati-hati menaruh operasi berat di dalam loop.**

---

## 10. Bentuk penulisan lain untuk halaman web

Ada satu bentuk penulisan yang belum kamu butuhkan sekarang, tapi akan sering kamu lihat mulai Modul 06:

```php
<?php if ($sudahLogin): ?>
    <p>Halo, <?= $nama ?></p>
<?php else: ?>
    <p>Silakan login</p>
<?php endif; ?>
```

Kurung kurawal diganti titik dua (`:`), dan penutupnya ditulis eksplisit: `endif`, `endforeach`, `endwhile`, `endfor`.

Kenapa ada bentuk ini? Bayangkan file HTML sepanjang 200 baris dengan PHP diselipkan di sana-sini. Kalau `{` dan `}` berjauhan puluhan baris, sangat sulit tahu kurung mana menutup blok mana. `endif` langsung memberi tahu blok apa yang sedang ditutup.

`<?= $nama ?>` adalah singkatan dari `<?php echo $nama; ?>`.

**Untuk sekarang, tetap pakai kurung kurawal.** Bentuk ini hanya dipakai di file yang mencampur HTML dan PHP. Untuk file logika murni seperti latihanmu, kurawal lebih tepat.

---

## 11. Rangkuman

| Sintaks | Untuk apa |
|---|---|
| `if / elseif / else` | Memilih satu dari beberapa jalur |
| Guard clause | Menghindari kode bersarang dalam |
| `switch` | Membandingkan satu nilai dengan daftar (awas: pakai `==`) |
| `match` | Versi aman `switch` — pakai `===`, langsung menghasilkan nilai |
| `match (true)` | Untuk kondisi berupa rentang |
| `for` | Mengulang sejumlah kali yang diketahui |
| `while` | Mengulang selama syarat terpenuhi |
| `do-while` | Harus jalan minimal sekali (validasi input) |
| `break` | Keluar dari loop |
| `continue` | Lewati satu putaran |
| `Ctrl + C` | Menghentikan program yang macet |

---

## 12. Kesalahan yang paling sering terjadi

| Gejala | Kemungkinan penyebab |
|---|---|
| Semua nilai dapat grade yang sama | Urutan `elseif` dari longgar ke ketat — balik urutannya |
| `switch` mencetak dua pesan | Lupa `break` |
| Baris di bawah `if` selalu jalan | `if` tanpa `{ }` |
| Program tidak berhenti | Lupa mengubah variabel kondisi. Tekan `Ctrl + C` |
| Loop jalan kelebihan satu kali | Mulai dari 0 tapi pakai `<=`. Ganti ke `<` |
| Kondisi selalu benar padahal tidak | Kamu menulis `=` (mengisi), bukan `===` (membandingkan) |
| Semua angka tercetak di baris sendiri | `echo "\n"` salah tempat di loop bersarang |

Yang keenam layak dilihat langsung, karena tidak menghasilkan error apa pun:

```php
<?php

$umur = 10;

if ($umur = 17) {
    echo "Dewasa\n";
}

echo $umur;
```

```
Dewasa
17
```

`$umur = 17` **mengisi** `$umur` dengan 17. Hasil pengisian itu adalah 17, dan 17 dianggap `true` — jadi blok selalu jalan. Lebih buruk lagi, nilai `$umur` ikut berubah.

Cara menghindarinya: **baca kondisimu keras-keras.** Kalau yang kamu maksud "kalau umur **sama dengan** 17", maka itu `===`. Kalau kamu membaca "umur **diisi** 17", ada yang salah.

Extension Intelephense di VS Code juga akan menandai baris seperti ini. Kalau kamu tidak melihat tanda peringatan, periksa apakah extension-nya sudah aktif.

---

## Langkah berikutnya

Buka `SOAL.md`.

Soal modul ini lebih menantang daripada Modul 01. Beberapa di antaranya adalah soal tes teknis nyata — terutama **FizzBuzz** (soal B3), yang dipakai banyak perusahaan sebagai penyaring awal pelamar.

Kerjakan FizzBuzz sampai kamu bisa menulisnya dari nol tanpa mencontek. Bukan karena sulit, tapi karena itu standar minimum yang diharapkan, dan sebagian besar pelamar ternyata tidak bisa.

Kalau mentok lebih dari 30 menit di satu soal, tanya saya. Soal B2 (menu ATM) dan B5 (bilangan prima) biasanya yang paling memakan waktu.
