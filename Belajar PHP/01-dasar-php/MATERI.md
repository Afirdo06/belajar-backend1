# Modul 01 — Dasar PHP

**Estimasi:** 12 jam (2 hari)
**Prasyarat:** Modul 00 selesai

---

## Sebelum kita mulai

Saya akan menjelaskan ini seperti menjelaskan ke teman yang baru pertama kali membuka editor kode. Tidak ada yang saya anggap "kamu pasti sudah tahu".

Tiga hal supaya modul ini berhasil:

**Buka dua jendela.** Materi ini di satu sisi layar, VS Code di sisi lain. Setiap kali ada contoh kode, ketik ulang dan jalankan. Membaca kode itu seperti membaca resep masakan — kamu bisa paham tulisannya, tapi tanganmu belum bisa masak.

**Pelan itu wajar.** Modul ini butuh dua hari penuh. Kalau satu bagian terasa lambat, itu bukan tanda kamu lambat — itu memang bagian yang perlu waktu.

**Error itu normal.** Kamu akan sering melihat tulisan merah. Itu bukan tanda kamu gagal. Programmer berpengalaman melihat error puluhan kali sehari; bedanya mereka sudah terbiasa membacanya. Di akhir modul ini kamu akan mulai terbiasa juga.

Setelah modul ini kamu akan bisa: membuat variabel, tahu tipe datanya, memakai operator, menjelaskan beda `==` dan `===` (pertanyaan interview klasik), dan membaca pesan error tanpa panik.

---

## 1. Apa sebenarnya yang kamu lakukan saat "memprogram"?

Sebelum menyentuh sintaks, saya ingin kamu punya gambaran yang benar tentang apa yang sedang terjadi.

Komputer tidak pintar. Komputer sangat cepat, tapi tidak bisa menebak maksudmu sama sekali. Kalau kamu bilang "hitung totalnya", komputer tidak tahu total apa, dari mana, dan mau diapakan.

**Memprogram adalah menulis instruksi yang begitu detail sampai tidak ada yang perlu ditebak.**

Bayangkan kamu menuliskan cara membuat kopi untuk seseorang yang belum pernah melihat kopi seumur hidupnya:

1. Ambil gelas
2. Masukkan 2 sendok bubuk kopi
3. Tuang air panas sampai gelas terisi 80%
4. Aduk 10 kali
5. Sajikan

Kamu tidak boleh menulis "buatkan kopi" saja. Terlalu banyak yang harus ditebak. Program juga begitu — bedanya yang membaca instruksimu adalah PHP, dan PHP jauh lebih tidak fleksibel daripada manusia.

Kabar baiknya: karena komputer tidak menebak, ia juga **selalu konsisten**. Kalau kode berjalan benar hari ini, besok akan benar juga. Kalau salah, ada alasan pastinya — bukan karena "komputernya sedang aneh". Setiap bug punya penyebab yang bisa ditemukan.

---

## 2. File PHP pertama, dibedah kata per kata

Buat file baru di folder `latihan/`, beri nama `01-halo.php`. Ketik ini:

```php
<?php

echo "Halo, saya sedang belajar PHP\n";
```

Simpan. Lalu di PowerShell:

```bash
cd "C:\path\ke\belajar-backend\Belajar PHP\01-dasar-php\latihan"
```

```bash
php 01-halo.php
```

Kamu akan melihat:

```
Halo, saya sedang belajar PHP
```

Tiga baris kode, dan tiap bagiannya punya alasan. Mari kita bedah.

### `<?php` — "mulai dari sini, ini kode"

PHP dirancang bisa dicampur dengan HTML. Jadi PHP perlu tahu: bagian mana dari file ini yang instruksi, dan bagian mana yang sekadar teks biasa?

`<?php` adalah tandanya. Artinya: "mulai dari sini, baca semuanya sebagai perintah."

Karena itu file PHP **selalu** diawali `<?php`. Tanpa itu, PHP menganggap seluruh isi filemu adalah teks biasa dan hanya akan mencetaknya apa adanya.

Coba buktikan. Hapus baris `<?php`, lalu jalankan lagi:

```
echo "Halo, saya sedang belajar PHP\n";
```

PHP mencetak perintahmu sebagai teks, bukan menjalankannya. Sekarang kembalikan `<?php`-nya.

**Mungkin kamu bertanya: kalau ada pembuka, mana penutupnya?**

Penutupnya `?>`, tapi **kita tidak akan memakainya**. Kalau seluruh isi file adalah kode PHP, penutup tidak diperlukan — PHP otomatis berhenti di akhir file.

Alasan kita menghindarinya: kalau ada satu spasi atau baris kosong tak sengaja setelah `?>`, spasi itu ikut terkirim ke browser dan bisa merusak halaman dengan cara yang sangat sulit dilacak. Programmer PHP sudah lama sepakat: **file yang isinya 100% PHP tidak ditutup dengan `?>`.** Ikuti kebiasaan ini dari awal.

### `echo` — cara program berbicara

`echo` artinya "tampilkan ini ke layar". Ini cara programmu berkomunikasi denganmu.

Nanti kamu akan punya cara lain untuk mengeluarkan data (menulis ke file, mengirim ke browser, menyimpan ke database), tapi `echo` adalah yang paling dasar dan akan kamu pakai terus.

### `"Halo, saya sedang belajar PHP\n"` — teks di dalam kutip

Tanda kutip memberi tahu PHP: "yang di dalam ini teks, bukan perintah."

Kalau kamu menulis `echo Halo;` tanpa kutip, PHP mengira `Halo` adalah nama sesuatu yang harus dia cari — dan karena tidak ketemu, dia protes.

Coba sendiri: hapus kutipnya, jalankan, lihat errornya, lalu kembalikan.

### `\n` — pindah baris

Ini terlihat seperti dua karakter (garis miring dan huruf n), tapi bagi PHP ini **satu** karakter khusus yang artinya "pindah ke baris baru".

Kenapa tidak menekan Enter saja di dalam kutip? Karena Enter di dalam kode akan membuat PHP bingung — dia mengira perintahmu belum selesai. `\n` adalah cara menuliskan "baris baru" tanpa benar-benar menekan Enter.

Coba rasakan bedanya:

```php
<?php

echo "Satu";
echo "Dua";
echo "Tiga";
```

Hasilnya:

```
SatuDuaTiga
```

Menempel semua. Sekarang tambahkan `\n`:

```php
<?php

echo "Satu\n";
echo "Dua\n";
echo "Tiga\n";
```

```
Satu
Dua
Tiga
```

Nanti kamu akan sering lupa `\n` dan bingung kenapa output berantakan. Sekarang kamu tahu penyebabnya.

