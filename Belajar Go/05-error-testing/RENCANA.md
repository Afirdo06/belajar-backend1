# Go Modul 05 — Error Handling & Testing

**Status:** 📋 Kerangka — materi lengkap dibuat saat kamu sampai di sini
**Estimasi:** 12 jam (1,5 hari)

---

## Tujuan modul

Go menangani error dengan cara yang sangat berbeda dari PHP: tidak ada exception untuk alur normal. Modul ini juga memperkenalkan testing, yang di Go sudah ada di dalam bahasanya sendiri.

## Topik yang akan dibahas

- `error` sebagai nilai biasa, bukan exception
- Pola `if err != nil` dan kenapa Go memilih cara ini
- Membungkus error dengan `fmt.Errorf` dan `%w`
- `errors.Is` dan `errors.As`
- Custom error type
- `panic` dan `recover` — dan kenapa jarang dipakai
- Package `testing`: menulis test pertama
- **Table-driven test** — gaya standar di Go
- `go test -v`, `-cover`, dan membaca laporan coverage
- Benchmark dasar

## Latihan utama

Menulis library kecil lengkap dengan test dan coverage di atas 80%. Kemampuan menulis test adalah pembeda nyata pelamar junior.

---

## Cara meminta materi lengkapnya

Setelah modul sebelumnya selesai dan sudah saya koreksi, bilang:

> **"Buatkan materi Go Modul 05 — Error Handling & Testing"**

Kamu akan mendapat `MATERI.md`, `SOAL.md`, dan `KUNCI.md` seperti modul-modul awal.

Materi ini sengaja **tidak** ditulis sekaligus di depan, supaya bisa disesuaikan dengan
kesalahan yang benar-benar kamu buat di modul sebelumnya — itu jauh lebih berguna
daripada materi generik.
