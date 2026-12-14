# Proyek Dompet — aplikasi yang tumbuh bersama modulmu

---

## Dulu, satu hal yang perlu diluruskan

Kamu bertanya apakah ada contoh proyek supaya belajarnya lebih cepat. Jawabannya ya — tapi bentuknya penting, karena "contoh proyek" bisa berarti dua hal yang sangat berbeda hasilnya.

**Bentuk 1: aplikasi jadi yang kamu baca.**
Ini yang biasanya dicari orang, dan ini yang paling sering **memperlambat** belajar. Kamu membaca kode yang rapi, semuanya terasa masuk akal, kamu merasa paham — lalu saat disuruh menulis dari nol, tidak ada yang keluar.

Bahasanya: kamu jadi bisa *mengenali* kode, bukan *menghasilkan* kode. Dua kemampuan yang berbeda, dan yang dinilai saat interview adalah yang kedua.

**Bentuk 2: satu proyek yang kamu bangun sendiri, bertahap, seiring modulnya.**
Ini yang benar-benar mempercepat. Setiap konsep baru langsung punya tempat untuk dipakai, jadi tidak menguap seperti latihan yang selesai lalu ditutup.

**Yang saya siapkan bentuk 2 — dengan bentuk 1 sebagai cadangan.** Setiap tahap punya panduan dan kerangka awal untuk kamu isi sendiri, plus file referensi berisi solusi lengkap yang **baru kamu buka setelah mencoba**.

Kalau kamu sedang buntu, referensinya ada. Tapi urutannya harus benar: coba dulu, baca kemudian.

---

## Kenapa satu proyek, bukan banyak

Godaan terbesar saat belajar adalah membuat banyak proyek kecil — kalkulator, tebak angka, konversi suhu — lalu merasa produktif karena daftarnya panjang.

Masalahnya, proyek kecil tidak pernah sampai ke bagian yang sulit. Kamu tidak pernah menghadapi pertanyaan seperti *"kode ini sudah 400 baris, bagaimana merapikannya?"* atau *"saya mengubah bagian ini, kenapa bagian lain rusak?"*

Padahal itulah pekerjaan sehari-hari seorang backend developer.

Dan saat interview, satu proyek yang bisa kamu jelaskan sampai ke akarnya jauh lebih berharga daripada lima proyek hasil ikut tutorial. Pewawancara akan bertanya *"kenapa kamu memilih cara ini?"* — dan pertanyaan itu hanya bisa dijawab kalau kamu benar-benar yang memutuskan.

---

## Apa yang akan kamu bangun

**Dompet** — aplikasi pencatat keuangan pribadi.

Mulai sebagai program terminal sederhana, berakhir sebagai REST API yang tersambung ke database.

**Kenapa tema keuangan?**

- **Uang memaksamu benar.** Kamu akan terus berhadapan dengan pelajaran "jangan simpan uang sebagai `float64`" dari Modul 01, sampai jadi refleks.
- **Aturannya jelas.** Saldo tidak boleh minus, pengeluaran tidak boleh nol, laporan harus balance. Kamu punya tolok ukur pasti untuk tahu programmu benar atau tidak.
- **Kamu bisa memakainya sendiri.** Dan proyek yang kamu pakai sendiri adalah proyek yang kamu pahami — karena kamu yang paling terganggu kalau ada yang salah.
- **Mudah diceritakan saat interview.** Semua orang mengerti apa itu pencatat pengeluaran. Kamu tidak perlu menghabiskan lima menit menjelaskan masalah yang dipecahkan.

---

## Peta tahap

Setiap tahap **hanya memakai konsep yang sudah kamu pelajari**. Tidak ada yang menyuruhmu memakai sesuatu yang belum diajarkan.

