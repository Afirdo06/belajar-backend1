# Go Modul 06 — Concurrency

**Status:** 📋 Kerangka — materi lengkap dibuat saat kamu sampai di sini
**Estimasi:** 16 jam (2 hari)

---

## Tujuan modul

Alasan utama orang memilih Go. Ini materi paling menantang di jalur Go, sekaligus yang paling sering ditanyakan saat interview posisi Go.

## Topik yang akan dibahas

- Beda **concurrency** dan **parallelism**
- `goroutine`: menjalankan fungsi secara bersamaan
- `sync.WaitGroup` untuk menunggu semuanya selesai
- `channel`: unbuffered dan buffered
- Arah channel dan `close`
- `select` untuk menunggu beberapa channel
- **Race condition**, dan `go run -race` untuk mendeteksinya
- `sync.Mutex` dan `sync.RWMutex`
- `context`: timeout dan pembatalan
- Pola umum: worker pool, fan-in, fan-out

## Latihan utama

Worker pool yang mengunduh dan memproses banyak data secara paralel, dengan timeout dan pembatalan yang benar.

---

## Cara meminta materi lengkapnya

Setelah modul sebelumnya selesai dan sudah saya koreksi, bilang:

> **"Buatkan materi Go Modul 06 — Concurrency"**

Kamu akan mendapat `MATERI.md`, `SOAL.md`, dan `KUNCI.md` seperti modul-modul awal.

Materi ini sengaja **tidak** ditulis sekaligus di depan, supaya bisa disesuaikan dengan
kesalahan yang benar-benar kamu buat di modul sebelumnya — itu jauh lebih berguna
daripada materi generik.