### `;` — titik di akhir kalimat

Setiap perintah diakhiri titik koma. Fungsinya sama seperti titik di akhir kalimat: menandai "perintah ini sudah selesai, yang berikutnya perintah baru".

**Ini akan jadi kesalahan yang paling sering kamu buat.** Bukan karena sulit, tapi karena mudah lupa. Mari kita lihat langsung supaya kamu mengenali gejalanya.

Hapus titik koma di baris `echo "Satu"`, lalu jalankan:

```
PHP Parse error: syntax error, unexpected token "echo" in 01-halo.php on line 5
```

Baca baik-baik: PHP bilang **baris 5**. Padahal kesalahannya di **baris 4**.

Kenapa? Bayangkan kamu membaca kalimat: *"Saya pergi ke pasar Saya membeli ikan"*. Kamu baru sadar ada titik yang hilang **setelah** membaca kata "Saya" yang kedua. Sebelum itu, kalimatnya masih mungkin berlanjut.

PHP juga begitu. Dia membaca `echo "Satu"` dan berpikir "oke, mungkin masih ada lanjutannya". Lalu dia menemukan `echo` lagi — dan itu tidak masuk akal di tengah perintah. Di titik itulah dia protes.

> **Simpan ini baik-baik:** kalau error bilang "unexpected", periksa baris **sebelum** yang disebutkan.
>
> Aturan sederhana ini akan menghemat waktumu berjam-jam sepanjang 8 minggu ke depan.

---

## 3. Kutip satu dan kutip dua — kelihatannya sama, ternyata beda

PHP menerima dua jenis kutip. Sekilas sama saja:

```php
<?php

echo "Halo\n";
echo 'Halo';
echo "\n";
```

Keduanya mencetak `Halo`. Tapi ada perbedaan yang akan sering menggigitmu:

```php
<?php

echo "Baris satu\nBaris dua\n";
```

```
Baris satu
Baris dua
```

Sekarang ganti jadi kutip satu:

```php
<?php

echo 'Baris satu\nBaris dua';
```

```
Baris satu\nBaris dua
```

`\n` tercetak apa adanya, tidak menjadi baris baru.

**Aturannya:**

- **Kutip dua (`"`)** = "tolong proses isinya". `\n` diubah jadi baris baru, dan (nanti kita lihat) variabel diganti dengan isinya.
- **Kutip satu (`'`)** = "tampilkan persis seperti yang saya tulis". Tidak ada yang diproses.

Untuk sekarang, **pakai kutip dua sebagai kebiasaan**. Nanti setelah kita bahas variabel, kamu akan mengerti kapan kutip satu justru lebih tepat.

---

## 4. Komentar — catatan untuk manusia

Komentar adalah tulisan di dalam kode yang **diabaikan** PHP sepenuhnya. Gunanya untuk manusia yang membaca kodemu — termasuk kamu sendiri tiga bulan lagi, yang sudah lupa kenapa menulis begitu.

```php
<?php

// Ini komentar satu baris

/*
   Ini komentar
   beberapa baris
*/

echo "Kode ini jalan\n";
// echo "Kode ini TIDAK jalan, karena dikomentari\n";
```

Baris terakhir tidak akan tercetak. Ini trik yang berguna: kalau kamu ingin menonaktifkan sebagian kode sementara tanpa menghapusnya, beri `//` di depannya.

**Menulis komentar yang berguna:**

Komentar yang mengulang apa yang sudah jelas dari kodenya justru mengganggu:

```php
$total = $total + 1;  // tambah 1 ke total
```

Komentar itu tidak memberi informasi baru. Yang berguna adalah menjelaskan **kenapa**:

```php
$total = $total + 1;  // hitung juga pemesan tamu yang tidak punya akun
```

Kode menjelaskan *apa* yang terjadi. Komentar menjelaskan *kenapa* itu perlu terjadi.

---

## 5. Variabel — memberi nama pada sesuatu

Sekarang bagian yang membuat program mulai berguna.

Sejauh ini programmu hanya mencetak teks yang sudah kamu tulis sendiri. Tidak ada gunanya — kamu sudah tahu isinya. Program menjadi berguna ketika ia bisa **menyimpan** sesuatu, lalu mengolahnya.

Itu tugas variabel.

### Cara berpikir tentang variabel

Bayangkan sebuah kotak yang bisa kamu tempeli label. Kamu tulis "nama" di labelnya, lalu kamu masukkan tulisan "Afird" ke dalamnya. Kapan pun kamu butuh, kamu tinggal sebut labelnya.

```php
<?php

$nama = "Afird";

echo $nama;
echo "\n";
```

```
Afird
```

Tiga bagian:

- `$nama` — label kotaknya. Di PHP, nama variabel **selalu** diawali `$`.
- `=` — perintah "masukkan ke dalam".
- `"Afird"` — isi yang dimasukkan.

**Perhatikan `=` baik-baik.** Ini bukan "sama dengan" seperti di pelajaran matematika. Ini artinya "isi kotak kiri dengan nilai di kanan". Arahnya dari kanan ke kiri.

Bedanya terasa di kode seperti ini:

```php
<?php

$angka = 5;
$angka = $angka + 1;

echo $angka;   // 6
```

Di matematika, `angka = angka + 1` mustahil. Di pemrograman ini normal, dan cara membacanya: *"ambil isi kotak `angka`, tambah 1, lalu masukkan hasilnya kembali ke kotak `angka`."*

Isi kotak berubah dari 5 menjadi 6. Itulah kenapa namanya **vari**abel — isinya bisa **ber-vari-asi**.

### Aturan penamaan

Ada beberapa aturan yang wajib, dan satu kebiasaan yang sangat disarankan.

**Wajib:**

| Aturan | Benar | Salah |
|---|---|---|
| Diawali `$` | `$nama` | `nama` |
| Karakter pertama huruf atau `_` | `$nama`, `$_temp` | `$1nama` |
| Tanpa spasi dan tanda hubung | `$nama_lengkap` | `$nama lengkap`, `$nama-lengkap` |

**Dan satu yang sering menjebak: huruf besar-kecil dianggap berbeda.**

```php
<?php

$nama = "Afird";
echo $Nama;
```

```
PHP Warning: Undefined variable $Nama
```

Bagi PHP, `$nama` dan `$Nama` adalah dua kotak yang sama sekali berbeda. Kotak `$Nama` tidak pernah kamu buat, jadi PHP bingung.

Ini penyebab bug yang sangat sering terjadi dan sangat menyebalkan, karena mata kita cenderung membaca `$hargaBarang` dan `$hargabarang` sebagai hal yang sama. Komputer tidak.

