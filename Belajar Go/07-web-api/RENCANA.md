# Go Modul 07 — Web & REST API

**Status:** 📋 Kerangka — materi lengkap dibuat saat kamu sampai di sini
**Estimasi:** 18 jam (2,5 hari)

---

## Tujuan modul

Membangun web server dengan Go. Berbeda dengan PHP yang butuh Apache/Nginx, program Go adalah web server-nya sendiri.

## Topik yang akan dibahas

- `net/http`: server, handler, dan `ServeMux`
- Routing dengan pattern method (Go 1.22+)
- Membaca request: path parameter, query, body
- Encoding dan decoding JSON dengan struct tag
- Middleware sebagai fungsi pembungkus handler
- Status code dan penanganan error HTTP yang benar
- `database/sql` dan driver MySQL
- Connection pooling dan prepared statement
- Graceful shutdown
- Sekilas framework: Gin, Echo, Chi — dan kapan sebaiknya tetap pakai `net/http` saja

## Latihan utama

REST API CRUD dengan `net/http` murni, tanpa framework, agar kamu paham apa yang sebenarnya ditambahkan oleh framework.

---

## Cara meminta materi lengkapnya

Setelah modul sebelumnya selesai dan sudah saya koreksi, bilang:

> **"Buatkan materi Go Modul 07 — Web & REST API"**

Kamu akan mendapat `MATERI.md`, `SOAL.md`, dan `KUNCI.md` seperti modul-modul awal.

Materi ini sengaja **tidak** ditulis sekaligus di depan, supaya bisa disesuaikan dengan
kesalahan yang benar-benar kamu buat di modul sebelumnya — itu jauh lebih berguna
daripada materi generik.
