# Go Modul 03 — Slice, Map, Struct, Pointer

**Status:** 📋 Kerangka — materi lengkap dibuat saat kamu sampai di sini
**Estimasi:** 14 jam (2 hari)

---

## Tujuan modul

Struktur data Go dan konsep pointer. Pointer adalah bagian yang paling sering membingungkan pendatang dari PHP, dan modul ini menghabiskan waktu ekstra di sana.

## Topik yang akan dibahas

- Array (ukuran tetap) vs **slice** (ukuran dinamis)
- `len`, `cap`, `append`, dan cara slice tumbuh di memori
- **Jebakan slice:** dua slice bisa berbagi array yang sama
- `map`: membuat, membaca, menghapus, dan pola `value, ok :=`
- Map tidak berurutan — dan apa akibatnya
- `struct`: mendefinisikan tipe data sendiri
- Struct tag (dipakai untuk JSON)
- **Pointer:** `&` dan `*`, kenapa dibutuhkan, kapan dipakai
- Value receiver vs pointer receiver
- `new` dan `make` — bedanya

## Latihan utama

Sistem inventaris barang dengan struct dan map, plus latihan khusus pointer untuk memastikan konsepnya benar-benar menempel.

---

## Cara meminta materi lengkapnya

Setelah modul sebelumnya selesai dan sudah saya koreksi, bilang:

> **"Buatkan materi Go Modul 03 — Slice, Map, Struct, Pointer"**

Kamu akan mendapat `MATERI.md`, `SOAL.md`, dan `KUNCI.md` seperti modul-modul awal.

Materi ini sengaja **tidak** ditulis sekaligus di depan, supaya bisa disesuaikan dengan
kesalahan yang benar-benar kamu buat di modul sebelumnya — itu jauh lebih berguna
daripada materi generik.