**Kebiasaan yang disarankan: pakai nama yang bermakna.**

Bandingkan dua kode ini. Keduanya bekerja identik:

```php
// Versi A
$a = 50000;
$b = 3;
$c = $a * $b;
```

```php
// Versi B
$hargaSatuan = 50000;
$jumlahBeli  = 3;
$totalHarga  = $hargaSatuan * $jumlahBeli;
```

Versi A lebih cepat diketik. Tapi coba bayangkan membuka file ini bulan depan, dengan 200 baris kode lain di sekitarnya. Versi A jadi teka-teki. Versi B masih terbaca.

Ini bukan soal kerapian. Sebagian besar waktu programmer dihabiskan untuk **membaca** kode, bukan menulisnya. Dan saat interview, penamaan variabel adalah hal pertama yang dilihat pewawancara dari kodemu — karena itu menunjukkan apakah kamu terbiasa bekerja dengan orang lain.

**Format yang lazim di PHP: camelCase** — kata pertama huruf kecil, kata berikutnya diawali huruf besar. `$namaLengkap`, `$totalHarga`, `$jumlahItem`.

### Menggabung variabel dengan teks

Ini akan kamu pakai terus-menerus, jadi mari pelan-pelan.

Misalnya kamu punya:

```php
<?php

$nama = "Afird";
$umur = 20;
```

Dan kamu ingin mencetak: `Halo Afird, umurmu 20 tahun`.

**Cara 1 — tulis variabelnya langsung di dalam kutip dua:**

```php
echo "Halo $nama, umurmu $umur tahun\n";
```

Inilah gunanya kutip dua. PHP melihat `$nama` di dalam teks, lalu **menggantinya** dengan isi kotaknya. Cara ini disebut *interpolasi*, dan ini yang paling sering dipakai karena paling mudah dibaca.

Kalau kamu memakai kutip satu:

```php
echo 'Halo $nama';   // Halo $nama
```

Tercetak apa adanya. **Sekarang kamu tahu kapan kutip dua penting.**

**Cara 2 — sambung dengan titik:**

```php
echo "Halo " . $nama . ", umurmu " . $umur . " tahun\n";
```

Titik (`.`) di PHP artinya "sambung teks ini dengan teks itu". Namanya *konkatenasi*.

Cara ini lebih ribet untuk kasus sederhana, tapi wajib kamu kenali karena banyak kode yang memakainya — terutama saat menyambung hasil sebuah perhitungan atau fungsi.

**Cara 3 — pakai kurung kurawal saat ada karakter menempel:**

Ada satu situasi di mana cara 1 gagal. Perhatikan:

```php
<?php

$nama = "Afird";
echo "Halo $namanesia\n";
```

```
PHP Warning: Undefined variable $namanesia
```

Kamu bermaksud "Afird" + "nesia", tapi PHP membaca `$namanesia` sebagai satu nama variabel. PHP tidak tahu di mana nama variabelmu berakhir.

Solusinya: beri kurung kurawal untuk menandai batasnya.

```php
echo "Halo {$nama}nesia\n";   // Afirdnesia
```

**Kapan pakai yang mana:**

| Situasi | Pakai |
|---|---|
| Teks biasa berisi variabel | Kutip dua, cara 1 |
| Ada karakter langsung menempel setelah variabel | Kurung kurawal, cara 3 |
| Menyambung hasil perhitungan atau fungsi | Titik, cara 2 |
| Teks tanpa variabel sama sekali | Kutip satu |

### Menyalin isi variabel

Satu hal yang perlu kamu pahami sekarang, karena akan penting nanti:

```php
<?php

$a = 10;
$b = $a;    // isi kotak $a disalin ke kotak $b
$a = 99;    // kotak $a diganti isinya

echo $b;    // 10
```

`$b` tetap 10. Saat kamu menulis `$b = $a`, PHP **menyalin** isinya — bukan menghubungkan kedua kotak. Setelah itu keduanya hidup sendiri-sendiri.

Ini terasa jelas sekarang. Saya menyebutkannya karena di Modul 05 nanti ada jenis data yang aturannya **berbeda**, dan perbedaan itu jadi sumber kebingungan yang cukup terkenal. Ingat halaman ini nanti.

---

## 6. Tipe data — tidak semua isi kotak itu sama

Sampai sini kita memasukkan teks dan angka ke dalam variabel. Bagi PHP, keduanya adalah hal yang berbeda jenisnya — dan perbedaan itu penting.

Kenapa penting? Karena yang bisa kamu lakukan pada teks berbeda dengan yang bisa kamu lakukan pada angka. `5 + 3` masuk akal. `"halo" + "dunia"` tidak.

PHP punya beberapa tipe data. Kita bahas yang paling sering dipakai.

### Alat bantu: `var_dump`

Sebelum membahas tipe, kamu butuh alat untuk **melihat** tipe. Perhatikan masalah ini:

```php
<?php

$a = 5;
$b = "5";

echo $a;   // 5
echo "\n";
echo $b;   // 5
```

Keduanya mencetak `5`. Terlihat sama persis. Padahal yang satu angka, yang satu teks.

Di sinilah `var_dump` masuk:

```php
<?php

$a = 5;
$b = "5";

var_dump($a);   // int(5)
var_dump($b);   // string(1) "5"
```

Sekarang bedanya terlihat. `int` artinya bilangan bulat. `string` artinya teks, dan angka `1` menunjukkan panjangnya satu karakter.

> **`var_dump` adalah alat paling penting yang kamu pelajari hari ini.**
>
> Setiap kali kode berperilaku aneh dan kamu tidak tahu kenapa, langkah pertama selalu sama: `var_dump` variabel yang mencurigakan. Sembilan dari sepuluh kali, kamu akan langsung melihat masalahnya.
>
> Programmer berpengalaman melakukan ini secara refleks. Mulai biasakan sekarang.

### `string` — teks

```php
<?php

$a = "Halo";
$b = '';           // string kosong — tetap sebuah string, hanya isinya nol karakter

var_dump($a);      // string(4) "Halo"
var_dump($b);      // string(0) ""
```

Apa pun yang ditulis di antara kutip adalah string — termasuk `"123"`. Angka yang ditulis dalam kutip bukan angka, tapi teks yang kebetulan berbentuk angka.

Ini bukan detail sepele. **Semua data yang masuk dari form web dan dari keyboard selalu berupa string**, bahkan ketika user mengetik angka. Kamu akan sering perlu mengubahnya menjadi angka sungguhan — kita bahas caranya nanti di bagian 9.

### `int` — bilangan bulat

