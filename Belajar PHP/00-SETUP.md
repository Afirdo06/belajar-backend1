# Modul 00 — Setup Lingkungan PHP

**Estimasi:** 1–2 jam
**Kabar baik:** sebagian besar sudah terpasang di komputermu. Modul ini kebanyakan hanya verifikasi.

---

## 1. Apa yang sudah ada di komputermu

Saya sudah memeriksa. Yang sudah terpasang:

| Alat | Versi | Lokasi |
|---|---|---|
| PHP | 8.3.30 | `C:\laragon\bin\php\php-8.3.30-Win32-vs16-x64\php.exe` |
| Composer | 2.9.7 | `C:\composer\composer.bat` |
| Git | terpasang | `C:\Program Files\Git\cmd\git.exe` |
| VS Code | terpasang | — |
| MySQL | ada di dalam Laragon | `C:\laragon\bin\mysql` |
| Laragon | terpasang | `C:\laragon` |

Kamu **tidak perlu install apa pun**. Langsung ke verifikasi.

---

## 2. Apa itu Laragon, dan kenapa itu penting

Laragon adalah paket berisi beberapa program sekaligus:

- **Apache / Nginx** — *web server*. Program yang menunggu permintaan dari browser dan membalasnya.
- **PHP** — bahasa yang akan kamu pelajari.
- **MySQL** — *database server*. Tempat menyimpan data.
- **phpMyAdmin** — tampilan web untuk mengelola MySQL.

Ini penting dipahami sejak awal: **PHP bisa dijalankan dengan dua cara berbeda.**

### Cara A — lewat terminal (CLI)

```bash
php nama_file.php
```

PHP membaca file, menjalankannya, mencetak hasilnya di terminal, selesai. Tidak ada browser, tidak ada web server yang terlibat.

**Modul 01–05 memakai cara ini.** Fokus ke logika bahasanya dulu, tanpa gangguan HTML dan browser.

### Cara B — lewat web server

Browser meminta `http://localhost/file.php` → Apache menerima → Apache menyuruh PHP menjalankan file → hasilnya (HTML) dikirim kembali ke browser.

**Modul 06 ke atas memakai cara ini.**

Banyak pemula bingung karena langsung mulai dari cara B dan mengira PHP "harus" pakai browser. Tidak. PHP adalah bahasa biasa yang kebetulan sangat sering dipakai untuk web.

---

## 3. Verifikasi — jalankan satu per satu

Buka **PowerShell** (tekan `Win`, ketik "powershell", Enter).

### 3.1 Cek PHP

```bash
php -v
```

Hasil yang diharapkan diawali `PHP 8.3.30 (cli)`.

Kalau muncul `php : The term 'php' is not recognized`, artinya PHP belum ada di PATH. Solusinya: buka Laragon → Menu → Tools → Path → Add Laragon to Path, lalu **tutup dan buka ulang PowerShell**.

### 3.2 Cek Composer

```bash
composer --version
```

Composer adalah *package manager* PHP — alat untuk mengunduh dan mengelola library buatan orang lain. Analoginya seperti Play Store untuk kode. Kita baru benar-benar memakainya di Modul 05.

### 3.3 Cek Git

```bash
git --version
```

Git menyimpan riwayat perubahan kode. Wajib dikuasai sebelum melamar kerja — hampir semua tes teknis mensyaratkannya.

### 3.4 Set identitas Git (sekali seumur hidup)

```bash
git config --global user.name "Nama Kamu"
```

```bash
git config --global user.email "afirdo06@gmail.com"
```

---

## 4. Setup VS Code

### 4.1 Extension yang perlu dipasang

Buka VS Code → tekan `Ctrl+Shift+X` → cari dan install:

| Extension | Penerbit | Gunanya |
|---|---|---|
| **PHP Intelephense** | Ben Mewburn | Autocomplete, deteksi error, navigasi kode. Ini yang paling penting. |
| **Code Runner** | Jun Han | Jalankan file dengan `Ctrl+Alt+N` tanpa pindah ke terminal |
| **Error Lens** | Alexander | Menampilkan pesan error langsung di baris kodenya, bukan hanya garis merah |

Kalau VS Code menyarankan menonaktifkan extension "PHP" bawaan setelah memasang Intelephense, ikuti saja.

### 4.2 Buka folder belajar sebagai workspace

```bash
code "C:\path\ke\belajar-backend"
```

Selalu buka **folder** ini, bukan file satuan. Extension PHP butuh konteks folder agar autocomplete bekerja.

---

## 5. Tes akhir — file PHP pertamamu

Buat file `Belajar PHP/01-dasar-php/latihan/00-tes.php`, isi:

```php
<?php

echo "PHP saya jalan!\n";
echo "Versi PHP: " . PHP_VERSION . "\n";
echo "Hari ini: " . date("d-m-Y") . "\n";
```

Jalankan dari PowerShell:

```bash
php "C:\path\ke\belajar-backend\Belajar PHP\01-dasar-php\latihan\00-tes.php"
```

Hasil yang diharapkan:

```
PHP saya jalan!
Versi PHP: 8.3.30
Hari ini: 24-08-2026
```

**Kalau ini muncul, setup selesai.** Kamu siap ke Modul 01.

---

## 6. Tips terminal yang akan sering kamu pakai

Supaya tidak mengetik path panjang terus-menerus, pindah dulu ke foldernya:

```bash
cd "C:\path\ke\belajar-backend\Belajar PHP\01-dasar-php\latihan"
```

Setelah itu cukup:

```bash
php 00-tes.php
```

Perintah lain yang berguna:

| Perintah | Gunanya |
|---|---|
| `ls` | Lihat isi folder saat ini |
| `cd ..` | Naik satu folder |
| `cls` | Bersihkan layar terminal |
| `↑` (panah atas) | Ulangi perintah sebelumnya — sangat sering dipakai |

---

## 7. Kalau ada yang error

Jangan habiskan lebih dari 20 menit mentok di setup. Setup bukan bagian yang mengajarkan apa pun. Kirim pesan ke mentor:

> "Setup PHP error. Perintah yang saya jalankan: [perintah]. Pesan errornya: [salin persis]"

---

## ✅ Checklist Modul 00

- [ ] `php -v` menampilkan versi 8.3.30
- [ ] `composer --version` berhasil
- [ ] `git --version` berhasil
- [ ] `git config user.name` dan `user.email` sudah diisi
- [ ] Intelephense, Code Runner, Error Lens terpasang di VS Code
- [ ] Folder `Belajar` terbuka di VS Code
- [ ] `00-tes.php` berhasil dijalankan dan mencetak 3 baris

Kalau semua tercentang → buka `01-dasar-php/MATERI.md`.