| Tahap | Dibuka setelah | Yang kamu bangun | Konsep yang dipakai |
|---|---|---|---|
| **1** | Modul 02 | Menu terminal, catat pemasukan & pengeluaran, ringkasan | variabel, `if`, `for`, fungsi, `(hasil, error)` |
| **2** | Modul 03 | Simpan riwayat transaksi, cari, hapus, kelompokkan per kategori | slice, map, struct, pointer |
| **3** | Modul 04 | Beberapa jenis laporan yang bisa ditukar-tukar | method, interface, embedding |
| **4** | Modul 05 | Error yang rapi + unit test | custom error, `errors.Is`, table-driven test |
| **5** | Modul 06 | Impor banyak file CSV sekaligus secara paralel | goroutine, channel, `context` |
| **6** | Modul 07 | REST API + database MySQL | `net/http`, JSON, middleware, `database/sql` |
| **7** | Modul 08 | Siap produksi: JWT, logging, Docker, dokumentasi | struktur proyek, layering, deployment |

Perhatikan tahap 1 sampai 3: **aplikasinya sama, hanya isinya makin rapi.** Itu disengaja.

Kamu akan merasakan sendiri kenapa struct lebih baik daripada belasan variabel terpisah, dan kenapa interface berguna — bukan karena saya bilang begitu, tapi karena kamu sudah merasakan versi yang tanpa itu dan tahu di mana sakitnya.

Ini cara belajar yang jauh lebih menempel daripada membaca definisi.

---

## Aturan main

**1. Kerjakan tahapnya setelah modulnya selesai, bukan sebelum.**
Kalau kamu melompat, kamu akan menyalin kode yang belum kamu pahami — dan itu persis yang ingin kita hindari.

**2. Buka `REFERENSI.md` hanya setelah versi kamu jalan.**
Bahkan kalau kodemu jelek. Terutama kalau kodemu jelek. Bandingkan punyamu dengan referensinya dan tanyakan "kenapa dia menulis begitu?" — di situ pelajarannya.

**3. Jangan hapus versi lamamu.**
Simpan tiap tahap di foldernya sendiri. Di akhir nanti, bisa melihat kode tahap 1 di sebelah kode tahap 7 adalah salah satu bukti kemajuan paling meyakinkan yang bisa kamu tunjukkan — ke pewawancara, dan ke dirimu sendiri saat sedang patah semangat.

**4. Pakai git sejak tahap 1.**
Commit setiap kali satu bagian selesai. Ini melatih kebiasaan yang wajib dikuasai sebelum melamar, dan riwayat commit-mu jadi cerita perkembangan yang bisa dilihat recruiter.

---

## Kalau kamu tetap ingin membaca aplikasi jadi

Ada dua sumber yang lebih baik daripada apa pun yang bisa saya tulis di sini:

**Kode standard library Go sendiri.** Buka file mana pun di folder Go yang terpasang di komputermu, atau di https://pkg.go.dev. Ini kode Go terbaik yang ada, ditulis oleh orang-orang yang merancang bahasanya.

Mulai dari yang kecil — package `strings` atau `errors`. Bacanya sedikit-sedikit, jangan sekaligus.

**Proyek Laravel milikmu sendiri** di `C:\path\ke\jasaq-api`. Itu aplikasi nyata yang sudah jalan, dan sudah ada modul khusus untuk membedahnya (PHP Modul 10).

Yang tidak saya sarankan: mengunduh proyek Go besar dari GitHub di minggu pertama. Proyek nyata penuh dengan hal yang dilakukan bukan karena itu cara terbaik, tapi karena sejarah, tenggat, dan kompromi. Tanpa pengalaman, kamu tidak bisa membedakan mana yang layak ditiru dan mana yang justru contoh buruk.

---

## Mulai

Buka [`tahap-1/PANDUAN.md`](tahap-1/PANDUAN.md).

Syarat: Modul 01 dan 02 sudah selesai, dan Tes Pemahamannya sudah kamu jawab.

Kalau belum, kerjakan itu dulu. Tahap 1 memakai hampir semua yang ada di kedua modul itu — kalau fondasinya belum kuat, kamu akan menghabiskan waktu menebak-nebak, bukan membangun.