```php
<?php

$a = 42;
$b = -17;
$c = 1_000_000;    // garis bawah boleh dipakai sebagai pemisah ribuan

var_dump($c);      // int(1000000)
```

Garis bawah itu hanya bantuan untuk mata manusia. PHP mengabaikannya. `1_000_000` dan `1000000` sama persis, tapi yang pertama jauh lebih mudah dibaca — coba hitung nolnya di versi kedua.

### `float` — bilangan berkoma

```php
<?php

$a = 3.14;
var_dump($a);      // float(3.14)
```

Perhatikan: **titik**, bukan koma. `3.14`, bukan `3,14`. Ini konvensi pemrograman internasional, terlepas dari kebiasaan penulisan angka di Indonesia.

Sekarang bagian yang mengejutkan. Coba jalankan ini:

```php
<?php

var_dump(0.1 + 0.2 == 0.3);
var_dump(0.1 + 0.2);
```

```
bool(false)
float(0.30000000000000004)
```

**Ini bukan salah ketik saya, dan bukan bug PHP.**

Penjelasannya: komputer menyimpan angka dalam basis 2 (hanya 0 dan 1). Sebagian pecahan tidak bisa dinyatakan persis dalam basis 2.

Kamu sebenarnya sudah kenal masalah ini. Coba tulis 1/3 dalam desimal: 0.3333... tidak pernah selesai. Kamu harus memotongnya di suatu titik, dan hasilnya tidak lagi persis 1/3.

Komputer mengalami hal yang sama dengan 0.1, hanya di basis yang berbeda. Ia menyimpan sesuatu yang *sangat dekat* dengan 0.1, tapi tidak persis. Saat dijumlahkan, selisih kecil itu muncul ke permukaan.

Ini terjadi di **semua** bahasa pemrograman — Python, JavaScript, Java, Go. Bukan kelemahan PHP.

> **Konsekuensi praktis yang wajib kamu ingat: jangan pernah menyimpan uang sebagai `float`.**
>
> Untuk Rupiah, simpan sebagai `int` — rupiah praktis tidak punya pecahan, jadi ini mudah.
>
> Untuk mata uang bersen, simpan dalam satuan sen: `1050` untuk $10.50.
>
> Kenapa ini serius? Karena selisih 0.00000000000004 per transaksi terdengar tidak berarti — sampai kamu punya sepuluh ribu transaksi dan laporan keuanganmu tidak balance, lalu kamu menghabiskan tiga hari mencari ke mana uangnya pergi.

### `bool` — hanya benar atau salah

```php
<?php

$sudahLogin = true;
$sudahBayar = false;

var_dump($sudahLogin);   // bool(true)
```

Tipe ini hanya punya dua kemungkinan nilai. Kelihatannya terlalu sederhana untuk berguna, tapi justru inilah yang membuat program bisa mengambil keputusan — dan itu seluruh isi Modul 02.

**Satu jebakan yang harus kamu tahu sekarang:**

```php
<?php

$sudahLogin = true;
$sudahBayar = false;

echo $sudahLogin;   // 1
echo $sudahBayar;   // (tidak mencetak apa-apa)
```

`echo true` mencetak `1`. `echo false` mencetak **string kosong** — layarmu terlihat seperti tidak terjadi apa-apa.

Ini membingungkan saat kamu sedang mencari bug: kamu `echo` sebuah variabel, tidak muncul apa-apa, lalu kamu mengira variabelnya kosong. Padahal isinya `false`.

**Karena itu: untuk memeriksa boolean, selalu `var_dump`, jangan `echo`.**

### `null` — kotaknya ada, tapi sengaja kosong

```php
<?php

$tanggalLahir = null;
var_dump($tanggalLahir);   // NULL
```

`null` artinya "belum ada nilainya". Ini berbeda dari `0` dan berbeda dari `""`, dan perbedaannya penting.

Bayangkan formulir pendaftaran:

- **`null`** — user belum mengisi kolom tanggal lahir sama sekali. Kita tidak tahu tanggal lahirnya.
- **`""`** — user mengirim kolom itu dalam keadaan kosong.
- **`0`** — kalau ini kolom "jumlah anak", `0` adalah jawaban yang **valid dan informatif**: user punya nol anak.

Contoh yang lebih tajam, dari database:

- `stok = 0` → barangnya habis. Kita tahu persis kondisinya.
- `stok = null` → stoknya belum pernah dicatat. Kita tidak tahu apa-apa.

Dua kondisi bisnis yang sangat berbeda. Kalau kamu memperlakukan `null` sama dengan `0`, kamu akan bilang "stok habis" untuk barang yang sebenarnya belum pernah dihitung.

### Melihat tipe sebuah variabel

```php
<?php

$x = "123";

var_dump(gettype($x));     // string(6) "string"
var_dump(is_string($x));   // bool(true)
var_dump(is_int($x));      // bool(false)
var_dump(is_numeric($x));  // bool(true)
```

Tiga baris terakhir adalah pertanyaan ya/tidak: "apakah ini string?", "apakah ini int?", "apakah isinya berupa angka?"

`is_numeric()` menarik: `"123"` bukan `int`, tapi isinya angka yang valid. Fungsi ini akan sangat berguna saat memvalidasi input user — karena, seperti tadi, semua input dari form datang sebagai string.

**Satu keanehan yang perlu kamu tahu supaya tidak bingung nanti:**

```php
var_dump(gettype(3.14));   // string(6) "double"
```

`gettype()` menyebut float sebagai `"double"`. Ini peninggalan sejarah PHP yang tidak pernah dirapikan. Jadi kalau kamu menulis `if (gettype($x) === "float")`, kodenya tidak akan pernah jalan.

Karena itu **lebih aman memakai `is_float()`** daripada membandingkan hasil `gettype()`.

---

## 7. Konstanta — nilai yang tidak boleh berubah

Kadang kamu punya nilai yang seharusnya tidak pernah berubah selama program berjalan: nama aplikasi, versi, batas maksimal upload.

```php
<?php

define("NAMA_APP", "Jasaq");
const VERSI = "1.0.0";

echo NAMA_APP;   // Jasaq
echo "\n";
echo VERSI;      // 1.0.0
```

Dua hal yang berbeda dari variabel:

1. **Tidak pakai `$`.** Ditulis polos: `NAMA_APP`, bukan `$NAMA_APP`.
2. **Ditulis HURUF BESAR SEMUA.** Ini kesepakatan antar programmer, bukan aturan PHP. Gunanya: saat membaca kode, kamu langsung tahu "ini konstanta, nilainya tidak akan berubah di mana pun".

Kalau kamu coba mengubahnya, PHP menolak.

PHP juga punya konstanta bawaan yang berguna:

```php
<?php

echo PHP_VERSION;   // 8.3.30
echo "\n";
echo PHP_INT_MAX;   // 9223372036854775807 — angka bulat terbesar yang bisa ditampung
```

---

## 8. Operator — cara mengolah nilai

Operator adalah simbol yang melakukan sesuatu terhadap nilai. Kamu sudah bertemu dua: `=` (mengisi) dan `.` (menyambung teks).

### Aritmatika

```php
<?php

$a = 10;
$b = 3;

echo $a + $b;    // 13
echo "\n";
echo $a - $b;    // 7
echo "\n";
echo $a * $b;    // 30
echo "\n";
echo $a / $b;    // 3.3333333333333
echo "\n";
echo $a % $b;    // 1
echo "\n";
echo $a ** $b;   // 1000 (10 pangkat 3)
```

Empat yang pertama sudah kamu kenal dari matematika. Dua terakhir perlu penjelasan.

**`%` — modulo, alias sisa pembagian.**

`10 % 3` artinya: "kalau 10 dibagi 3, berapa sisanya?" Jawabannya 1, karena 3 masuk tiga kali (9), sisa 1.

Sekilas ini terasa seperti operasi yang jarang dipakai. Sebenarnya sangat sering. Contoh paling umum: **mengecek ganjil atau genap**.

```php
<?php

$angka = 7;

var_dump($angka % 2 === 0);   // bool(false) → ganjil
```

Semua bilangan genap habis dibagi 2 (sisa 0). Semua bilangan ganjil menyisakan 1. Jadi `$angka % 2 === 0` adalah cara standar mengecek genap, di semua bahasa pemrograman.

Kegunaan lain yang akan kamu temui:
- Memberi warna selang-seling pada baris tabel (baris genap abu-abu, ganjil putih)
- Mengecek apakah suatu nilai kelipatan dari angka tertentu
- Mengambil digit terakhir sebuah angka (`472 % 10` = `2`)

**`**` — pangkat.** `10 ** 3` = 10³ = 1000.

### Mengisi sambil menghitung

Tadi kamu sudah lihat pola ini:

```php
$angka = $angka + 1;
```

Karena pola ini sangat sering muncul, PHP menyediakan singkatannya:

```php
<?php

$x = 10;

$x += 5;    // sama dengan $x = $x + 5;   → 15
$x -= 3;    // 12
$x *= 2;    // 24
$x /= 4;    // 6

echo $x;    // 6
```

Ada juga versi untuk teks:

```php
<?php

$kalimat = "Halo";
$kalimat .= " Dunia";      // sambung ke belakang
$kalimat .= ", apa kabar";

echo $kalimat;   // Halo Dunia, apa kabar
```

`.=` akan sangat berguna nanti untuk membangun teks sedikit demi sedikit di dalam perulangan (Modul 02).

### Menambah satu

Karena "tambah 1" adalah operasi paling sering dalam pemrograman (menghitung, mengulang), ada singkatan khusus:

```php
<?php

$i = 5;
$i++;        // sama dengan $i = $i + 1;
echo $i;     // 6

$i--;        // kurangi 1
echo $i;     // 5
```

Ada satu detail yang membingungkan pemula, dan lebih baik kamu lihat sekarang:

```php
<?php

$i = 5;
echo $i++;   // 5
echo "\n";
echo $i;     // 6
```

Baris kedua mencetak **5**, padahal ada `++`-nya. Kenapa?

Karena `$i++` berarti **"cetak dulu nilai sekarang, baru tambah"**. Penambahannya tetap terjadi — tapi setelah nilai lama dipakai.

Kebalikannya:

```php
<?php

$j = 5;
echo ++$j;   // 6
```

`++$j` berarti **"tambah dulu, baru cetak"**.

Perbedaan ini hanya terasa kalau `$i++` dipakai di tengah perintah lain. Kalau berdiri sendiri sebagai satu baris (`$i++;`), keduanya sama saja — dan itulah yang akan kamu pakai 95% waktu.

### Membandingkan dua nilai

```php
<?php

var_dump(5 > 3);     // bool(true)
var_dump(5 < 3);     // bool(false)
var_dump(5 >= 5);    // bool(true)   lebih besar ATAU sama dengan
var_dump(5 != 3);    // bool(true)   tidak sama dengan
```

Perhatikan bahwa hasil perbandingan selalu berupa **boolean** — `true` atau `false`. Ini yang nanti dipakai untuk mengambil keputusan.

Sekarang kita sampai ke bagian terpenting di seluruh modul ini.

---

## 9. `==` dan `===` — bagian yang paling menentukan

Ini pertanyaan interview PHP paling sering. Bukan karena rumit, tapi karena jawabannya menunjukkan apakah kamu benar-benar memahami PHP atau hanya bisa meniru kode.

### Masalahnya

Untuk membandingkan "apakah dua nilai ini sama", PHP punya **dua** operator berbeda:

```php
<?php

var_dump(5 == "5");    // bool(true)
var_dump(5 === "5");   // bool(false)
```

Nilai yang dibandingkan sama persis, hasilnya berbeda. Kenapa?

- **`==` (dua sama dengan)** hanya membandingkan **nilai**. Kalau tipenya berbeda, PHP diam-diam mengubah salah satunya supaya bisa dibandingkan. Angka 5 dan teks `"5"` — setelah teks diubah jadi angka, keduanya sama. Hasilnya `true`.

- **`===` (tiga sama dengan)** membandingkan **nilai dan tipe**. Tidak ada konversi apa pun. Angka bukan teks, jadi langsung `false`.

Analoginya: `==` seperti bertanya "apakah keduanya terlihat sama?", sedangkan `===` bertanya "apakah keduanya benar-benar hal yang sama?"

### Kenapa `==` berbahaya

Karena konversi otomatis itu menghasilkan jawaban yang tidak kamu duga. Coba jalankan:

```php
<?php

var_dump("1" == "01");      // bool(true)
var_dump("10" == "1e1");    // bool(true)
var_dump(null == false);    // bool(true)
var_dump(null == 0);        // bool(true)
var_dump("" == null);       // bool(true)
var_dump(0 == false);       // bool(true)
```

Lihat yang kedua: `"10" == "1e1"` menghasilkan `true`. Kedua-duanya string, dan jelas tulisannya berbeda. Tapi PHP melihat keduanya berisi angka yang valid (`1e1` adalah notasi ilmiah untuk 10), lalu membandingkannya sebagai angka.

### Kenapa ini bukan sekadar teori

Bayangkan kode yang memeriksa token reset password:

```php
if ($tokenDariUser == $tokenAsli) {
    // izinkan user mengganti password
}
```

Kalau karena suatu kesalahan `$tokenAsli` bernilai `0`, maka sejumlah input yang sama sekali berbeda akan dianggap "sama dengan 0" oleh `==` — dan penyerang bisa lolos.

Ini bukan skenario karangan. Kelas kerentanan ini punya nama sendiri (*type juggling vulnerability*) dan pernah dieksploitasi di aplikasi produksi nyata.

Dengan `===`, hanya string yang persis identik yang lolos. Tidak ada celah.

> ### Aturan yang tidak boleh dilanggar
>
> **Selalu pakai `===` dan `!==`.**
>
> Pakai `==` hanya kalau kamu sadar penuh sedang membandingkan dua tipe berbeda dan itu memang yang kamu inginkan. Dalam praktik, itu hampir tidak pernah terjadi.
>
> Untuk sisa 8 minggu ini: kalau kamu menulis `==`, anggap itu kesalahan sampai kamu bisa menjelaskan kenapa `===` tidak cocok.

Kabar baiknya, PHP 8 sudah memperbaiki kasus terburuknya:

```php
var_dump("abc" == 0);   // bool(false) di PHP 8
```

Di PHP 7 ini menghasilkan `true` — teks `"abc"` diubah menjadi angka `0`. Banyak celah keamanan lahir dari perilaku itu. Tapi jangan bergantung pada perbaikan ini; tetap pakai `===`.

### Operator logika — menggabungkan beberapa syarat

Sering kali satu syarat tidak cukup. "Boleh masuk kalau umurnya cukup **dan** punya tiket."

```php
<?php

$umur = 20;
$punyaTiket = true;

var_dump($umur >= 17 && $punyaTiket);   // bool(true)
```

Tiga operator:

- **`&&` (dan)** — `true` hanya kalau **kedua** syarat terpenuhi
- **`||` (atau)** — `true` kalau **salah satu** terpenuhi
- **`!` (tidak)** — membalik nilai. `!true` jadi `false`

```php
<?php

var_dump(true  && true);    // true
var_dump(true  && false);   // false
var_dump(true  || false);   // true
var_dump(false || false);   // false
var_dump(!true);            // false
```

Cara `||` bekerja kadang berbeda dari "atau" dalam bahasa sehari-hari. Kalau saya bilang "kamu boleh ambil teh atau kopi", biasanya maksudnya salah satu saja. Di pemrograman, `||` juga `true` kalau **kedua**-duanya benar.

**Satu hal yang perlu kamu tahu tentang urutan:**

PHP berhenti mengevaluasi begitu jawabannya sudah pasti. Kalau syarat kiri dari `&&` sudah `false`, tidak ada gunanya memeriksa yang kanan — hasilnya pasti `false`.

Ini bukan detail sepele, karena kadang dipakai sengaja:

```php
if ($user !== null && $user->nama === "Afird") {
```

Kalau `$user` bernilai `null`, bagian kanan **tidak pernah dijalankan**. Itu penting, karena mencoba mengambil `->nama` dari `null` akan menyebabkan error.

Kalau urutannya dibalik, kodenya bisa crash. Ingat polanya: **periksa keberadaan dulu, baru periksa isinya.**

### `??` — nilai cadangan

Operator ini akan kamu pakai setiap hari, jadi mari kita lihat masalah yang dipecahkannya.

Misalnya kamu menerima nama dari form. Kalau user mengisinya, pakai itu. Kalau tidak, pakai "Tamu". Tanpa `??`, kamu menulis:

```php
if (isset($_GET['nama'])) {
    $nama = $_GET['nama'];
} else {
    $nama = 'Tamu';
}
```

Dengan `??`:

```php
$nama = $_GET['nama'] ?? 'Tamu';
```

Cara membacanya: *"pakai `$_GET['nama']`; kalau itu tidak ada atau `null`, pakai `'Tamu'`."*

Enam baris menjadi satu, dan lebih jelas maksudnya.

**Satu hal yang sering salah dipahami:** `??` hanya bereaksi terhadap `null` dan variabel yang tidak ada. Bukan terhadap nilai kosong lainnya.

```php
<?php

$jumlah = 0;
echo $jumlah ?? 10;   // 0, bukan 10
```

Karena `0` bukan `null`, `??` mempertahankannya. Dan itu **benar** — kalau user memesan 0 barang, itu informasi yang valid, bukan ketiadaan informasi.

### Ternary — `if` dalam satu baris

```php
<?php

$umur = 20;
$status = ($umur >= 17) ? "Dewasa" : "Anak";

echo $status;   // Dewasa
```

Bentuknya: `kondisi ? nilai_kalau_benar : nilai_kalau_salah`

Cara membacanya seperti pertanyaan: *"apakah umur ≥ 17? Kalau ya, 'Dewasa'. Kalau tidak, 'Anak'."*

Ini berguna untuk keputusan sederhana, terutama saat kamu hanya ingin memilih satu dari dua nilai. Untuk keputusan yang lebih rumit, pakai `if` biasa — yang kita bahas lengkap di Modul 02.

**Satu peringatan:** jangan menumpuk ternary di dalam ternary. `$a ? $b : $c ? $d : $e` tidak bisa dibaca siapa pun, dan PHP 8 bahkan menolaknya.

### Urutan pengerjaan

```php
<?php

echo 2 + 3 * 4;      // 14, bukan 20
echo "\n";
echo (2 + 3) * 4;    // 20
```

Sama seperti matematika: perkalian dikerjakan sebelum penjumlahan.

PHP punya tabel prioritas lengkap untuk semua operatornya. **Jangan hafalkan tabel itu.** Sebagai gantinya:

> **Kalau kamu mencampur beberapa operator dalam satu baris, pakai kurung.**

Kurung membuat maksudmu eksplisit, tidak bisa disalahpahami PHP, dan yang lebih penting — tidak bisa disalahpahami manusia yang membaca kodemu nanti.

---

## 10. Konversi tipe — mengubah teks jadi angka

Kamu sudah tahu bahwa `"5"` (teks) berbeda dari `5` (angka). Sekarang: bagaimana mengubah satu jadi yang lain?

### PHP kadang melakukannya sendiri

```php
<?php

$hasil = "5" + 3;
var_dump($hasil);   // int(8)
```

PHP melihat `+`, tahu itu operasi angka, lalu mengubah `"5"` menjadi `5`. Ini disebut *type juggling*.

Tapi hati-hati, karena hasilnya tergantung operatornya:

```php
<?php

var_dump("5" + 3);   // int(8)      → + mengharapkan angka
var_dump("5" . 3);   // string "53" → . mengharapkan teks
```

Operator yang sama-sama satu karakter, hasil yang sangat berbeda.

Di PHP 8, teks yang bukan angka menyebabkan error:

```php
<?php

$hasil = "abc" + 3;
// Fatal error: Unsupported operand types: string + int
```

Ini **perbaikan yang bagus**. Di PHP 7, kode itu diam-diam menghasilkan `3` dan menyembunyikan bug.

### Lebih baik konversi sendiri

Bergantung pada tebakan PHP itu berisiko. Lebih baik nyatakan maksudmu:

```php
<?php

$angkaTeks = "42";
$angka = (int) $angkaTeks;

var_dump($angka);   // int(42)
```

`(int)` di depan sebuah nilai artinya "perlakukan ini sebagai bilangan bulat". Namanya *casting*.

Beberapa hasil yang perlu kamu tahu:

```php
<?php

var_dump((int) "42abc");    // int(42)      → ambil angka di depan, sisanya dibuang
var_dump((int) "abc");      // int(0)       → tidak ada angka sama sekali → 0
var_dump((int) 9.99);       // int(9)       → DIPOTONG, bukan dibulatkan
var_dump((float) "3.14");   // float(3.14)
var_dump((string) 42);      // string "42"
```

Perhatikan `(int) 9.99` menghasilkan `9`, bukan `10`. Casting **memotong** desimal, tidak membulatkan. Kalau kamu ingin membulatkan, pakai `round()`:

```php
<?php

var_dump((int) round(9.99));   // int(10)
```

Ini penting untuk perhitungan uang. Memotong berarti kamu kehilangan rupiah di setiap transaksi.

### Nilai yang dianggap "salah"

Kadang PHP perlu mengubah sebuah nilai menjadi boolean — misalnya saat kamu menulis `if ($sesuatu)`.

Ada **delapan** nilai yang dianggap `false`. Selain kedelapan ini, semuanya `true`.

```
false
0
0.0
-0.0
""      (string kosong)
"0"     (string berisi karakter nol)
[]      (array kosong)
null
```

Yang paling menjebak adalah **`"0"`** — string berisi karakter nol. Ini satu-satunya string tidak kosong yang dianggap `false`.

Kenapa itu masalah? Lihat kasus nyata ini:

```php
<?php

$input = "0";        // user mengetik angka nol di form

if ($input) {
    echo "Ada input\n";
}
```

Tidak mencetak apa-apa. Padahal user **jelas** mengisi sesuatu.

Perbaikannya: bandingkan secara eksplisit terhadap apa yang sebenarnya kamu maksud.

```php
<?php

$input = "0";

if ($input !== "") {
    echo "Ada input\n";   // sekarang jalan dengan benar
}
```

Bandingkan juga beberapa nilai yang mungkin kamu kira `false`, padahal `true`:

```php
<?php

var_dump((bool) "0.0");     // true — bukan "0", jadi truthy
var_dump((bool) " ");       // true — spasi tetap sebuah karakter
var_dump((bool) "false");   // true — teks berisi kata "false" tetap teks
var_dump((bool) -1);        // true — hanya nol yang falsy, bukan "negatif"
```

Hafalkan daftar delapan itu. Kamu akan berterima kasih pada dirimu sendiri.

---

## 11. Meminta input dari user

Sampai sini semua nilai kamu tulis sendiri di dalam kode. Sekarang mari buat program yang bisa menerima masukan.

```php
<?php

echo "Siapa nama kamu? ";
$nama = trim(fgets(STDIN));

echo "Berapa umur kamu? ";
$umur = (int) trim(fgets(STDIN));

echo "Halo $nama, tahun depan umurmu " . ($umur + 1) . "\n";
```

Jalankan, lalu ketik jawabanmu dan tekan Enter.

Ada tiga bagian yang perlu dijelaskan.

**`fgets(STDIN)`** — membaca satu baris dari keyboard. `STDIN` artinya "standard input", istilah standar untuk "tempat masuknya ketikan user".

**`trim()`** — dan ini bagian yang penting.

Saat user mengetik `Afird` lalu menekan Enter, tombol Enter itu ikut terbaca sebagai karakter `\n`. Jadi yang masuk sebenarnya `"Afird\n"`, bukan `"Afird"`.

Buktikan sendiri:

```php
<?php

echo "Ketik sesuatu: ";
$x = fgets(STDIN);
var_dump($x);
```

Ketik `abc`, dan kamu akan melihat:

```
string(5) "abc
"
```

**Lima karakter untuk tiga huruf.** Dua karakter tambahan itu adalah tombol Enter-mu. (Windows menuliskan baris baru sebagai dua karakter, `\r` dan `\n`; Linux dan Mac hanya satu. Karena itu di komputermu angkanya 5, sedangkan di tutorial buatan orang luar negeri sering tertulis 4. Keduanya benar.)

Perhatikan juga tampilan `var_dump`-nya: teksnya terpotong ke baris berikutnya sebelum kutip penutup. Itu `\n`-nya benar-benar terlihat.

`trim()` membuang spasi dan baris baru di kedua ujungnya.

**Kenapa ini serius?** Karena tanpa `trim`, perbandingan string akan gagal — dan gagalnya diam-diam, tanpa pesan error:

```php
<?php

echo "Masukkan PIN: ";
$pin = fgets(STDIN);

if ($pin === "1234") {
    echo "Benar\n";
} else {
    echo "Salah\n";      // selalu ini yang muncul
}
```

User mengetik `1234` dengan benar, tapi program bilang salah. Karena yang dibandingkan sebenarnya `"1234\n"` dengan `"1234"`.

Bug seperti ini bisa membuatmu bingung berjam-jam kalau kamu belum tahu penyebabnya. Sekarang kamu tahu.

> **Biasakan menulisnya sebagai satu kesatuan: `trim(fgets(STDIN))`.** Jangan pernah pakai `fgets` sendirian.

**`(int)`** — mengubah input menjadi angka. Tanpa ini, `$umur` tetap string, dan `$umur + 1` bergantung pada tebakan PHP.

Ada juga cara yang lebih singkat:

```php
$nama = readline("Siapa nama kamu? ");
```

`readline` sudah mencetak pertanyaan dan membuang `\n` sekaligus.

---

## 12. Membaca pesan error tanpa panik

Ini keterampilan yang membedakan orang yang bisa maju sendiri dari yang selalu mentok menunggu bantuan. Dan ini bisa dipelajari.

### Cara membaca satu baris error

```
PHP Parse error: syntax error, unexpected token ";" in C:\...\halo.php on line 5
```

Pecah menjadi empat bagian:

| Bagian | Isi | Artinya |
|---|---|---|
| Jenis | `Parse error` | Seberapa parah |
| Penjelasan | `unexpected token ";"` | Apa yang membingungkan PHP |
| File | `C:\...\halo.php` | File mana |
| Baris | `on line 5` | Baris berapa |

**Baca dari belakang:** file mana → baris berapa → apa masalahnya.

Kalau kamu hanya membaca sekilas dan panik melihat tulisan merah, kamu melewatkan informasi yang sebenarnya sudah diberikan dengan sangat jelas.

### Tiga jenis error

**1. `Parse error` — PHP tidak bisa membaca kodemu.**

```
PHP Parse error: syntax error, unexpected token "echo" on line 5
```

Programmu **tidak jalan sama sekali**, bahkan baris pertama pun tidak.

Penyebab hampir selalu: titik koma hilang, kurung belum ditutup, atau kutip belum ditutup.

**Ingat aturan tadi:** kalau tertulis "unexpected", lihat baris **sebelum** yang disebutkan.

**2. `Fatal error` — kodemu terbaca, tapi berhenti di tengah jalan.**

```
PHP Fatal error: Uncaught Error: Call to undefined function hitungg()
```

Program jalan sampai baris itu, lalu menyerah. Biasanya karena kamu memanggil sesuatu yang tidak ada — sering kali cuma salah ketik nama.

**3. `Warning` — ada yang tidak beres, tapi program tetap lanjut.**

```
PHP Warning: Undefined variable $nama on line 3
```

Ini yang **paling berbahaya**, justru karena programmu tetap jalan.

Contohnya:

```php
<?php

$hargaBarang = 50000;
$jumlah = 2;

echo "Total: " . $hargabarang * $jumlah;
```

```
PHP Warning: Undefined variable $hargabarang
Total: 0
```

Perhatikan huruf `b` kecil di `$hargabarang`. PHP menganggapnya variabel lain yang tidak pernah diisi, memperlakukannya sebagai `null`, dan `null * 2` = `0`.

Programnya jalan. Tidak crash. Hanya **hasilnya salah**.

Kalau kamu terbiasa mengabaikan warning, bug seperti ini bisa lolos sampai ke aplikasi yang dipakai orang. Total belanja pelanggan menjadi Rp 0.

> **Perlakukan setiap Warning seperti error.** Warning hari ini adalah bug yang sulit ditemukan minggu depan.

### Pastikan semua error terlihat

Tambahkan tiga baris ini di paling atas setiap file latihanmu:

```php
<?php

declare(strict_types=1);

ini_set('display_errors', '1');
error_reporting(E_ALL);
```

Dua baris terakhir memastikan PHP menampilkan semua keluhannya, tidak ada yang disembunyikan.

Baris `declare(strict_types=1)` perlu penjelasan lebih.

Secara bawaan, PHP suka menebak. Kalau sebuah fungsi minta angka tapi kamu beri teks `"5"`, PHP diam-diam mengubahnya dan lanjut jalan.

Dengan `strict_types=1`, PHP berhenti menebak. Kalau tipenya tidak cocok, dia langsung protes.

**Kenapa itu bagus untuk pemula?** Karena kesalahan tipe jadi terlihat **di tempat terjadinya**, bukan muncul beberapa langkah kemudian dalam bentuk hasil yang salah. Menemukan bug di tempat asalnya jauh lebih mudah daripada melacaknya mundur.

Ini juga standar di proyek profesional. Membiasakannya sekarang berarti tidak perlu mengubah kebiasaan nanti.

**Baris ini saya minta ada di semua file latihanmu.**

---

## 13. Rangkuman

| Yang kamu pelajari | Intinya |
|---|---|
| `<?php` | Penanda awal kode. File full-PHP tidak ditutup `?>` |
| `;` | Akhir setiap perintah. Error "unexpected" → lihat baris sebelumnya |
| `echo` | Menampilkan ke layar |
| `var_dump` | Menampilkan nilai **dan tipe** — alat debugging utamamu |
| `$nama` | Variabel. camelCase, dan huruf besar-kecil dibedakan |
| `"..."` vs `'...'` | Kutip dua memproses `$variabel` dan `\n`; kutip satu apa adanya |
| `.` dan `.=` | Menyambung teks |
| `%` | Sisa pembagian. `$n % 2 === 0` → genap |
| `===` | **Selalu pakai ini.** `==` menyimpan jebakan |
| `&&` `\|\|` `!` | dan, atau, tidak |
| `??` | Nilai cadangan kalau `null` |
| Falsy | `false 0 0.0 -0.0 "" "0" [] null` |
| `(int)` | Casting. Memotong desimal, tidak membulatkan |
| `trim(fgets(STDIN))` | Input dari keyboard. Jangan lupa `trim` |
| `declare(strict_types=1)` | Membuat PHP berhenti menebak tipe |

---

## 14. Kesalahan yang paling sering terjadi

Bukan daftar untuk dihafal — daftar untuk dilihat lagi saat kodemu bermasalah.

| Gejala | Kemungkinan penyebab |
|---|---|
| `Parse error: unexpected ...` | Titik koma, kurung, atau kutip hilang di baris **sebelumnya** |
| `Undefined variable` | Salah ketik nama variabel, atau salah huruf besar-kecil |
| Output menempel jadi satu baris | Lupa `\n` |
| `\n` tercetak sebagai teks | Kamu memakai kutip satu |
| Perbandingan input selalu gagal | Lupa `trim` setelah `fgets` |
| Hasil perhitungan jadi 0 | Ada variabel salah ketik yang bernilai `null` |
| `if` tidak jalan padahal ada isinya | Nilainya `"0"` — salah satu dari delapan falsy |
| Total uang meleset sedikit | Kamu memakai `float` untuk uang. Pakai `int` |
| `echo` boolean tidak menampilkan apa-apa | Nilainya `false`. Pakai `var_dump` |

---

## Langkah berikutnya

Buka `SOAL.md`.

Ada 8 soal prediksi, 7 soal menulis kode, 4 soal memperbaiki kode rusak, dan 10 pertanyaan pemahaman. Terdengar banyak, tapi sebagian besar hanya butuh beberapa menit.

Ingat dua hal:

**Kerjakan dulu, baru buka kunci.** Minimal 20 menit mencoba, dan kodemu sudah dijalankan. Melihat kunci lebih awal membuatmu belajar *membaca* kode, bukan *menulis* kode — dan yang dinilai saat interview adalah yang kedua.

**Kalau mentok lebih dari 30 menit di satu soal, tanya saya.** Mentok itu wajar. Mentok berjam-jam tanpa kemajuan itu pemborosan waktu yang tidak mengajarkan apa-apa.

Simpan semua jawabanmu di folder `latihan/`.
